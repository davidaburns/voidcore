package main

import (
	"context"
	"fmt"
	"net/url"

	"github.com/davidaaronburns/voidcore/cmd/authserver/packets"
	buildinfo "github.com/davidaaronburns/voidcore/internal/build_info"
	"github.com/davidaaronburns/voidcore/internal/caching"
	"github.com/davidaaronburns/voidcore/internal/database"
	authdb "github.com/davidaaronburns/voidcore/internal/database/auth"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/davidaaronburns/voidcore/internal/server"
)

type AuthServer struct {
	config           *Config
	db               *database.DatabaseClient
	cache            caching.Cache
	ctx              context.Context
	log              *logger.Logger
	buildInfoService *buildinfo.BuildInfoService
}

func NewAuthServer(config *Config, ctx context.Context, log *logger.Logger) *AuthServer {
	return &AuthServer{
		config: config,
		ctx:    ctx,
		log:    log,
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

	return nil
}

func (as *AuthServer) HandlePacket(bytes []byte, ctx *server.ServerContext) error {
	if len(bytes) == 0 {
		return fmt.Errorf("invalid length for bytes: %v", len(bytes))
	}

	op := packets.PacketOpcode(bytes[0])
	switch op {
	case packets.OpCmdAuthLogonChallenge:
		pkt, err := packets.DecodeCmdAuthLogonChallengeClient(bytes)
		if err != nil {
			return fmt.Errorf("failed to decode packet %s: %v", op, err)
		}

		as.log.Infof("%v", pkt)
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
	as.log.Info("Initializing auth server services")

	as.log.Info("Initializing and loading build info from database")
	as.buildInfoService = buildinfo.NewBuildInfoService(as.db, as.cache)
	if err := as.buildInfoService.PopulateCache(); err != nil {
		return fmt.Errorf("failed to populate build info cache: %v", err)
	}

	return nil
}
