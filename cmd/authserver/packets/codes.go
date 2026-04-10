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

type AuthResult uint8

const (
	WowSuccess                              AuthResult = 0x00
	WowFailBanned                           AuthResult = 0x03
	WowFailUnknownAccount                   AuthResult = 0x04
	WowFailIncorrectPassword                AuthResult = 0x05
	WowFailAlreadyOnline                    AuthResult = 0x06
	WowFailNoTime                           AuthResult = 0x07
	WowFailDbBusy                           AuthResult = 0x08
	WowFailVersionInvalid                   AuthResult = 0x09
	WowFailVersionUpdate                    AuthResult = 0x0A
	WowFailInvalidServer                    AuthResult = 0x0B
	WowFailSuspended                        AuthResult = 0x0C
	WowFailNoAccess                         AuthResult = 0x0D
	WowSuccessSurvey                        AuthResult = 0x0E
	WowFailParentControl                    AuthResult = 0x0F
	WowFailLockedEnforced                   AuthResult = 0x10
	WowFailTrialEnded                       AuthResult = 0x11
	WowFailUseBattleNet                     AuthResult = 0x12
	WowFailAntiIndulgence                   AuthResult = 0x13
	WowFailExpired                          AuthResult = 0x14
	WowFailNoGameAccount                    AuthResult = 0x15
	WowFailChargeback                       AuthResult = 0x16
	WowFailInternetGameRoomWithoutBattleNet AuthResult = 0x17
	WowFailGameAccountLocked                AuthResult = 0x18
	WowFailUnlockableLock                   AuthResult = 0x19
	WowFailConversionRequired               AuthResult = 0x20
	WowFailDisconnected                     AuthResult = 0xFF
)

type GameAccountFlag uint32

const (
	GameAccountFlagGm                  GameAccountFlag = 0x00000001
	GameAccountFlagNoKick              GameAccountFlag = 0x00000002
	GameAccountFlagCollector           GameAccountFlag = 0x00000004
	GameAccountFlagWowTrial            GameAccountFlag = 0x00000008
	GameAccountFlagCancelled           GameAccountFlag = 0x00000010
	GameAccountFlagIgr                 GameAccountFlag = 0x00000020
	GameAccountFlagWholeSaler          GameAccountFlag = 0x00000040
	GameAccountFlagPrivileged          GameAccountFlag = 0x00000080
	GameAccountFlagEuForbidElv         GameAccountFlag = 0x00000100
	GameAccountFlagEuForbidBilling     GameAccountFlag = 0x00000200
	GameAccountFlagWowRestricted       GameAccountFlag = 0x00000400
	GameAccountFlagReferral            GameAccountFlag = 0x00000800
	GameAccountFlagBlizzard            GameAccountFlag = 0x00001000
	GameAccountFlagRecurringBilling    GameAccountFlag = 0x00002000
	GameAccountFlagNoElectUp           GameAccountFlag = 0x00004000
	GameAccountFlagKrCertificate       GameAccountFlag = 0x00008000
	GameAccountFlagExpansionCollector  GameAccountFlag = 0x00010000
	GameAccountFlagDisableVoice        GameAccountFlag = 0x00020000
	GameAccountFlagDisableVoiceSpeak   GameAccountFlag = 0x00040000
	GameAccountFlagReferralResurrect   GameAccountFlag = 0x00080000
	GameAccountFlagEuForbidCc          GameAccountFlag = 0x00100000
	GameAccountFlagOpenBetaDell        GameAccountFlag = 0x00200000
	GameAccountFlagProPass             GameAccountFlag = 0x00400000
	GameAccountFlagProPassLock         GameAccountFlag = 0x00800000
	GameAccountFlagPendingUpgrade      GameAccountFlag = 0x01000000
	GameAccountFlagRetailFromTrial     GameAccountFlag = 0x02000000
	GameAccountFlagExpansion2Collector GameAccountFlag = 0x04000000
	GameAccountFlagOvermindLinked      GameAccountFlag = 0x08000000
	GameAccountFlagDemos               GameAccountFlag = 0x10000000
	GameAccountFlagDeathKnightOk       GameAccountFlag = 0x20000000
)

type ExpansionFlags uint8

const (
	ExpansionNoValid ExpansionFlags = 0x0
	ExpansionPreBc   ExpansionFlags = 0x1
	ExpansionPostBc  ExpansionFlags = 0x2
)
