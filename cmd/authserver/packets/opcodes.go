package packets

type PacketOpcode uint8

const (
	OpCmdAuthLogonChallenge     PacketOpcode = 0x00
	OpCmdAuthLogonProof         PacketOpcode = 0x01
	OpCmdAuthReconnectChallenge PacketOpcode = 0x02
	OpCmdAuthReconnectProof     PacketOpcode = 0x03
	OpCmdSurveyResult           PacketOpcode = 0x04
	OpCmdRealmList              PacketOpcode = 0x10
)
