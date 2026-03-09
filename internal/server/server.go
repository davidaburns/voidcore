package server

import (
	"context"
	"net"
	"sync"

	"github.com/davidaaronburns/voidcore/internal/logger"
)

type Server struct {
	listener       net.Listener
	sessionManager *SessionManager
	wg             sync.WaitGroup
	log            *logger.Logger
}

func NewServer(ctx context.Context, log *logger.Logger) *Server {
	return &Server{
		sessionManager: NewSessionManager(log),
		log:            log,
	}
}

func (s *Server) Start(addr string, ctx context.Context, handler PacketHandler) error {
	var err error
	s.listener, err = net.Listen("tcp", addr)
	if err != nil {
		s.log.Errorf("Error listening for connection: %v", err)
		return err
	}

	s.log.Infof("Listening on %v", s.listener.Addr())
	s.acceptConnections(ctx, handler)
	return nil
}

func (s *Server) Shutdown() {
	s.log.Infof("Shutting down the server")
	s.sessionManager.StopSessions()
}

func (s *Server) acceptConnections(ctx context.Context, handler PacketHandler) {
	go func() {
		<-ctx.Done()
		s.listener.Close()
	}()

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return
			}

			s.log.Errorf("Error accepting connection: %v", err)
			continue
		}

		s.wg.Add(1)
		session := s.sessionManager.NewSession(conn, &s.wg, ctx)
		session.Handler = s.wrapPacketHandler(handler, session)

		go session.Start()

		s.log.Debugf("Connection from: %v", session.Conn.RemoteAddr())
	}
}

func (s *Server) wrapPacketHandler(handler PacketHandler, session *Session) func([]byte) error {
	ctx := &ServerContext{
		Sessions: s.sessionManager,
		Client:   session,
	}

	return func(bytes []byte) error {
		return handler(bytes, ctx)
	}
}
