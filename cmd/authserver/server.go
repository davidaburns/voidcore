package main

import (
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/davidaaronburns/voidcore/internal/server"
)

type AuthServer struct {
	log *logger.Logger
}

func NewAuthServer(log *logger.Logger) *AuthServer {
	return &AuthServer{
		log: log,
	}
}

func (as *AuthServer) HandlePacket(bytes []byte, ctx *server.ServerContext) error {
	// Just for testing purposes currently for testing how our packet handling infrastructure for
	// custom server packet handlers
	as.log.Infof("Handling packet of bytes from session %v: %v", ctx.Client.Id, bytes)
	ctx.Client.Write(bytes)
	return nil
}
