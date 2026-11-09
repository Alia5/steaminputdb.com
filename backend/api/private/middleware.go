package private

import (
	"net/http"
	"net/netip"

	"github.com/danielgtaylor/huma/v2"
)

func Middleware(a huma.API) func(c huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		remote, err := netip.ParseAddrPort(ctx.RemoteAddr())
		proxied := ctx.Header("X-Forwarded-For") != "" || ctx.Header("X-Real-IP") != ""
		if err == nil && remote.Addr().Unmap().IsLoopback() && !proxied {
			next(ctx)
			return
		}
		huma.WriteErr(a, ctx, http.StatusUnauthorized, "nope.") // nolint
	}
}
