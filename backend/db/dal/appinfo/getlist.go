package appinfo

import (
	"context"

	"github.com/Alia5/steaminputdb.com/db/models"
	"gorm.io/gorm"
)

func (d *dal) GetList(ctx context.Context, appIDs []uint32, include AppInfoInclude) ([]models.AppInfo, error) {
	q := d.db.WithContext(ctx)
	if include.ControllerSupport {
		q = q.Joins("ControllerSupport")
	}
	if include.Assets {
		q = q.Joins("Assets")
	}
	if include.Links {
		q = q.Preload("Links")
	}
	if include.Creators {
		q = q.Preload("CreatorLinks", func(links *gorm.DB) *gorm.DB {
			return links.Joins("AppCreator")
		})
	}
	if include.OfficialConfigs {
		q = q.Preload("OfficialConfigs")
	}
	if include.SteamInputDBInfo {
		q = q.Joins("MixedInputInfo").
			Preload("MixedInputInfo.MixedInputModLinks").
			Joins("SteamInputAPISupport").
			Preload("SteamInputAPISupport.SIAPITypes").
			Preload("HWFeatures").
			Joins("Glyphs").
			Preload("Glyphs.GlyphCtrlSupport").
			Preload("Glyphs.GlyphTags")
	}
	appInfos := []models.AppInfo{}
	err := q.Find(&appInfos, "app_infos.app_id IN ?", appIDs).Error
	if err != nil {
		return nil, err
	}
	return appInfos, nil
}
