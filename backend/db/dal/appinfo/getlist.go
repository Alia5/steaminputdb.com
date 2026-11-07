package appinfo

import (
	"context"

	"gorm.io/gorm"
)

func (d *dal) GetList(ctx context.Context, appIDs []uint32, include AppInfoInclude) ([]AppInfoRecord, error) {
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
	records := []AppInfoRecord{}
	err := q.Table("app_infos").
		Select("app_infos.*, (SELECT COUNT(*) FROM user_reports WHERE user_reports.app_id = app_infos.app_id AND user_reports.state = 'approved') AS approved_user_report_count").
		Find(&records, "app_infos.app_id IN ?", appIDs).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}
