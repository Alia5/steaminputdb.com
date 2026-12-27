package steam_js

import (
	"context"

	appconfig "github.com/Alia5/steaminputdb.com/buddy-app/config"
)

type ApplyConfigArgs struct {
	AppID           uint32 `json:"appId" required:"true"`
	ControllerIndex int    `json:"controllerIndex" required:"true"`
	WorkshopItemID  string `json:"workshopItemId" required:"true"`
}

var applyConfig = mustParse("apply_config")

func ApplyConfig(ctx context.Context, cfg *appconfig.Steam, args ApplyConfigArgs) error {
	_, err := execute[*struct{}](ctx, cfg, applyConfig, args)
	return err
}
