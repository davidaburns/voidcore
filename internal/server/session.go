package server

import (
	"bufio"
	"net"
	"sync"

	"github.com/rs/zerolog"
)

type Session struct {
	ID uint64
	Conn net.Conn
	sendCh chan Packet
	done chan struct{}
	closeOnce sync.Once
	log *zerolog.Logger
}

func NewSession(id uint64, conn net.Conn, sendBufferSize int, log *zerolog.Logger) *Session {
	return &Session {
		ID: id,
		Conn: conn,
		sendCh: make(chan Packet, sendBufferSize),
		done: make(chan struct{}),
		log: log,
	}
}

func (s* Session) Send(pkt Packet) bool {
	select {
	case s.sendCh <-pkt:
		return true
	case <-s.done:
		return false
	default:
		s.log.Warn().Msgf("Session %d send buffer full, dropping packet opcode=0x%04X", s.ID, pkt.Opcode)
		return false
	}
}

func (s* Session) SendSync(pkt Packet) bool {
	select {
	case s.sendCh <-pkt:
		return true
	case <-s.done:
		return false
	}
}

func (s *Session) Close() {
	s.closeOnce.Do(func() {
		close(s.done)
		s.Conn.Close()
	})
}

func (s *Session) writeLoop() {
	writer := bufio.NewWriter(s.Conn)
	defer s.Close()

	for {
		select {
		case pkt := <-s.sendCh:
			if err := writePacket(writer, pkt); err != nil {
				s.log.Err(err).Msgf("Session %d write error: %v", s.ID, err)
				return
			}

			n := len(s.sendCh)
			for i := 0; i < n; i++ {
				pkt = <-s.sendCh
				if err := writePacket(writer, pkt); err != nil {
					s.log.Err(err).Msgf("Session %d write error: %v", s.ID, err)
					return
				}
			}

			if err := writer.Flush(); err != nil {
				s.log.Err(err).Msgf("Session %d flush error: %v", s.ID, err)
				return
			}
		case <-s.done:
			return
		}
	}
}

func (s *Session) readLoop(handler func(*Session, *Packet)) {
	defer s.Close()
	buf := make([]byte, 4096)

	for {
		n, err := s.Conn.Read(buf)
		if err != nil {
			s.log.Err(err).Msgf("Session %d read error: %v", s.ID, err)
			return
		}

		if n < 4 {
			continue
		}
	}
}

func writePacket(w *bufio.Writer, pkt Packet) error {
	data, err := pkt.Encode()
	if err != nil {
		return err
	}

	_, err = w.Write(data)
	return err
}
