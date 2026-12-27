package steam_js

import (
	"context"

	appconfig "github.com/Alia5/steaminputdb.com/buddy-app/config"
)

type OpenConfiguratorArgs struct {
	AppID uint32 `json:"appId" required:"true"`
}

var openConfigurator = mustParse("open_configurator")

func OpenConfigurator(ctx context.Context, cfg *appconfig.Steam, args OpenConfiguratorArgs) error {
	_, err := execute[*struct{}](ctx, cfg, openConfigurator, args)
	return err
}
