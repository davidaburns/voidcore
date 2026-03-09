package server

type ServerContext struct {
	Sessions *SessionManager
	Client   *Session
}
