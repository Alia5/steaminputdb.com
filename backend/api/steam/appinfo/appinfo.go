package appinfo

import (
	"context"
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
)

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

func RegisterRoute(a huma.API, dal db.DAL, sc client.Client, opts ...bool) {
	var useMemCache bool
	if len(opts) > 0 {
		useMemCache = opts[0]
	} else {
		useMemCache = true
	}
	cache := memcache.New(30*time.Minute, 1000)

	registerGetAppInfo(a, dal, sc, useMemCache, cache)
	registerPatchSteamInputDBInfos(a, dal, sc, useMemCache, cache)

}
