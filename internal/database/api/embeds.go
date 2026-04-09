package api

import "embed"

//go:embed queries/*.sql
var Queries embed.FS

const (
	AccountCreate              string = "queries/account_create.sql"
	AccountInitRealmCharacters string = "queries/account_init_realm_characters.sql"
	AccountSelectExists        string = "queries/account_select_exists.sql"
)

var QueryPaths []string = []string{
	AccountCreate,
	AccountInitRealmCharacters,
	AccountSelectExists,
}
