package sixdownloadstats

import (
	"context"
	"time"

	"github.com/Alia5/steaminputdb.com/db/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DAL interface {
	Get(ctx context.Context, assetName string) (*models.SixDownloadStats, error)
	All(ctx context.Context) ([]*models.SixDownloadStats, error)
	Increment(ctx context.Context, assetName string) error
}

type dal struct {
	db *gorm.DB
}

func New(db *gorm.DB) DAL {
	return &dal{
		db: db,
	}
}

func (d *dal) Get(ctx context.Context, assetName string) (*models.SixDownloadStats, error) {
	var stats models.SixDownloadStats
	tx := d.db.WithContext(ctx).First(&stats, "asset_name = ?", assetName)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &stats, nil
}

func (d *dal) All(ctx context.Context) ([]*models.SixDownloadStats, error) {
	var stats []*models.SixDownloadStats
	tx := d.db.WithContext(ctx).Find(&stats)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return stats, nil
}

func (d *dal) Increment(ctx context.Context, assetName string) error {
	tx := d.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{
				Name: "asset_name",
			},
		},
		DoUpdates: clause.Assignments(map[string]any{
			"downloads": gorm.Expr("? + 1", clause.Column{
				Table: clause.CurrentTable,
				Name:  "downloads",
			}),
			"updated_at": time.Now(),
		}),
	}).Create(&models.SixDownloadStats{
		AssetName: assetName,
		Downloads: 1,
	})
	return tx.Error
}
