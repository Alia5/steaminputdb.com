package models

import (
	"time"

	"github.com/Alia5/steaminputdb.com/types"
	"github.com/danielgtaylor/huma/v2"
)

type HWFeatureControllerType int

const (
	HWFeatureControllerFamilyCommon      HWFeatureControllerType = 0
	HWFeatureControllerFamilySteam       HWFeatureControllerType = 1
	HWFeatureControllerFamilyPlayStation HWFeatureControllerType = 2
	HWFeatureControllerFamilyXbox        HWFeatureControllerType = 3
	HWFeatureControllerFamilyNintendo    HWFeatureControllerType = 4
)

func (HWFeatureControllerType) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return types.EnumSchema(
		s, "Controller family",
		map[HWFeatureControllerType]string{
			HWFeatureControllerFamilyCommon:      "Common",
			HWFeatureControllerFamilySteam:       "Steam",
			HWFeatureControllerFamilyPlayStation: "PlayStation",
			HWFeatureControllerFamilyXbox:        "Xbox",
			HWFeatureControllerFamilyNintendo:    "Nintendo",
		},
	)
}

type HWFeature int

const (
	HWFeatureMotionInputs             HWFeature = 0
	HWFeatureNativeGyroCamera         HWFeature = 1
	HWFeatureRumble                   HWFeature = 2
	HWFeatureHDHaptics                HWFeature = 3
	HWFeatureLightbar                 HWFeature = 4
	HWFeatureAdaptiveTriggersWired    HWFeature = 5
	HWFeatureImpulseTriggers          HWFeature = 6
	HWFeatureTouchpads                HWFeature = 7
	HWFeatureAudioHaptics             HWFeature = 8
	HWFeatureAdaptiveTriggersWireless HWFeature = 9
	HWFeatureSpeaker                  HWFeature = 10
)

func (HWFeature) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return types.EnumSchema(
		s, "Controller hardware feature",
		map[HWFeature]string{
			HWFeatureMotionInputs:             "Motion inputs",
			HWFeatureNativeGyroCamera:         "Native gyro camera",
			HWFeatureRumble:                   "Rumble",
			HWFeatureHDHaptics:                "HD haptics",
			HWFeatureLightbar:                 "Lightbar",
			HWFeatureAdaptiveTriggersWired:    "Adaptive triggers (wired)",
			HWFeatureImpulseTriggers:          "Impulse triggers",
			HWFeatureTouchpads:                "Touchpads",
			HWFeatureAudioHaptics:             "Audio haptics",
			HWFeatureAdaptiveTriggersWireless: "Adaptive triggers (wireless)",
			HWFeatureSpeaker:                  "Speaker",
		},
	)
}

type AppHWFeatures struct {
	AppID                   uint32 `gorm:"primaryKey;autoIncrement:false"`
	CreatedAt               time.Time
	UpdatedAt               time.Time
	HWFeature               HWFeature               `gorm:"primaryKey;autoIncrement:false"`
	HWFeatureControllerType HWFeatureControllerType `gorm:"primaryKey;autoIncrement:false"`
	Notes                   string
}
