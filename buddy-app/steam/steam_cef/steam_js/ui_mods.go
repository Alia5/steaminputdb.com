package steam_js

import (
	"context"

	appconfig "github.com/Alia5/steaminputdb.com/buddy-app/config"
)

type sidbButtonDesktopArgs struct {
	UseSteamBrowser bool
}

var (
	sidbButtonBPM     = mustParse("sidb_button_BPM")
	sidbButtonDesktop = mustParse("sidb_button_desktop")
	uiModCleanup      = mustParse("cleanup")
)

func AddSteamInputDBButtonBPM(ctx context.Context, cfg *appconfig.Steam, tab string) error {
	_, err := executeInTab[*struct{}](ctx, cfg, sidbButtonBPM, tab, struct{}{})
	return err
}

func AddSteamInputDBButtonDesktop(ctx context.Context, cfg *appconfig.Steam, tab string, useSteamBrowser bool) error {
	_, err := executeInTab[*struct{}](ctx, cfg, sidbButtonDesktop, tab, sidbButtonDesktopArgs{
		UseSteamBrowser: useSteamBrowser,
	})
	return err
}

func UIModCleanup(ctx context.Context, cfg *appconfig.Steam, tab string) error {
	_, err := executeInTab[*struct{}](ctx, cfg, uiModCleanup, tab, struct{}{})
	return err
}
