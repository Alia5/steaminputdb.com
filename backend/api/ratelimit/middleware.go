package ratelimit

import (
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/Alia5/steaminputdb.com/api/ctx"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
)

const (
	limitWindow       = 30 * time.Second
	requestsPerWindow = 10
)

var ErrExceeded = errors.New("rate limit exceeded")

func Middleware(a huma.API, dal db.DAL) func(c huma.Context, next func(huma.Context)) {
	var mtx sync.Mutex
	requests := map[string][]time.Time{}

	go func() {
		for now := range time.Tick(limitWindow) {
			mtx.Lock()
			maps.DeleteFunc(requests, func(_ string, times []time.Time) bool {
				return now.Sub(times[len(times)-1]) >= limitWindow
			})
			mtx.Unlock()
		}
	}()

	return func(c huma.Context, next func(huma.Context)) {

		remote, err := netip.ParseAddrPort(c.RemoteAddr())
		proxied := c.Header("X-Forwarded-For") != "" || c.Header("X-Real-IP") != ""
		if err == nil && remote.Addr().Unmap().IsLoopback() && !proxied {
			next(c)
			return
		}

		steamID, ok := c.Context().Value(ctx.KeySteamID).(string)
		if !ok {
			next(c)
			return
		}

		now := time.Now()
		mtx.Lock()
		times := append(slices.DeleteFunc(requests[steamID], func(t time.Time) bool {
			return now.Sub(t) >= limitWindow
		}), now)
		requests[steamID] = times
		mtx.Unlock()

		if len(times) > requestsPerWindow {
			err := huma.WriteErr(a, c, http.StatusTooManyRequests, ErrExceeded.Error())
			if err != nil {
				slog.Error("failed to write error response", "error", err)
			}
			return
		}

		next(c)
	}
}
