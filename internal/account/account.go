package account

import (
	"database/sql"
	"errors"

	"github.com/davidaaronburns/voidcore/internal/database"
	authdb "github.com/davidaaronburns/voidcore/internal/database/auth"
)

type AccountChallenge struct {
	ID                  uint32  `db:"id"`
	Username            string  `db:"username"`
	Locked              bool    `db:"locked"`
	LockCountry         string  `db:"lock_country"`
	LastIp              string  `db:"last_ip"`
	FailedLogins        uint32  `db:"failed_logins"`
	TotpSecret          []byte  `db:"totp_secret"`
	Salt                []byte  `db:"salt"`
	Verifier            []byte  `db:"verifier"`
	IsBanned            bool    `db:"is_banned"`
	IsBannedPermanently bool    `db:"is_banned_permanently"`
	SecurityLevel       *uint16 `db:"security_level"`
}

type AccountService struct {
	db *database.DatabaseClient
}

func NewAccountService(db *database.DatabaseClient) *AccountService {
	return &AccountService{
		db,
	}
}

func (a *AccountService) GetAccountChallenge(username string) (*AccountChallenge, error) {
	var challenge AccountChallenge
	if err := a.db.QueryPreparedSingle(authdb.AuthSelectLogonChallenge, &challenge, username); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return &challenge, nil
}
