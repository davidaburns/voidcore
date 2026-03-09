package server

import (
	"context"
	"net"
	"sync"

	"github.com/davidaaronburns/voidcore/internal/logger"
)

type SessionManager struct {
	nextId     uint64
	sessions   map[uint64]*Session
	sessionsMu sync.RWMutex
	log        *logger.Logger
}

func NewSessionManager(log *logger.Logger) *SessionManager {
	return &SessionManager{
		nextId:   1,
		sessions: make(map[uint64]*Session),
		log:      log,
	}
}

func (sm *SessionManager) NewSession(
	conn net.Conn,
	wg *sync.WaitGroup,
	ctx context.Context,
) *Session {
	sm.sessionsMu.Lock()
	id := sm.nextId
	sm.sessions[id] = &Session{
		Id:    id,
		Conn:  conn,
		ctx:   ctx,
		wg:    wg,
		log:   sm.log,
		write: make(chan []byte),
	}

	sm.nextId += 1
	sm.sessionsMu.Unlock()

	return sm.sessions[id]
}

func (sm *SessionManager) StopSession(id uint64) {
	sm.sessionsMu.Lock()
	defer sm.sessionsMu.Unlock()

	if session, ok := sm.sessions[id]; ok {
		session.Close()
		delete(sm.sessions, id)
	} else {
		sm.log.Warnf("Attempting to stop unknown session: %v", id)
	}
}

func (sm *SessionManager) StopSessions() {
	sm.sessionsMu.Lock()
	defer sm.sessionsMu.Unlock()

	for _, session := range sm.sessions {
		session.Close()
	}

	sm.sessions = make(map[uint64]*Session)
}
