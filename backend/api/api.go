package api

import (
	"time"

	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/api/ping"
	"github.com/Alia5/steaminputdb.com/api/search"
	"github.com/Alia5/steaminputdb.com/api/sixdownloads"
	"github.com/Alia5/steaminputdb.com/api/steam"
	"github.com/Alia5/steaminputdb.com/api/userreport"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
)

const (
	userInfoCacheValidity = 30 * time.Minute
	userInfoCacheMaxItems = 1000
)

func RegisterAPI(a huma.API, dal db.DAL) {
	userInfoCache := memcache.New(userInfoCacheValidity, userInfoCacheMaxItems)
	ping.RegisterRoutes(a)
	steam.RegisterRoutes(a, dal, userInfoCache)
	search.RegisterRoutes(a, dal)
	sixdownloads.RegisterRoutes(a, dal)
	userreport.RegisterRoutes(a, dal, userInfoCache)
}
