package models

import (
	"time"

	"github.com/Alia5/steaminputdb.com/types"
	"github.com/danielgtaylor/huma/v2"
)

type ControllerSupportRating int

const (
	ControllerSupportRatingNone     ControllerSupportRating = 0
	ControllerSupportRatingWood     ControllerSupportRating = 1
	ControllerSupportRatingStone    ControllerSupportRating = 2
	ControllerSupportRatingBronze   ControllerSupportRating = 3
	ControllerSupportRatingSilver   ControllerSupportRating = 4
	ControllerSupportRatingGold     ControllerSupportRating = 5
	ControllerSupportRatingPlatinum ControllerSupportRating = 6
)

func (ControllerSupportRating) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return types.EnumSchema(
		s, "SteamInputDB controller support rating",
		map[ControllerSupportRating]string{
			ControllerSupportRatingNone:     "None",
			ControllerSupportRatingWood:     "Wood",
			ControllerSupportRatingStone:    "Stone",
			ControllerSupportRatingBronze:   "Bronze",
			ControllerSupportRatingSilver:   "Silver",
			ControllerSupportRatingGold:     "Gold",
			ControllerSupportRatingPlatinum: "Platinum",
		},
	)
}

type AppInfo struct {
	AppID            uint32 `gorm:"primaryKey;autoIncrement:false"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Name             string
	StoreURLPath     string `gorm:"column:store_url"`
	Type             string
	ShortDescription *string

	Platforms AppPlatforms `gorm:"embedded;embeddedPrefix:platform_"`
	Release   AppRelease   `gorm:"embedded;embeddedPrefix:release_"`

	ControllerSupport *AppControllerSupport       `gorm:"foreignKey:AppID"`
	Assets            *AppAsset                   `gorm:"foreignKey:AppID"`
	Links             []*AppLink                  `gorm:"foreignKey:AppID"`
	CreatorLinks      []*AppCreatorToApp          `gorm:"foreignKey:AppID"`
	OfficialConfigs   []*OfficialSteamInputConfig `gorm:"foreignKey:AppID"`

	MixedInputInfo       *AppMixedInputInfo       `gorm:"foreignKey:AppID"`
	SteamInputAPISupport *AppSteamInputAPISupport `gorm:"foreignKey:AppID"`
	HWFeatures           []*AppHWFeatures         `gorm:"foreignKey:AppID"`
	HWFeatureNotes       *string
	Glyphs               *AppGlyphs `gorm:"foreignKey:AppID"`

	SteamInputDBRatingTotal ControllerSupportRating
	ControllerSupportRating ControllerSupportRating

	ControllerSupportNotes *string

	SteamInputDBInfoUpdatedAt *time.Time `gorm:"column:steaminputdb_info_updated_at"`
}

type AppPlatforms struct {
	Windows      *bool
	Mac          *bool
	SteamOSLinux *bool `gorm:"column:steamos_linux"`
}

type AppRelease struct {
	SteamReleaseDate    *time.Time
	OriginalReleaseDate *time.Time
}
