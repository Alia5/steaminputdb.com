package models

import (
	"time"

	"github.com/Alia5/steaminputdb.com/types"
	"github.com/danielgtaylor/huma/v2"
)

type MixedInputSupportType int

const (
	MixedInputSupportUnknown MixedInputSupportType = 0
	MixedInputUnsupported    MixedInputSupportType = 1
	MixedInputSupported      MixedInputSupportType = 2
	MixedInputWithMod        MixedInputSupportType = 3
	MixedInputOther          MixedInputSupportType = 4
)

func (MixedInputSupportType) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return types.EnumSchema(
		s, "Mixed input (controller + mouse/keyboard simultaneously) support",
		map[MixedInputSupportType]string{
			MixedInputSupportUnknown: "Unknown",
			MixedInputUnsupported:    "Unsupported",
			MixedInputSupported:      "Supported",
			MixedInputWithMod:        "Supported with mod",
			MixedInputOther:          "Other",
		},
	)
}

type AppMixedInputInfo struct {
	AppID                  uint32 `gorm:"primaryKey;autoIncrement:false"`
	CreatedAt              time.Time
	UpdatedAt              time.Time
	MixedInputSupport      *MixedInputSupportType `gorm:"index"`
	MixedInputGlyphFlicker *bool
	MixedInputNotes        string
	MixedInputModLinks     []*MixedInputModLinks `gorm:"foreignKey:AppID"`
	MixedInputRating       ControllerSupportRating
}

type MixedInputModLinks struct {
	AppID     uint32 `gorm:"primaryKey;autoIncrement:false"`
	URI       string `gorm:"primaryKey;autoIncrement:false;index"`
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
