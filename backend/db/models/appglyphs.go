package models

import (
	"github.com/Alia5/steaminputdb.com/steam/steamtypes"
	"github.com/Alia5/steaminputdb.com/types"
	"github.com/danielgtaylor/huma/v2"
)

type AppGlyphTagType int

const (
	AppGlyphTagUnknown              AppGlyphTagType = 0
	AppGlyphTagSteamInputAPIButtons AppGlyphTagType = 1
	AppGlyphTagInGameButtons        AppGlyphTagType = 2
	AppGlyphTagSteamInputAPITexts   AppGlyphTagType = 3
)

type AppGlyphTagTypes []AppGlyphTagType

func (AppGlyphTagTypes) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.Description = s.Items.Description
	return s
}

func (AppGlyphTagType) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return types.EnumSchema(
		s, "Where controller glyphs are shown",
		map[AppGlyphTagType]string{
			AppGlyphTagUnknown:              "Unknown",
			AppGlyphTagSteamInputAPIButtons: "Steam Input API buttons",
			AppGlyphTagInGameButtons:        "In-game buttons",
			AppGlyphTagSteamInputAPITexts:   "Steam Input API texts",
		},
	)
}

type AppGlyphs struct {
	AppID uint32 `gorm:"primaryKey;autoIncrement:false"`

	AutoGlyphDetect   *bool
	ManualGlyphSelect *bool
	GlyphCtrlSupport  []*AppGlyphCtrlSupport `gorm:"foreignKey:AppID"`
	GlyphTags         []*AppGlyphTag         `gorm:"foreignKey:AppID"`
	GlyphNotes        string
}

type AppGlyphCtrlSupport struct {
	AppID          uint32                    `gorm:"primaryKey;autoIncrement:false"`
	ControllerType steamtypes.ControllerType `gorm:"primaryKey;index"`
	Notes          string
}

type AppGlyphTag struct {
	AppID uint32          `gorm:"primaryKey;autoIncrement:false"`
	Tag   AppGlyphTagType `gorm:"primaryKey;autoIncrement:false;index"`
}
