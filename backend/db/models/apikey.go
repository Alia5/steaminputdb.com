package models

import "time"

type ApiKey struct {
	ID        uint      `gorm:"primaryKey"`
	Key       string    `gorm:"unique;not null"`
	Name      string    `gorm:"not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}
