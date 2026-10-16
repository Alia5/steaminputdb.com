package models

import (
	"time"
)

type SixDownloadStats struct {
	AssetName string `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Downloads int64
}
