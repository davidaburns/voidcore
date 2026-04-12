package session

import (
	"sync"

	"github.com/davidaaronburns/voidcore/internal/account"
)

type AuthSession struct {
	Challenge *account.AccountChallenge
	PrivateKey []byte
}

type AuthSessionService struct {
	sessions map[uint64]*AuthSession
	mu sync.RWMutex
}

func NewAuthSessionService() *AuthSessionService {
	return &AuthSessionService{
		sessions: make(map[uint64]*AuthSession),
	}
}

func (as *AuthSessionService) New(connId uint64, challenge *account.AccountChallenge, privateKey []byte) {
	as.mu.Lock()
	defer as.mu.Unlock()

	as.sessions[connId] = &AuthSession{
		Challenge: challenge,
		PrivateKey: privateKey,
	}
}

func (as *AuthSessionService) Get(connId uint64) *AuthSession {
	as.mu.RLock()
	defer as.mu.RUnlock()

	if item, found := as.sessions[connId]; found {
		return item
	}

	return nil
}

func (as *AuthSessionService) Update(connId uint64, session *AuthSession) {
	as.mu.Lock()
	defer as.mu.Unlock()
}

func (as *AuthSessionService) Remove(connId uint64) {
	as.mu.Lock()
	defer as.mu.Unlock()
}
