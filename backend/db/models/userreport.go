package models

import (
	"time"

	"github.com/Alia5/steaminputdb.com/steam/steamtypes"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserReportState string

const (
	UserReportStatePending  UserReportState = "pending"
	UserReportStateApproved UserReportState = "approved"
	UserReportStateDenied   UserReportState = "denied"
)

type UserReport struct {
	ID          uuid.UUID       `gorm:"primaryKey"`
	UserSteamID *uint64         `gorm:"column:steam_id;index"`
	AppID       uint32          `gorm:"not null;index"`
	CreatedAt   time.Time       `gorm:"not null"`
	UpdatedAt   time.Time       `gorm:"not null"` // probably not used
	State       UserReportState `gorm:"not null;index;default:'pending'"`

	SteamInputDBRatingTotal ControllerSupportRating
	ControllerSupportRating ControllerSupportRating
	General                 UserReportGeneral                `gorm:"embedded"`
	Glyphs                  UserReportGlyphs                 `gorm:"embedded"`
	MixedInput              UserReportMixedInput             `gorm:"embedded"`
	HWFeatures              []UserReportHWFeature            `gorm:"serializer:json;type:jsonb"`
	SIAPI                   UserReportSIAPISupport           `gorm:"embedded"`
	ControllerSupportMods   []UserReportControllerSupportMod `gorm:"serializer:json;type:jsonb"`
	HWFeatureNotes          *string
	GeneralNotes            *string

	//

	SteamUser *SteamUser `gorm:"foreignKey:UserSteamID;references:SteamID;constraint:OnDelete:SET NULL"`
}

type UserReportGeneral struct {
	UsedControllers          []steamtypes.ControllerType `gorm:"serializer:json;type:jsonb"`
	UnlistedControllerName   *string
	OperatingSystem          *string
	RemapperUsed             *bool
	RemapperName             *string
	CustomFirmwareDongleUsed *bool
	CustomFirmwareDongleName *string
}

type UserReportGlyphs struct {
	AutoDetect   *bool
	ManualSelect *bool
	Notes        *string
	Controllers  []ReportGlyph `gorm:"serializer:json;type:jsonb"`
}

type ReportGlyph struct {
	ControllerType steamtypes.ControllerType
	Selected       bool
	Notes          *string `json:"notes,omitempty,omitzero"`
}

type UserReportMixedInput struct {
	MixedInputSupport      *MixedInputSupportType `gorm:"index"`
	MixedInputGlyphFlicker *bool
	MixedInputNotes        *string
	MixedInputRating       ControllerSupportRating
}

type UserReportHWFeature struct {
	HWFeature               HWFeature
	HWFeatureControllerType HWFeatureControllerType
	Selected                bool
	Notes                   *string
}

type UserReportSIAPISupport struct {
	SIAPIType              *SteamInputType
	SIAPICameraSupportType *SteamInputCameraSupport
	SIAPIPixelsPer360      *string
	SIAPICameraNotes       *string
	SIAPITags              []ReportSIAPITag   `gorm:"serializer:json;type:jsonb"`
	SIAPIGlyphs            []ReportSIAPIGlyph `gorm:"serializer:json;type:jsonb"`
	SIAPIRating            ControllerSupportRating

	SIAPINotes *string
}

type ReportSIAPITag struct {
	Tag      SteamInputAPISupportType
	Selected bool
}

type ReportSIAPIGlyph struct {
	Type     AppGlyphTagType
	Selected bool
}

type UserReportControllerSupportMod struct {
	URL  string `gorm:"not null"`
	Name *string
}

func (e *UserReport) BeforeCreate(_ *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}
