package auth

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS

//go:embed queries/*.sql
var Queries embed.FS

const (
	AuthSelectLogonChallenge string = "queries/select_logon_challenge.sql"
	AuthSelectBuildInfo      string = "queries/select_build_info.sql"
	AuthSelectRealmlist      string = "queries/select_realmlist.sql"
	AuthUpdateLogonProof     string = "queries/update_logon_proof.sql"
)

var QueryPaths []string = []string{
	AuthSelectLogonChallenge,
	AuthSelectBuildInfo,
	AuthSelectRealmlist,
	AuthUpdateLogonProof,
}
