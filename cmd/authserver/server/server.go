package server

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/davidaaronburns/voidcore/cmd/authserver/config"
	"github.com/davidaaronburns/voidcore/cmd/authserver/packets"
	"github.com/davidaaronburns/voidcore/cmd/authserver/session"
	"github.com/davidaaronburns/voidcore/internal/account"
	buildinfo "github.com/davidaaronburns/voidcore/internal/build_info"
	utilbytes "github.com/davidaaronburns/voidcore/internal/bytes"
	"github.com/davidaaronburns/voidcore/internal/caching"
	"github.com/davidaaronburns/voidcore/internal/cron"
	"github.com/davidaaronburns/voidcore/internal/crypto/srp6"
	"github.com/davidaaronburns/voidcore/internal/database"
	authdb "github.com/davidaaronburns/voidcore/internal/database/auth"
	"github.com/davidaaronburns/voidcore/internal/locale"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/davidaaronburns/voidcore/internal/realmlist"
	"github.com/davidaaronburns/voidcore/internal/server"
)

type AuthServer struct {
	config             *config.Config
	db                 *database.DatabaseClient
	cache              caching.Cache
	ctx                context.Context
	log                *logger.Logger
	jobs               *cron.PeriodicJobManager
	buildInfoService   *buildinfo.BuildInfoService
	accountService     *account.AccountService
	authSessionService *session.AuthSessionService
	realmlistService   *realmlist.RealmlistService
}

func NewAuthServer(config *config.Config, ctx context.Context, log *logger.Logger) *AuthServer {
	return &AuthServer{
		config: config,
		ctx:    ctx,
		log:    log,
		jobs:   cron.NewPeriodicJobManager(log, ctx),
	}
}

func (as *AuthServer) Initialize() error {
	if err := as.initializeDatabase(); err != nil {
		return fmt.Errorf("failed to initialize database: %v", err)
	}
	if err := as.initializeCache(); err != nil {
		return fmt.Errorf("failed to initialize cache: %v", err)
	}
	if err := as.initializeServices(); err != nil {
		return fmt.Errorf("failed to initialize auth server services: %v", err)
	}
	if err := as.initializeReocurringJobs(); err != nil {
		return fmt.Errorf("failed to initialize re-ocurring jobs: %v", err)
	}

	return nil
}

func (as *AuthServer) Shutdown() error {
	as.log.Infof("Stopping all re-ocurring jobs")
	as.jobs.StopAllJobs()

	as.log.Infof("Closing database connections")
	if err := as.db.Close(); err != nil {
		return fmt.Errorf("Failed to close database connection: %v", err)
	}

	return nil
}

func (as *AuthServer) HandlePacket(bytes []byte, ctx *server.ServerContext) error {
	if len(bytes) == 0 {
		return fmt.Errorf("invalid length for bytes: %v", len(bytes))
	}

	op := packets.PacketOpcode(bytes[0])
	switch op {
	case packets.OpCmdAuthLogonChallenge:
		return as.handleCmdAuthLogonChallenge(bytes, ctx)
	case packets.OpCmdAuthLogonProof:
		return as.handleCmdAuthLogonProof(bytes, ctx)
	default:
		as.log.Warnf("Unknown packet opcode: %v", op)
		as.sendAuthLogonChallengeFailure(packets.WowFailDisconnected, ctx)
	}

	return nil
}

func (as *AuthServer) initializeDatabase() error {
	as.log.Info("Initializing database connection")
	dbUrl, err := url.Parse(as.config.Database.Server)
	if err != nil {
		return fmt.Errorf("failed to parse database url: %v", err)
	}

	as.log.Info("Checking if database exists")
	exists, err := database.DatabaseExists(as.ctx, dbUrl.String(), as.log)
	if err != nil {
		return fmt.Errorf("failed to check if database exists: %v", err)
	}
	if !exists {
		as.log.Info("Database does not exist, creating now")
		if err = database.CreateDatabase(as.ctx, dbUrl.String(), as.log); err != nil {
			return fmt.Errorf("failed to create database: %v", err)
		}
	}

	as.log.Info("Connecting to database")
	as.db, err = database.OpenDatabaseClient(dbUrl.String(), as.ctx, as.log)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %v", err)
	}

	as.log.Info("Performing any needed database migrations")
	if err = as.db.PerformMigrations(authdb.Migrations); err != nil {
		return fmt.Errorf("failed to perform database migrations: %v", err)
	}

	as.log.Info("Preparing queries")
	if err = as.db.PrepareStatementMany(authdb.QueryPaths, authdb.Queries); err != nil {
		return fmt.Errorf("failed to prepare queries: %v", err)
	}

	return nil
}

func (as *AuthServer) initializeCache() error {
	as.log.Info("Initializing cache")
	as.cache = caching.NewInMemoryCache()
	return nil
}

func (as *AuthServer) initializeServices() error {
	as.log.Info("Initializing and loading build info from database")
	as.buildInfoService = buildinfo.NewBuildInfoService(as.db, as.cache)
	if err := as.buildInfoService.PopulateCache(); err != nil {
		return fmt.Errorf("failed to populate build info cache: %v", err)
	}

	as.log.Infof("Initializing and loading initial realmlists from database")
	as.realmlistService = realmlist.NewRealmlistService(as.db, as.cache)
	if err := as.realmlistService.PopulateCache(); err != nil {
		return fmt.Errorf("failed to populate realmlist cache: %v", err)
	}

	as.log.Infof("Initializing account service")
	as.accountService = account.NewAccountService(as.db)

	as.log.Infof("Initializing session service")
	as.authSessionService = session.NewAuthSessionService()

	return nil
}

func (as *AuthServer) initializeReocurringJobs() error {
	if as.config.Auth.RealmsUpdateDelay > 0 {
		as.log.Infof("Setting up realmlist update job for every: %v", as.config.Auth.RealmsUpdateDelay)
		if err := as.jobs.StartJob("realmlist-update", as.config.Auth.RealmsUpdateDelay, func(ctx context.Context) {
			as.log.Debugf("Updating realmlist cache")
			if err := as.realmlistService.PopulateCache(); err != nil {
				as.log.Errorf("Failed to update realmlist cache: %v", err)
			}
		}); err != nil {
			as.log.Errorf("Failed to start realmlist-update job: %v", err)
		}
	}

	return nil
}

func (as *AuthServer) handleCmdAuthLogonChallenge(bytes []byte, ctx *server.ServerContext) error {
	pkt, err := packets.DecodeCmdAuthLogonChallengeClient(bytes)
	if err != nil {
		return fmt.Errorf("failed to decode packet %s: %v", packets.PacketOpcode(pkt.Opcode), err)
	}

	as.log.Debugf("Obtaining login challenge for account: %v", pkt.AccountName)
	challenge, err := as.accountService.GetAccountChallenge(pkt.AccountName)
	if err != nil {
		as.sendAuthLogonChallengeFailure(packets.WowFailDbBusy, ctx)
		return err
	}

	if challenge == nil {
		as.log.Warnf("Unknown account login attempt, no challenge found for username: %v", pkt.AccountName)
		as.sendAuthLogonChallengeFailure(packets.WowFailUnknownAccount, ctx)
		return nil
	}

	as.log.Debugf("Logon Challenge for account: %v: %v", pkt.AccountName, challenge)

	ip := ctx.Client.Addr()
	if challenge.Locked && challenge.LastIp != ip.IP.String() {
		// NOTE: We should probably cast the ip from the database record to a net.TCPAddr since the database only
		// returns a string and could be malformed
		as.log.Warnf("Account '%v' is locked to ip '%v', and attempted to login from a different ip '%v'", challenge.Username, challenge.LastIp, ip.IP.String())
		as.sendAuthLogonChallengeFailure(packets.WowFailLockedEnforced, ctx)
		return nil
	}

	// TODO: Perform country locking checking

	if challenge.IsBanned {
		if challenge.IsBannedPermanently {
			as.log.Warnf("Banned account '%v' attempted to login from '%v'", challenge.Username, ip.String())
			as.sendAuthLogonChallengeFailure(packets.WowFailBanned, ctx)
			return nil
		} else {
			as.log.Warnf("Suspended account '%v' attempted to login from '%v'", challenge.Username, ip.String())
			as.sendAuthLogonChallengeFailure(packets.WowFailSuspended, ctx)
			return nil
		}
	}

	// TODO: TOTP security checking

	// NOTE: Need to store client auth sessions between packets to reference its private key while in the auth flow
	privateKey, err := utilbytes.GenerateRandom(srp6.PrivateKeySize)
	if err != nil {
		as.log.Errorf("Failed to generate server public key for account: '%v': %v", challenge.Username, err)
		as.sendAuthLogonChallengeFailure(packets.WowFailDisconnected, ctx)

		return err
	}

	publicKey := srp6.CalculateServerPublicKey(challenge.Verifier, privateKey)
	acceptedBuild, err := as.buildInfoService.IsAcceptedBuild(uint32(pkt.Build))
	if err != nil {
		as.log.Errorf("Failed to check if client build (%v) is acceptable for account %v: %v", pkt.Build, challenge.Username, err)
		as.sendAuthLogonChallengeFailure(packets.WowFailDisconnected, ctx)

		return err
	}

	if !acceptedBuild {
		as.log.Warnf("Logon attempt for unaccepted client build (%v) from account %v [%v]", pkt.Build, challenge.Username, ip.String())
		as.sendAuthLogonChallengeFailure(packets.WowFailVersionInvalid, ctx)

		return nil
	}

	resp := packets.CmdAuthLogonChallengeServer{
		Opcode:            uint8(packets.OpCmdAuthLogonChallenge),
		ProtocolVersion:   0x00,
		Result:            uint8(packets.WowSuccess),
		ServerPublicKey:   publicKey,
		GeneratorLength:   uint8(srp6.GeneratorSize),
		Generator:         uint8(srp6.G.Uint64()),
		LargeSafePrimeLen: uint8(srp6.LargeSafePrimeSize),
		LargeSafePrime:    srp6.LargeSafePrime,
		Salt:              challenge.Salt,
		CrcSalt:           srp6.CrcSalt,
	}

	respBytes := resp.Encode()
	ctx.Client.Write(respBytes)

	as.authSessionService.New(
		ctx.Client.Id,
		pkt.Build,
		as.buildInfoService.ExpansionFlag(pkt.Build),
		pkt.OS,
		locale.ValueFromName(pkt.Locale),
		time.Duration(pkt.WorldRegionBias)*time.Minute,
		challenge,
		privateKey,
		publicKey,
	)

	return nil
}

func (as *AuthServer) handleCmdAuthLogonProof(bytes []byte, ctx *server.ServerContext) error {
	pkt, err := packets.DecodeCmdAuthLogonProofClient(bytes)
	if err != nil {
		return fmt.Errorf("failed to decode packet %s: %v", packets.PacketOpcode(pkt.Opcode), err)
	}

	ip := ctx.Client.Addr()

	session, found := as.authSessionService.Get(ctx.Client.Id)
	if !found {
		as.log.Warnf("Could not find ongoing auth session for connection id: %v", ctx.Client.Id)
		as.sendAuthLogonProofFailure(packets.WowFailUnknownAccount, ctx)

		return nil
	}

	if session.ExpansionVersion == buildinfo.ExpansionNoValid {
		as.log.Warnf("Client (%v) is attempting to connect using an invalid version (%v): %v", ctx.Client.Id, session.Build, ip.String())
		as.sendAuthLogonProofFailure(packets.WowFailUnknownAccount, ctx)

		return nil
	}

	sessionKey, valid := srp6.VerifyClientProof(
		strings.ToUpper(session.Challenge.Username),
		session.Challenge.Salt,
		session.Challenge.Verifier,
		session.PrivateKey,
		session.PublicKey,
		pkt.ClientPublicKey,
		pkt.ClientProof,
	)

	if !valid {
		as.log.Warnf("Invalid login attempt for client (%v): %v", ctx.Client.Id, ip.String())
		as.sendAuthLogonProofFailure(packets.WowFailUnknownAccount, ctx)

		// TODO: Implement invalid logon attempt checking and banning/suspending if max attempts is reached

		return nil
	}

	// TODO: Implement client version checking with CrcHash against clients

	serverProof := srp6.CalculateServerProof(
		pkt.ClientPublicKey,
		pkt.ClientProof,
		sessionKey,
	)

	resp := packets.CmdAuthLogonProofServer{
		Opcode:           uint8(packets.OpCmdAuthLogonProof),
		Result:           uint8(packets.WowSuccess),
		ServerProof:      serverProof,
		AccountFlag:      uint32(packets.GameAccountFlagProPass),
		HardwareSurveyId: 0x00,
		LoginFlags:       0x00,
	}

	respBytes := resp.Encode()
	ctx.Client.Write(respBytes)

	_, err = as.db.ExecutePrepared(authdb.AuthUpdateLogonProof,
		sessionKey,
		ip.IP.String(),
		session.Locale,
		session.OS,
		int16(session.TimezoneOffset/time.Minute),
		session.Challenge.Username,
	)

	if err != nil {
		as.log.Errorf("Error trying to update account logon database record for account %v: %v", session.Challenge.Username, err)
		return err
	}

	return nil
}

func (as *AuthServer) sendAuthLogonChallengeFailure(result packets.AuthResult, ctx *server.ServerContext) {
	resp := packets.CmdAuthLogonChallengeServer{
		Opcode:          uint8(packets.OpCmdAuthLogonChallenge),
		ProtocolVersion: 0x00,
		Result:          uint8(result),
	}

	bytes := resp.Encode()
	ctx.Client.Write(bytes)
}

func (as *AuthServer) sendAuthLogonProofFailure(result packets.AuthResult, ctx *server.ServerContext) {
	resp := packets.CmdAuthLogonProofServer{
		Opcode: uint8(packets.OpCmdAuthLogonProof),
		Result: uint8(result),
	}

	bytes := resp.Encode()
	ctx.Client.Write(bytes)
}
