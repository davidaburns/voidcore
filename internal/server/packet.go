package server

type Packet struct {
	Opcode uint8
	Payload []byte
}

type PacketHandler[State any] interface {
	HandlePacket(ctx *ServerContext[State], session *Session, pkt Packet)
}
