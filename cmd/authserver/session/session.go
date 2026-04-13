package session

import (
	"sync"
	"time"

	"github.com/davidaaronburns/voidcore/internal/account"
	buildinfo "github.com/davidaaronburns/voidcore/internal/build_info"
)

type AuthSession struct {
	Build            uint16
	ExpansionVersion buildinfo.ExpansionFlag
	OS               string
	Locale           uint8
	TimezoneOffset   time.Duration
	Challenge        *account.AccountChallenge
	PrivateKey       []byte
	PublicKey        []byte
}

type AuthSessionService struct {
	sessions map[uint64]*AuthSession
	mu       sync.RWMutex
}

func NewAuthSessionService() *AuthSessionService {
	return &AuthSessionService{
		sessions: make(map[uint64]*AuthSession),
	}
}

func (as *AuthSessionService) New(
	connId uint64,
	build uint16,
	expansionVersion buildinfo.ExpansionFlag,
	os string,
	locale uint8,
	timezoneBias time.Duration,
	challenge *account.AccountChallenge,
	privateKey []byte,
	publicKey []byte,
) {
	as.mu.Lock()
	defer as.mu.Unlock()

	as.sessions[connId] = &AuthSession{
		Build:            build,
		ExpansionVersion: expansionVersion,
		OS:               os,
		Locale:           locale,
		TimezoneOffset:   timezoneBias,
		Challenge:        challenge,
		PrivateKey:       privateKey,
		PublicKey:        publicKey,
	}
}

func (as *AuthSessionService) Get(connId uint64) (*AuthSession, bool) {
	as.mu.RLock()
	defer as.mu.RUnlock()

	item, found := as.sessions[connId]
	return item, found
}

func (as *AuthSessionService) Update(connId uint64, session *AuthSession) {
	as.mu.Lock()
	defer as.mu.Unlock()
}

func (as *AuthSessionService) Remove(connId uint64) {
	as.mu.Lock()
	defer as.mu.Unlock()
}
