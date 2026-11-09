package user

import (
	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
)

func RegisterRoutes(a huma.API, dal db.DAL, infoCache *memcache.Cache, opts ...bool) {
	registerInfo(a, dal, infoCache, opts...)
	registerDelete(a, dal)
}
