package main

import "embed"

//go:embed migrations/*.sql
var migrations embed.FS

//go:embed queries/*.sql
var queries embed.FS

const (
	AUTH_SELECT_LOGON_CHALLENGE string = "queries/select_logon_challenge.sql"
	AUTH_SELECT_BUILD_INFO      string = "queries/select_build_info.sql"
)

var queryPaths []string = []string{
	AUTH_SELECT_LOGON_CHALLENGE,
	AUTH_SELECT_BUILD_INFO,
}
