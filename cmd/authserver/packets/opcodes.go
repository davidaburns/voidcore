package packets

type PacketOpcode uint8

const (
	OpCmdAuthLogonChallenge     PacketOpcode = 0x00
	OpCmdAuthLogonProof         PacketOpcode = 0x01
	OpCmdAuthReconnectChallenge PacketOpcode = 0x02
	OpCmdAuthReconnectProof     PacketOpcode = 0x03
	OpCmdSurveyResult           PacketOpcode = 0x04
	OpCmdRealmList              PacketOpcode = 0x10
	OpCmdXferInitiate           PacketOpcode = 0x30
	OpCmdXferData               PacketOpcode = 0x31
	OpCmdXferAccept             PacketOpcode = 0x32
	OpCmdXferResume             PacketOpcode = 0x33
	OpCmdXferCancel             PacketOpcode = 0x34
)

func (p PacketOpcode) String() string {
	switch p {
	case OpCmdAuthLogonChallenge:
		return "CMD_AUTH_LOGON_CHALLENGE"
	case OpCmdAuthLogonProof:
		return "CMD_AUTH_LOGON_PROOF"
	case OpCmdAuthReconnectChallenge:
		return "CMD_AUTH_RECONNECT_CHALLENGE"
	case OpCmdAuthReconnectProof:
		return "CMD_AUTH_RECONNECT_PROOF"
	case OpCmdSurveyResult:
		return "CMD_SURVEY_RESULT"
	case OpCmdRealmList:
		return "CMD_REALM_LIST"
	case OpCmdXferInitiate:
		return "CMD_XFER_INITIATE"
	case OpCmdXferData:
		return "CMD_XFER_DATA"
	case OpCmdXferAccept:
		return "CMD_XFER_ACCEPT"
	case OpCmdXferCancel:
		return "CMD_XFER_CANCEL"
	default:
		return "CMD_UNKNOWN"
	}
}
