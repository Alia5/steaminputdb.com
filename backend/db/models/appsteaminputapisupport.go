package models

import (
	"time"

	"github.com/Alia5/steaminputdb.com/types"
	"github.com/danielgtaylor/huma/v2"
)

type SteamInputAPISupportType int

const (
	SteamInputAPISupportUnknown SteamInputAPISupportType = 0
	SteamInputAPISupportNone    SteamInputAPISupportType = 1
	SteamInputAPIInGameActions  SteamInputAPISupportType = 2
	SteamInputAPIActionSets     SteamInputAPISupportType = 3
	SteamInputAPIXInputActions  SteamInputAPISupportType = 4
	SteamInputAPIDiscontinued   SteamInputAPISupportType = 5
)

type SteamInputAPISupportTypes []SteamInputAPISupportType

func (SteamInputAPISupportTypes) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.Description = s.Items.Description
	return s
}

func (SteamInputAPISupportType) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return types.EnumSchema(
		s, "Steam Input API support type",
		map[SteamInputAPISupportType]string{
			SteamInputAPISupportUnknown: "Unknown",
			SteamInputAPISupportNone:    "None",
			SteamInputAPIInGameActions:  "In-game actions",
			SteamInputAPIActionSets:     "Action sets",
			SteamInputAPIXInputActions:  "XInput actions",
			SteamInputAPIDiscontinued:   "Discontinued",
		},
	)
}

type SteamInputCameraSupport int

const (
	SteamInputCameraSupportUnknown SteamInputCameraSupport = 0
	SteamInputCameraSupportNone    SteamInputCameraSupport = 1
	SteamInputCameraSupportPartial SteamInputCameraSupport = 2
	SteamInputCameraSupportFull    SteamInputCameraSupport = 3
)

func (SteamInputCameraSupport) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return types.EnumSchema(
		s, "Camera control via Steam Input API",
		map[SteamInputCameraSupport]string{
			SteamInputCameraSupportUnknown: "Unknown",
			SteamInputCameraSupportNone:    "None",
			SteamInputCameraSupportPartial: "Partial",
			SteamInputCameraSupportFull:    "Full",
		},
	)
}

type SteamInputType int

const (
	SteamInputTypeUnknown        SteamInputType = 0
	SteamInputTypeNone           SteamInputType = 1
	SteamInputTypeVirtualGamepad SteamInputType = 2
	SteamInputTypeNativeAPI      SteamInputType = 3
	SteamInputTypeRequired       SteamInputType = 4
)

func (SteamInputType) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return types.EnumSchema(
		s, "Steam Input integration type",
		map[SteamInputType]string{
			SteamInputTypeUnknown:        "Unknown",
			SteamInputTypeNone:           "None",
			SteamInputTypeVirtualGamepad: "Virtual gamepad",
			SteamInputTypeNativeAPI:      "Native API",
			SteamInputTypeRequired:       "Required",
		},
	)
}

type AppSteamInputAPISupport struct {
	AppID     uint32 `gorm:"primaryKey;autoIncrement:false"`
	CreatedAt time.Time
	UpdatedAt time.Time

	SIAPITypes         []*AppSIAPITypes `gorm:"foreignKey:AppID"`
	SIAPICameraSupport *SteamInputCameraSupport
	SIAPIPixelsPer360  *string
	SIAPICameraNotes   string
	SIAPIType          *SteamInputType

	SIAPIRating ControllerSupportRating

	Notes string
}

type AppSIAPITypes struct {
	AppID uint32                   `gorm:"primaryKey;autoIncrement:false"`
	Type  SteamInputAPISupportType `gorm:"primaryKey;autoIncrement:false;index"`
}
