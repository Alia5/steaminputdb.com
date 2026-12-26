package appinfo

import (
	"context"
	"strconv"
	"strings"

	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/Alia5/steaminputdb.com/steam/steamtypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AppInfoSearch struct {
	SearchTerm string
	Limit      int
	Offset     *int
	Order      *AppOrder

	AppInfo              *AppInfoFilter
	MixedInputInfo       *AppMixedInputInfoFilter
	Glyphs               *AppGlyphsFilter
	SteamInputAPISupport *AppSteamInputAPISupportFilter
	HWFeatures           []AppHWFeaturesFilter

	Include AppInfoInclude
}

type AppOrder struct {
	By        AppOrderBy
	Direction OrderDirection
}

type AppOrderBy string

const (
	AppOrderByDefault                   AppOrderBy = ""
	AppOrderByName                      AppOrderBy = "name"
	AppOrderByControllerSupportRating   AppOrderBy = "controller_support_rating"
	AppOrderByUpdatedAt                 AppOrderBy = "updated_at"
	AppOrderBySteamInputDBInfoUpdatedAt AppOrderBy = "steaminputdb_info_updated_at"
	AppOrderBySteamReleaseDate          AppOrderBy = "release_steam_release_date"
)

type OrderDirection string

const (
	OrderAsc  OrderDirection = "asc"
	OrderDesc OrderDirection = "desc"
)

type AppInfoFilter struct {
	SteamAppTypes                   []string
	ControllerSupportRating         *models.ControllerSupportRating
	ControllerSupportRatingOrBetter bool
	SteamInputDbEnhanced            *bool // nolint
}

type AppMixedInputInfoFilter struct {
	MixedInputSupport         *models.MixedInputSupportType
	MixedInputSupportOrBetter bool
	MixedInputGlyphFlicker    *bool
	HasMixedInputModLinks     *bool
}

type AppGlyphsFilter struct {
	AutoGlyphDetect       *bool
	ManualGlyphSelect     *bool
	GlyphCtrlSupportTypes []steamtypes.ControllerType
	GlyphTags             []models.AppGlyphTagType
}

type AppSteamInputAPISupportFilter struct {
	SIAPIType              *models.SteamInputType
	SIAPICameraSupport     *models.SteamInputCameraSupport
	SIAPIPixelsPer360Known *bool
	SIAPISupportTypes      []models.SteamInputAPISupportType
}

type AppHWFeaturesFilter struct {
	HWFeature               models.HWFeature
	HWFeatureControllerType *models.HWFeatureControllerType
}

type AppInfoSearchResult struct {
	Items []AppInfoRecord
	Total int64
}

func (d *dal) Find(ctx context.Context, search AppInfoSearch) (*AppInfoSearchResult, error) {
	q := d.db.WithContext(ctx)

	if search.Include.ControllerSupport {
		q = q.Joins("ControllerSupport")
	}
	if search.Include.Assets {
		q = q.Joins("Assets")
	}
	if search.Include.Links {
		q = q.Preload("Links")
	}
	if search.Include.Creators {
		q = q.Preload("CreatorLinks", func(links *gorm.DB) *gorm.DB {
			return links.Joins("AppCreator")
		})
	}
	if search.Include.OfficialConfigs {
		q = q.Preload("OfficialConfigs")
	}
	if search.Include.SteamInputDBInfo {
		q = q.Joins("MixedInputInfo").
			Preload("MixedInputInfo.MixedInputModLinks").
			Joins("SteamInputAPISupport").
			Preload("SteamInputAPISupport.SIAPITypes").
			Preload("HWFeatures").
			Joins("Glyphs").
			Preload("Glyphs.GlyphCtrlSupport").
			Preload("Glyphs.GlyphTags")
	}

	searchTerm := strings.TrimSpace(search.SearchTerm)
	if searchTerm != "" {
		like := "%" + strings.ToLower(searchTerm) + "%"

		termCond := d.db.Where("LOWER(app_infos.name) LIKE ?", like)
		termCond = termCond.Or("LOWER(app_infos.short_description) LIKE ?", like)

		if d.db.Name() == "postgres" {
			termCond = termCond.Or("app_infos.name % ?", searchTerm)
		}

		appID, err := strconv.ParseUint(searchTerm, 10, 32)
		if err == nil {
			termCond = termCond.Or("app_infos.app_id = ?", uint32(appID))
		}

		q = q.Where(termCond)
	}

	if search.AppInfo != nil {
		if len(search.AppInfo.SteamAppTypes) > 0 {
			q = q.Where("app_infos.type IN ?", search.AppInfo.SteamAppTypes)
		}
		if search.AppInfo.ControllerSupportRating != nil {
			if search.AppInfo.ControllerSupportRatingOrBetter {
				q = q.Where("COALESCE(app_infos.steam_input_db_rating_total, 0) >= ?", *search.AppInfo.ControllerSupportRating)
			} else {
				q = q.Where("COALESCE(app_infos.steam_input_db_rating_total, 0) = ?", *search.AppInfo.ControllerSupportRating)
			}
		}
		if search.AppInfo.SteamInputDbEnhanced != nil {
			enhanced := d.db.Where("COALESCE(app_infos.steam_input_db_rating_total, 0) > 0")
			enhanced = enhanced.Or("COALESCE(app_infos.controller_support_notes, '') <> ''")
			enhanced = enhanced.Or("COALESCE(app_infos.hw_feature_notes, '') <> ''")
			enhanced = enhanced.Or("app_infos.app_id IN (?)", d.db.Model(&models.AppMixedInputInfo{}).Select("app_id"))
			enhanced = enhanced.Or("app_infos.app_id IN (?)", d.db.Model(&models.AppGlyphs{}).Select("app_id"))
			enhanced = enhanced.Or("app_infos.app_id IN (?)", d.db.Model(&models.AppSteamInputAPISupport{}).Select("app_id"))
			enhanced = enhanced.Or("app_infos.app_id IN (?)", d.db.Model(&models.AppHWFeatures{}).Select("app_id"))
			if *search.AppInfo.SteamInputDbEnhanced {
				q = q.Where(enhanced)
			} else {
				q = q.Not(enhanced)
			}
		}
	}

	if search.MixedInputInfo != nil {
		q = q.Joins("MixedInputInfo")
		if search.MixedInputInfo.MixedInputSupport != nil {
			if search.MixedInputInfo.MixedInputSupportOrBetter {
				q = q.Where(`"MixedInputInfo".mixed_input_support IN ?`, []models.MixedInputSupportType{
					*search.MixedInputInfo.MixedInputSupport,
					models.MixedInputSupported,
				})
			} else {
				q = q.Where(`"MixedInputInfo".mixed_input_support = ?`, *search.MixedInputInfo.MixedInputSupport)
			}
		}
		if search.MixedInputInfo.MixedInputGlyphFlicker != nil {
			q = q.Where(`"MixedInputInfo".mixed_input_glyph_flicker = ?`, *search.MixedInputInfo.MixedInputGlyphFlicker)
		}
		if search.MixedInputInfo.HasMixedInputModLinks != nil {
			modLinks := d.db.Model(&models.MixedInputModLinks{}).Select("app_id")
			if *search.MixedInputInfo.HasMixedInputModLinks {
				q = q.Where("app_infos.app_id IN (?)", modLinks)
			} else {
				q = q.Where("app_infos.app_id NOT IN (?)", modLinks)
			}
		}
	}

	if search.Glyphs != nil {
		q = q.Joins("Glyphs")
		if search.Glyphs.AutoGlyphDetect != nil {
			q = q.Where(`"Glyphs".auto_glyph_detect = ?`, *search.Glyphs.AutoGlyphDetect)
		}
		if search.Glyphs.ManualGlyphSelect != nil {
			q = q.Where(`"Glyphs".manual_glyph_select = ?`, *search.Glyphs.ManualGlyphSelect)
		}
		if len(search.Glyphs.GlyphCtrlSupportTypes) > 0 {
			ctrlSupport := d.db.Model(&models.AppGlyphCtrlSupport{}).Select("app_id")
			ctrlSupport = ctrlSupport.Where("controller_type IN ?", search.Glyphs.GlyphCtrlSupportTypes)
			q = q.Where("app_infos.app_id IN (?)", ctrlSupport)
		}
		if len(search.Glyphs.GlyphTags) > 0 {
			glyphTags := d.db.Model(&models.AppGlyphTag{}).Select("app_id")
			glyphTags = glyphTags.Where("tag IN ?", search.Glyphs.GlyphTags)
			q = q.Where("app_infos.app_id IN (?)", glyphTags)
		}
	}

	if search.SteamInputAPISupport != nil {
		q = q.Joins("SteamInputAPISupport")
		if search.SteamInputAPISupport.SIAPIType != nil {
			q = q.Where(`"SteamInputAPISupport".si_api_type = ?`, *search.SteamInputAPISupport.SIAPIType)
		}
		if search.SteamInputAPISupport.SIAPICameraSupport != nil {
			q = q.Where(`"SteamInputAPISupport".si_api_camera_support = ?`, *search.SteamInputAPISupport.SIAPICameraSupport)
		}
		if search.SteamInputAPISupport.SIAPIPixelsPer360Known != nil {
			if *search.SteamInputAPISupport.SIAPIPixelsPer360Known {
				q = q.Where(`COALESCE("SteamInputAPISupport".si_api_pixels_per360, '') <> ''`)
			} else {
				q = q.Where(`COALESCE("SteamInputAPISupport".si_api_pixels_per360, '') = ''`)
			}
		}
		if len(search.SteamInputAPISupport.SIAPISupportTypes) > 0 {
			siapiTypes := d.db.Model(&models.AppSIAPITypes{}).Select("app_id")
			siapiTypes = siapiTypes.Where("type IN ?", search.SteamInputAPISupport.SIAPISupportTypes)
			q = q.Where("app_infos.app_id IN (?)", siapiTypes)
		}
	}

	for _, hwFeature := range search.HWFeatures {
		hwFeatures := d.db.Model(&models.AppHWFeatures{}).Select("app_id")
		hwFeatures = hwFeatures.Where("hw_feature = ?", hwFeature.HWFeature)
		if hwFeature.HWFeatureControllerType != nil {
			hwFeatures = hwFeatures.Where("hw_feature_controller_type = ?", *hwFeature.HWFeatureControllerType)
		}
		q = q.Where("app_infos.app_id IN (?)", hwFeatures)
	}

	if search.Order != nil && search.Order.By != AppOrderByDefault {
		if search.Order.By == AppOrderByControllerSupportRating {
			direction := "ASC"
			if search.Order.Direction == OrderDesc {
				direction = "DESC"
			}
			q = q.Order("COALESCE(app_infos.steam_input_db_rating_total, 0) " + direction)
		} else {
			if search.Order.By == AppOrderBySteamInputDBInfoUpdatedAt {
				q = q.Order("app_infos.steaminputdb_info_updated_at IS NULL")
			}
			q = q.Order(
				clause.OrderByColumn{
					Column: clause.Column{
						Table: "app_infos",
						Name:  string(search.Order.By),
					},
					Desc: search.Order.Direction == OrderDesc,
				},
			)
		}
		q = q.Order("app_infos.name ASC")
	} else if searchTerm != "" && d.db.Name() == "postgres" {
		q = q.Clauses(
			clause.OrderBy{
				Expression: clause.Expr{
					SQL:  "similarity(app_infos.name, ?) DESC, app_infos.name ASC",
					Vars: []any{searchTerm},
				},
			},
		)
	} else {
		q = q.Order("app_infos.updated_at DESC, app_infos.name ASC")
	}

	result := &AppInfoSearchResult{}
	err := q.Session(&gorm.Session{}).Model(&models.AppInfo{}).Count(&result.Total).Error
	if err != nil {
		return nil, err
	}

	if search.Offset != nil {
		q = q.Offset(*search.Offset)
	}

	result.Items = []AppInfoRecord{}
	err = q.Table("app_infos").
		Select("app_infos.*, (SELECT COUNT(*) FROM user_reports WHERE user_reports.app_id = app_infos.app_id AND user_reports.state = 'approved') AS approved_user_report_count").
		Limit(search.Limit).
		Find(&result.Items).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}
