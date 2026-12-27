// Package uimods keeps buddy's UI mods injected into the Steam client's windows.
package uimods

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	steamtitles "github.com/Alia5/SteamInputExtended/cefpayloads/steam"
	"github.com/Alia5/SteamInputExtended/steamcef"
	"github.com/Alia5/SteamInputExtended/steamcef/cefinject"

	appconfig "github.com/Alia5/steaminputdb.com/buddy-app/config"
	"github.com/Alia5/steaminputdb.com/buddy-app/db"
	"github.com/Alia5/steaminputdb.com/buddy-app/db/models"
	"github.com/Alia5/steaminputdb.com/buddy-app/steam"
	"github.com/Alia5/steaminputdb.com/buddy-app/steam/steam_cef/steam_js"
)

const (
	desktopWindowTitle = "Steam"

	reconnectInterval  = 2 * time.Second
	defaultWaitTimeout = 60 * time.Second
	injectTimeout      = 10 * time.Second
)

type uiMod struct {
	name    string
	tabs    []string
	enabled func(s *models.Settings) bool
	apply   func(ctx context.Context, cfg *appconfig.Steam, s *models.Settings, tab string) error
}

var uiMods = []uiMod{
	{
		name: "sidb_button_desktop",
		tabs: []string{desktopWindowTitle},
		enabled: func(s *models.Settings) bool {
			return valueOr(s.AddDesktopUIEntries, true)
		},
		apply: func(ctx context.Context, cfg *appconfig.Steam, s *models.Settings, tab string) error {
			return steam_js.AddSteamInputDBButtonDesktop(ctx, cfg, tab, valueOr(s.DesktopUseSteamBrowser, false))
		},
	},
	{
		name: "sidb_button_bpm",
		tabs: steamtitles.BigPictureWindowTitles,
		enabled: func(s *models.Settings) bool {
			return valueOr(s.AddBigPictureUIEntries, true)
		},
		apply: func(ctx context.Context, cfg *appconfig.Steam, _ *models.Settings, tab string) error {
			return steam_js.AddSteamInputDBButtonBPM(ctx, cfg, tab)
		},
	},
}

// Run injects the UI mods into every matching Steam window as soon as it shows up.
// It blocks until ctx is done and survives Steam restarts.
func Run(ctx context.Context, cfg *appconfig.Steam, dal *db.DAL) {
	onReachable := func() {}
	waitTimeout := valueOr(loadSettings(ctx, dal).SteamWaitTimeout, defaultWaitTimeout)
	if waitTimeout > 0 {
		warn := time.AfterFunc(waitTimeout, func() {
			slog.Warn("Steam CEF remote debug not reachable after waiting", "waitTimeout", waitTimeout)
		})
		defer warn.Stop()
		onReachable = func() { warn.Stop() }
	}

	for ctx.Err() == nil {
		// Only touched by the WatchTabs callback, which is never called concurrently.
		// Starts out empty on every reconnect, as a restarted Steam has lost all mods.
		injectedTabs := map[string]bool{}

		err := steamcef.WatchTabs(ctx, steam.CEFConfig(cfg), func(tab steamcef.TabInfo) {
			onReachable()

			// Closed and reloading tabs have no (matching) title
			isModTab := isUIModTab(tab.Title)
			if injectedTabs[tab.ID] == isModTab {
				return
			}
			if !isModTab {
				delete(injectedTabs, tab.ID)
				return
			}
			injectedTabs[tab.ID] = true

			go func() {
				err := inject(ctx, cfg, loadSettings(ctx, dal), tab.Title)
				if err != nil && ctx.Err() == nil {
					slog.Error("Failed to inject UI mods", "tab", tab.Title, "error", err)
				}
			}()
		})
		if ctx.Err() != nil {
			return
		}
		slog.Debug("Steam CEF tabs unavailable, retrying", "error", err)

		select {
		case <-ctx.Done():
		case <-time.After(reconnectInterval):
		}
	}
}

// Reapply removes the UI mods from all open Steam windows and injects them again, according to s.
func Reapply(ctx context.Context, cfg *appconfig.Steam, s *models.Settings) error {
	return forEachModTab(ctx, cfg, func(tab string) error {
		return errors.Join(
			cleanup(ctx, cfg, tab),
			inject(ctx, cfg, s, tab),
		)
	})
}

// Cleanup removes the UI mods from all open Steam windows.
func Cleanup(ctx context.Context, cfg *appconfig.Steam) error {
	return forEachModTab(ctx, cfg, func(tab string) error {
		return cleanup(ctx, cfg, tab)
	})
}

func inject(ctx context.Context, cfg *appconfig.Steam, s *models.Settings, tab string) error {
	var errs []error
	for _, mod := range uiMods {
		if !mod.enabled(s) || !matchesTitle(mod.tabs, tab) {
			continue
		}

		modCtx, cancel := context.WithTimeout(ctx, injectTimeout)
		err := mod.apply(modCtx, cfg, s, tab)
		cancel()
		if errors.Is(err, cefinject.ErrCEFTabNotFound) {
			continue
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", mod.name, err))
			continue
		}
		slog.Info("Injected UI mod", "mod", mod.name, "tab", tab)
	}
	return errors.Join(errs...)
}

func cleanup(ctx context.Context, cfg *appconfig.Steam, tab string) error {
	cleanupCtx, cancel := context.WithTimeout(ctx, injectTimeout)
	defer cancel()
	err := steam_js.UIModCleanup(cleanupCtx, cfg, tab)
	if errors.Is(err, cefinject.ErrCEFTabNotFound) {
		return nil
	}
	return err
}

func forEachModTab(ctx context.Context, cfg *appconfig.Steam, do func(tab string) error) error {
	tabs, err := steamcef.GetCEFTabs(ctx, steam.CEFConfig(cfg))
	if err != nil {
		return err
	}

	var errs []error
	for _, tab := range tabs {
		if isUIModTab(tab.Title) {
			errs = append(errs, do(tab.Title))
		}
	}
	return errors.Join(errs...)
}

func loadSettings(ctx context.Context, dal *db.DAL) *models.Settings {
	s, err := dal.Settings.Get(ctx)
	if err != nil || s == nil {
		slog.Error("Failed to get settings, using defaults", "error", err)
		return &models.Settings{}
	}
	return s
}

func isUIModTab(title string) bool {
	return slices.ContainsFunc(uiMods, func(mod uiMod) bool {
		return matchesTitle(mod.tabs, title)
	})
}

func matchesTitle(titles []string, title string) bool {
	return slices.ContainsFunc(titles, func(t string) bool {
		return strings.EqualFold(t, title)
	})
}

func valueOr[T any](v *T, fallback T) T {
	if v == nil {
		return fallback
	}
	return *v
}
