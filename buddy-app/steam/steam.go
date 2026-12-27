package steam

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"

	sixconfig "github.com/Alia5/SteamInputExtended/config"
	"github.com/Alia5/SteamInputExtended/steamcef"

	appconfig "github.com/Alia5/steaminputdb.com/buddy-app/config"
)

// CEFConfig maps the buddy Steam config to the one SteamInputExtended's CEF packages expect.
func CEFConfig(cfg *appconfig.Steam) *sixconfig.Steam {
	return &sixconfig.Steam{
		CEFRemoteDebugPort: cfg.CEFRemoteDebugPort,
	}
}

func CEFRemoteDebugReachable(ctx context.Context, cfg *appconfig.Steam) bool {
	return steamcef.CEFRemoteDebugReachable(ctx, CEFConfig(cfg))
}

func CEFRemoteDebugEnableFilePresent(cfg *appconfig.Steam) (bool, error) {
	steamDir := cfg.InstallDir
	var err error
	if steamDir == "" {
		steamDir, err = ExecuteableDir()
		if err != nil {
			slog.Error("Could not determine Steam Path", "error", err)
			return false, err
		}
	}

	_, err = os.Stat(filepath.Join(steamDir, ".cef-enable-remote-debugging"))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	slog.Error("Error checking for .cef-enable-remote-debugging file", "error", err)
	return false, err
}

func ExecuteableDir() (string, error) {
	return steamPath()
}

func ClientRunning() bool {
	return steamRunning()
}
