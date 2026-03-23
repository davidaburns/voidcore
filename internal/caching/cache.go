package caching

import "time"

type Cache interface {
	Set(key string, value any)
	SetTtl(key string, value any, ttl time.Duration)
	Get(key string) (any, bool)
	Delete(key string)
}
