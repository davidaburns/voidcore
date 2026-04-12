package account

type SecurityFlag uint16

const (
	SecurityFlagPlayer        SecurityFlag = 0
	SecurityFlagModerator     SecurityFlag = 1
	SecurityFlagGameMaster    SecurityFlag = 2
	SecurityFlagAdministrator SecurityFlag = 3
)
