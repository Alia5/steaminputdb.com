package apikey

import (
	"log/slog"
	"net/http"
	"net/netip"
	"strings"

	"github.com/Alia5/steaminputdb.com/api/ctx"
	"github.com/Alia5/steaminputdb.com/config"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/danielgtaylor/huma/v2"
	"github.com/golang-jwt/jwt/v5"
)

const bearerPrefix = "Bearer "

func Middleware(a huma.API, dal db.DAL) func(c huma.Context, next func(huma.Context)) {
	return func(c huma.Context, next func(huma.Context)) {

		if c.URL().Path == "/v1/steam/login" {
			next(c)
			return
		}

		remote, err := netip.ParseAddrPort(c.RemoteAddr())
		proxied := c.Header("X-Forwarded-For") != "" || c.Header("X-Real-IP") != ""
		if err == nil && remote.Addr().Unmap().IsLoopback() && !proxied {
			next(c)
			return
		}

		authHeader, _ := strings.CutPrefix(c.Header("Authorization"), bearerPrefix)
		if authHeader == "" {
			cookie, err := huma.ReadCookie(c, "token")
			if err == nil {
				authHeader = cookie.Value
			}
		}
		token, err := jwt.Parse(authHeader, func(t *jwt.Token) (any, error) {
			return []byte(config.Parsed.JWTSecret), nil
		}, jwt.WithValidMethods([]string{
			jwt.SigningMethodHS256.Name,
		}))
		if err == nil && token.Valid {
			claims, ok := token.Claims.(jwt.MapClaims)
			if ok {
				steamID, ok := claims["sub"].(string)
				if ok && steamID != "" {
					next(huma.WithValue(c, ctx.KeySteamID, steamID))
					return
				}
			}
		}

		if authHeader == "" {
			err := huma.WriteErr(a, c, http.StatusUnauthorized, "missing api key")
			if err != nil {
				slog.Error("failed to write error response", "error", err)
			}
			return
		}

		// TODO: apply "rate limits" (probabaly otehr middleware)

		res := dal.DB().WithContext(c.Context()).Where(&models.ApiKey{
			Key: authHeader,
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
