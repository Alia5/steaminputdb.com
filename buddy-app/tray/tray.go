package tray

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"fyne.io/systray"
	"github.com/Alia5/steaminputdb.com/buddy-app/config"
	"github.com/Alia5/steaminputdb.com/buddy-app/db"
	"github.com/Alia5/steaminputdb.com/buddy-app/install"
	"github.com/Alia5/steaminputdb.com/buddy-app/steam"
	"github.com/Alia5/steaminputdb.com/buddy-app/steam/steam_cef/steam_js"
	"github.com/Alia5/steaminputdb.com/buddy-app/version"
)

const defaultBuddyUIHost = "https://steaminputdb.com/"
const devBuddyUIHost = "http://localhost:5173/"

//go:embed icon.ico
var trayIconICO []byte

//go:embed icon.png
var trayIconPNG []byte

type menu struct {
	showUI    *systray.MenuItem
	autoStart *systray.MenuItem
	exit      *systray.MenuItem
}

var (
	mu    sync.Mutex
	run   func(hide <-chan struct{})
	hide  chan struct{}
	ended chan struct{}
	items *menu
)

func Run(ctx context.Context, dal *db.DAL, cfg *config.Steam, shutdown func()) {
	mu.Lock()
	run = func(hide <-chan struct{}) {
		runTray(ctx, hide, dal, cfg, shutdown)
	}
	mu.Unlock()

	settings, err := dal.Settings.Get(ctx)
	if err != nil {
		slog.Error("Failed to get settings", "error", err)
	}
	SetVisible(err != nil || *settings.ShowInTray)
}

func SetVisible(visible bool) {
	mu.Lock()
	defer mu.Unlock()
	if run == nil || visible == (hide != nil) {
		return
	}
	if !visible {
		close(hide)
		hide = nil
		return
	}
	previous := ended
	hide, ended = make(chan struct{}), make(chan struct{})
	go func(hide <-chan struct{}, ended chan<- struct{}) {
		defer close(ended)
		if previous != nil {
			<-previous
		}
		run(hide)
	}(hide, ended)
}

func runTray(ctx context.Context, hide <-chan struct{}, dal *db.DAL, cfg *config.Steam, shutdown func()) {
	runtime.LockOSThread()
	defer func() {
		if r := recover(); r != nil {
			slog.Error("Tray icon failed", "error", r)
		}
	}()

	uiURL := defaultBuddyUIHost
	if os.Getenv("DEV") != "" {
		uiURL = devBuddyUIHost
	}
	uiURL += "buddy-app/"

	resetQuit()
	systray.Run(func() {
		if items == nil || runtime.GOOS == "windows" {
			items = buildMenu()
		}
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case <-hide:
					if runtime.GOOS == "windows" {
						systray.ResetMenu()
					}
					systray.Quit()
					return
				case <-items.showUI.ClickedCh:
					openBrowser(dal, cfg, uiURL)
				case <-items.autoStart.ClickedCh:
					enabled := toggleAutoRun()
					if enabled {
						items.autoStart.Check()
					} else {
						items.autoStart.Uncheck()
					}
				case <-items.exit.ClickedCh:
					systray.Quit()
					shutdown()
					return
				}
			}
		}()
	}, func() {})
}

func buildMenu() *menu {
	if runtime.GOOS == "windows" {
		systray.SetIcon(trayIconICO)
	} else {
		systray.SetIcon(trayIconPNG)
	}
	systray.SetTooltip("SteamInputDB Buddy")

	isAutoRun, err := install.AutoStart()
	if err != nil {
		slog.Error("Failed to get auto-start status", "error", err)
	}

	infoStr := fmt.Sprintf("SteamInputDB Buddy - %s", version.Version)
	versionItem := systray.AddMenuItem(infoStr, infoStr)
	versionItem.Disable()

	m := &menu{}
	systray.AddSeparator()
	m.showUI = systray.AddMenuItem("Show UI", "Open SteamInputDB Buddy UI")
	systray.AddSeparator()
	m.autoStart = systray.AddMenuItemCheckbox("Run at startup", "", isAutoRun)
	systray.AddSeparator()
	m.exit = systray.AddMenuItem("Quit", "Exit SteamInputDB Buddy")
	return m
}

func openBrowser(dal *db.DAL, cfg *config.Steam, url string) {

	settings, err := dal.Settings.Get(context.Background())
	if err != nil {
		slog.Error("Failed to get settings", "error", err)
	}

	if settings.DesktopUseSteamBrowser != nil && *settings.DesktopUseSteamBrowser {
		cancelCtx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		if steam.CEFRemoteDebugReachable(cancelCtx, cfg) {
			cancel()
			cancelCtx, cancel = context.WithTimeout(context.Background(), 500*time.Millisecond)
			err := steam_js.OpenInSteamBrowser(cancelCtx, cfg, url)
			cancel()
			if err != nil {
				slog.Error("Failed to open in Steam browser", "error", err)
			} else {
				return
			}
		}
	}

	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}

	err = cmd.Start()
	if err != nil {
		slog.Error("failed to open browser", "url", url, "err", err)
	}
}

func toggleAutoRun() bool {
	enabled, err := install.AutoStart()
	if err != nil {
		slog.Error("Failed to get auto-start status", "error", err)
		return enabled
	}
	exe, err := os.Executable()
	if err != nil {
		slog.Error("Failed to get auto-start status", "error", err)
		return enabled
	}
	selfPath, err := filepath.EvalSymlinks(exe)
	if err != nil {
		slog.Error("Failed to evaluate symlinks", "error", err)
		return enabled
	}
	err = install.SetAutoStart(selfPath, !enabled)
	if err != nil {
		slog.Error("Failed to toggle auto-start", "error", err)
	} else {
		slog.Info("Auto-start toggled successfully", "enabled", !enabled)
	}
	return !enabled
}
