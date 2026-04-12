package server

import (
	"context"
	"io"
	"net"
	"sync"
	"time"

	"github.com/davidaaronburns/voidcore/internal/logger"
)

type Session struct {
	Id        uint64
	Conn      net.Conn
	Handler   func([]byte) error
	write     chan []byte
	ctx       context.Context
	wg        *sync.WaitGroup
	closeOnce sync.Once
	log       *logger.Logger
}

func (s *Session) Addr() *net.TCPAddr {
	// NOTE: We should probably not just blindly return the attempted cast, but since we're going
	// to already have the Conn, I am confident that we can just cast it and not worry about error handling.
	// If this does become an issue down the road, then we will change this
	return s.Conn.RemoteAddr().(*net.TCPAddr)
}

func (s *Session) Start() {
	defer s.Close()
	defer s.wg.Done()

	errCh := make(chan error, 2)

	s.wg.Go(func() {
		buffer := make([]byte, 1500)
		for {
			select {
			case <-s.ctx.Done():
				return
			default:
				n, err := s.Conn.Read(buffer)
				if err != nil {
					errCh <- err
					return
				}

				if n > 0 {
					pkt := make([]byte, n)
					copy(pkt, buffer[:n])

					if err := s.Handler(pkt); err != nil {
						s.log.Errorf("Failed handling incoming packet from session %v: %v", s.Id, err)
						return
					}
				}
			}
		}
	})

	s.wg.Go(func() {
		for {
			select {
			case <-s.ctx.Done():
				for {
					select {
					case bytes := <-s.write:
						if _, err := s.Conn.Write(bytes); err != nil {
							s.log.Errorf("Failed flushing write channel to session %v: %v", s.Id, err)
							return
						}
					default:
						return
					}
				}
			case bytes := <-s.write:
				n, err := s.Conn.Write(bytes)
				if err != nil {
					errCh <- err
					return
				}

				s.log.Debugf("Wrote %v bytes to session %v", n, s.Id)
			}
		}
	})

	go func() {
		<-s.ctx.Done()
		s.Conn.SetReadDeadline(time.Now())
	}()

	for {
		select {
		case <-s.ctx.Done():
			return
		case err := <-errCh:
			switch err {
			case io.EOF:
				s.log.Infof("Session %v closed the connection", s.Id)
			default:
				s.log.Errorf("Error reading bytes from session %v: %v", s.Id, err)
			}

			return
		}
	}
}

func (s *Session) Write(bytes []byte) {
	defer func() {
		if r := recover(); r != nil {
			s.log.Errorf("Attempted to write to a closed session %v", s.Id)
		}
	}()

	s.write <- bytes
}

func (s *Session) Close() {
	s.closeOnce.Do(func() {
		s.log.Debugf("Closing session %v", s.Id)
		err := s.Conn.Close()
		if err != nil {
			s.log.Errorf("Error closing session %v connection: %v", s.Id, err)
		}

		close(s.write)
	})
}
