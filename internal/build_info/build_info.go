package buildinfo

import (
	"github.com/davidaaronburns/voidcore/internal/caching"
	"github.com/davidaaronburns/voidcore/internal/database"
	authdb "github.com/davidaaronburns/voidcore/internal/database/auth"
)

const buildInfoCacheKey string = "build_info"
const maxPreBcClientBuild uint16 = 6141

type ExpansionFlag uint8

const (
	ExpansionNoValid ExpansionFlag = 0x0
	ExpansionPreBc   ExpansionFlag = 0x1
	ExpansionPostBc  ExpansionFlag = 0x2
)

type BuildInfo struct {
	Build          uint32  `db:"build"`
	MajorVersion   *uint32 `db:"majorversion"`
	MinorVersion   *uint32 `db:"minorversion"`
	BugfixVersion  *uint32 `db:"bugfixversion"`
	HotfixVersion  *string `db:"hotfixversion"`
	Platform       string  `db:"platform"`
	ExecutableHash []byte  `db:"executablehash"`
}

type BuildInfoService struct {
	db    *database.DatabaseClient
	cache caching.Cache
}

func NewBuildInfoService(db *database.DatabaseClient, cache caching.Cache) *BuildInfoService {
	return &BuildInfoService{
		db,
		cache,
	}
}

func (bi *BuildInfoService) PopulateCache() error {
	builds, err := bi.getMany()
	if err != nil {
		return err
	}

	bi.cache.Set(buildInfoCacheKey, builds)
	return nil
}

func (bi *BuildInfoService) Get() ([]BuildInfo, error) {
	if item, exists := bi.cache.Get(buildInfoCacheKey); exists {
		if results, ok := item.([]BuildInfo); ok {
			return results, nil
		}
	}

	builds, err := bi.getMany()
	if err != nil {
		return nil, err
	}

	bi.cache.Set(buildInfoCacheKey, builds)
	return builds, nil
}

func (bi *BuildInfoService) IsAcceptedBuild(build uint32) (bool, error) {
	builds, err := bi.Get()
	if err != nil {
		return false, err
	}

	for _, b := range builds {
		if b.Build == build {
			return true, nil
		}
	}

	return false, nil
}

func (bi *BuildInfoService) ExpansionFlag(build uint16) ExpansionFlag {
	switch {
	case build <= maxPreBcClientBuild:
		return ExpansionPreBc
	case build > maxPreBcClientBuild:
		return ExpansionPostBc
	default:
		return ExpansionNoValid
	}
}

func (bi *BuildInfoService) getMany() ([]BuildInfo, error) {
	var results []BuildInfo
	if err := bi.db.QueryPrepared(authdb.AuthSelectBuildInfo, &results); err != nil {
		return nil, err
	}

	return results, nil
}
