package server

import (
	"context"
	"net"
	"sync"

	"github.com/rs/zerolog"
)

type Server[S any, H PacketHandler[S]] struct {
	listener net.Listener
	sessions *SessionManager
	handler H
	state *S
	ctx context.Context
	cancel context.CancelFunc
	wg sync.WaitGroup
	log *zerolog.Logger
}

func NewServer[S any, H PacketHandler[S]](state S, handler H, logger *zerolog.Logger) (*Server[S, H], error) {
	ctx, cancel := context.WithCancel(context.Background())
	return &Server[S, H]{
		sessions: NewSessionManager(logger),
		ctx: ctx,
		cancel: cancel,
	}, nil
}

func (s *Server[S, H]) Start(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	s.listener = ln
	s.log.Info().Msgf("Listening on %s", addr)
	s.wg.Add(1)

	go func() {
		defer s.wg.Done()
		for {
			conn, err := s.listener.Accept()
			if err != nil {
				select {
				case <-s.ctx.Done():
					return
				default:
					s.log.Info().Err(err).Msgf("Accept error: %v", err)
					continue
				}
			}

			s.handleNewConnection(conn)
		}
	}()

	return nil
}

func (s *Server[S, H]) Shutdown() {
	s.log.Info().Msg("Shutting down server")

	s.cancel()
	s.listener.Close()
	s.wg.Wait()

	s.log.Info().Msg("Server has been shutdown")
}

func (s *Server[S, H]) handleNewConnection(conn net.Conn) {
	session := s.sessions.NewSession(conn)

	s.log.Info().Msgf("New connection: session %d from %s", session.ID, session.Conn.RemoteAddr())
	s.wg.Add(2)
	go func() {
		defer s.wg.Done()
		defer s.sessions.RemoveSession(session.ID)
		session.readLoop(s.handlePacket)
	}()

	go func() {
		defer s.wg.Done()
		session.writeLoop()
	}()
}
