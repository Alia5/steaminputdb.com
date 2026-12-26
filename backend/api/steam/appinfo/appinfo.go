package appinfo

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/steam/client"
	"github.com/danielgtaylor/huma/v2"
)

const (
	dbMaxAge           = 24 * time.Hour
	reconnectTimeout   = 10 * time.Second
	steamClientTimeout = 10 * time.Second

	bigPictureConfigsAppID       uint32 = 769
	legacyBigPictureConfigsAppID uint32 = 413090
)

var specialAppNames = map[uint32]string{
	bigPictureConfigsAppID:       "Steam Controller Configs - Big Picture Mode",
	legacyBigPictureConfigsAppID: "Steam Controller Configs - Big Picture (legacy)",
}

func NewSteamClient() client.Client {
	sc := client.New()
	scDetails := client.LoginDetails{Anonymous: true, Language: "english"}
	if err := sc.Connect(context.Background()); err != nil {
		slog.Error("steam client connect failed", "error", err)
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), steamClientTimeout)
		defer cancel()
		if err := sc.Login(ctx, scDetails); err != nil {
			slog.Error("steam client login failed", "error", err)
		}
	}
	sc.EnableAutoReconnect(scDetails, reconnectTimeout)
	return sc
}

func DeleteCachedAppInfo(cache *memcache.Cache, appID uint32) {
	cacheKey := fmt.Sprint(appID)
	cache.DeleteFunc(func(key string) bool {
		return key == cacheKey
	})
}

func RegisterRoute(a huma.API, dal db.DAL, sc client.Client, cache *memcache.Cache, opts ...bool) {
	var useMemCache bool
	if len(opts) > 0 {
		useMemCache = opts[0]
	} else {
		useMemCache = true
	}

	registerGetAppInfo(a, dal, sc, useMemCache, cache)
	registerListGames(a, dal)
	registerPatchSteamInputDBInfos(a, dal, sc, useMemCache, cache)

}
