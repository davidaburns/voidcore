package realmlist

import (
	"github.com/davidaaronburns/voidcore/internal/caching"
	"github.com/davidaaronburns/voidcore/internal/database"
	authdb "github.com/davidaaronburns/voidcore/internal/database/auth"
)

const realmlistCacheKey string = "realmlist"

type Realmlist struct {
	ID                   uint32  `db:"id"`
	Name                 string  `db:"name"`
	Address              string  `db:"address"`
	LocalAddress         string  `db:"local_address"`
	LocalSubnetMask      string  `db:"local_subnet_mask"`
	Port                 uint32  `db:"port"`
	Icon                 uint16  `db:"icon"`
	Flag                 uint16  `db:"flag"`
	Timezone             uint16  `db:"timezone"`
	AllowedSecurityLevel uint16  `db:"allowed_security_level"`
	Population           float32 `db:"population"`
	GameBuild            uint32  `db:"game_build"`
}

type RealmlistService struct {
	db    *database.DatabaseClient
	cache caching.Cache
}

func NewRealmlistService(db *database.DatabaseClient, cache caching.Cache) *RealmlistService {
	return &RealmlistService{
		db,
		cache,
	}
}

func (rl *RealmlistService) PopulateCache() error {
	realms, err := rl.getMany()
	if err != nil {
		return err
	}

	rl.cache.Set(realmlistCacheKey, realms)
	return nil
}

func (rl *RealmlistService) Get() ([]Realmlist, error) {
	if item, exists := rl.cache.Get(realmlistCacheKey); exists {
		if results, ok := item.([]Realmlist); ok {
			return results, nil
		}
	}

	realms, err := rl.getMany()
	if err != nil {
		return nil, err
	}

	rl.cache.Set(realmlistCacheKey, realms)
	return realms, nil
}

func (rl *RealmlistService) getMany() ([]Realmlist, error) {
	var results []Realmlist
	if err := rl.db.QueryPrepared(authdb.AuthSelectRealmlist, &results); err != nil {
		return nil, err
	}

	return results, nil
}
