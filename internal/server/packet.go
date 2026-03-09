package server

type PacketHandler func([]byte, *ServerContext) error
