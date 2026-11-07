package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ModEventType string

const (
	ModEventTypeControllerInfoUpdated ModEventType = "controller_info_updated"
	ModEventTypeUserReportApproved    ModEventType = "user_report_approved"
	ModEventTypeUserReportDenied      ModEventType = "user_report_denied"
	ModEventTypeUserReportDeleted     ModEventType = "user_report_deleted"
)

type ModEvent struct {
	ID        uuid.UUID    `gorm:"primaryKey"`
	CreatedAt time.Time    `gorm:"not null"`
	Event     ModEventType `gorm:"not null"`
	Info      datatypes.JSON

	//
	UserSteamID *uint64    `gorm:"column:steam_id;index"`
	SteamUser   *SteamUser `gorm:"foreignKey:UserSteamID;references:SteamID;constraint:OnDelete:SET NULL"`
}

func (ModEvent) TableName() string {
	return "mod_log"
}

func (e *ModEvent) BeforeCreate(_ *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}
