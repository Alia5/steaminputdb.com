package appinfo

import (
	"context"
	"time"

	"github.com/Alia5/steaminputdb.com/db/models"
)

const steamAppTypeGame = "game"

type Game struct {
	AppID                     uint32
	SteamInputDBInfoUpdatedAt *time.Time `gorm:"column:steaminputdb_info_updated_at"`
}

func (d *dal) ListGames(ctx context.Context) ([]Game, error) {
	games := []Game{}
	err := d.db.WithContext(ctx).
		Model(&models.AppInfo{}).
		Where("type = ?", steamAppTypeGame).
		Order("app_id").
		Find(&games).Error
	if err != nil {
		return nil, err
	}
	return games, nil
}
