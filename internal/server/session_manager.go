package server

import (
	"net"
	"sync"

	"github.com/rs/zerolog"
)

type SessionManager struct {
	sessions map[uint64]*Session
	sessionsMu sync.RWMutex
	nextID uint64
	log *zerolog.Logger
}

func NewSessionManager(log *zerolog.Logger) *SessionManager {
	return &SessionManager{
		sessions: make(map[uint64]*Session),
		nextID: 1,
		log: log,
	}
}

func (sm* SessionManager) NewSession(conn net.Conn) *Session {
	sm.sessionsMu.Lock()
	id := sm.nextID
	sm.nextID += 1
	session := NewSession(id, conn, 256, sm.log)
	sm.sessions[id] = session
	sm.sessionsMu.Unlock()

	return session
}

func (sm *SessionManager) RemoveSession(id uint64) {
	sm.sessionsMu.Lock()
	if sess, ok := sm.sessions[id]; ok {
		sess.Close()
		delete(sm.sessions, id)
	}

	sm.sessionsMu.Unlock()
}
