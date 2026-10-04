package apikey

import (
	"log/slog"
	"net/http"
	"net/netip"
	"strings"

	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/danielgtaylor/huma/v2"
)

const bearerPrefix = "Bearer "

func Middleware(a huma.API, dal db.DAL) func(c huma.Context, next func(huma.Context)) {
	return func(c huma.Context, next func(huma.Context)) {
		remote, err := netip.ParseAddrPort(c.RemoteAddr())
		proxied := c.Header("X-Forwarded-For") != "" || c.Header("X-Real-IP") != ""
		if err == nil && remote.Addr().Unmap().IsLoopback() && !proxied {
			next(c)
			return
		}

		key, ok := strings.CutPrefix(c.Header("Authorization"), bearerPrefix)
		if !ok || key == "" {
			err := huma.WriteErr(a, c, http.StatusUnauthorized, "missing api key")
			if err != nil {
				slog.Error("failed to write error response", "error", err)
			}
			return
		}

		res := dal.DB().WithContext(c.Context()).Where(&models.ApiKey{
			Key: key,
		}).Limit(1).Find(&models.ApiKey{})
		if res.Error != nil {
			slog.Error("api key lookup failed", "error", res.Error)
		}
		if res.Error != nil || res.RowsAffected == 0 {
			err := huma.WriteErr(a, c, http.StatusUnauthorized, "invalid api key")
			if err != nil {
				slog.Error("failed to write error response", "error", err)
			}
			return
		}

		next(c)
	}
}
