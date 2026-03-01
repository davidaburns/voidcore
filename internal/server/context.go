package server

import "github.com/rs/zerolog"

type ServerContext[State any] struct {
	state *State
	sessions *SessionManager
	log *zerolog.Logger
}
