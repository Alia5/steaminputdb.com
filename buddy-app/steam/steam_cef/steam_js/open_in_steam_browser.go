package steam_js

import (
	"context"

	appconfig "github.com/Alia5/steaminputdb.com/buddy-app/config"
)

type openInSteamBrowserArgs struct {
	URL string
}

var openInSteamBrowser = mustParse("open_in_steam_browser")

func OpenInSteamBrowser(ctx context.Context, cfg *appconfig.Steam, url string) error {
	_, err := execute[*struct{}](ctx, cfg, openInSteamBrowser, openInSteamBrowserArgs{
		URL: url,
	})
	return err
}
