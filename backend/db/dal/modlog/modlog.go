package modlog

import (
	"context"
	"time"

	"github.com/Alia5/steaminputdb.com/db/models"
	"gorm.io/gorm"
)

type DAL interface {
	Insert(ctx context.Context, event *models.ModEvent) error
	Search(ctx context.Context, search *ModLogSearch) ([]*models.ModEvent, error)
}

type ModLogSearch struct {
	SteamID     *uint64
	Before      *time.Time
	After       *time.Time
	Event       *models.ModEventType
	IncludeUser bool
}

type dal struct {
	db *gorm.DB
}

func New(db *gorm.DB) DAL {
	return &dal{db: db}
}

func (d *dal) Get(ctx context.Context, steamID uint64) (*models.SteamUser, error) {
	user := &models.SteamUser{}
	res := d.db.WithContext(ctx).Limit(1).Find(user, "steam_id = ?", steamID)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return user, nil
}

func (d *dal) Insert(ctx context.Context, event *models.ModEvent) error {
	if event.UserSteamID == nil {
		return gorm.ErrInvalidData
	}
	return d.db.WithContext(ctx).Create(event).Error
}

func (d *dal) Search(ctx context.Context, search *ModLogSearch) ([]*models.ModEvent, error) {
	q := d.db.WithContext(ctx)
	if search.SteamID != nil {
		q = q.Where("steam_id = ?", *search.SteamID)
	}
	if search.Event != nil {
		q = q.Where("event = ?", *search.Event)
	}
	if search.Before != nil {
		q = q.Where("created_at < ?", *search.Before)
	}
	if search.After != nil {
		q = q.Where("created_at > ?", *search.After)
	}
	if search.IncludeUser {
		q = q.Preload("SteamUser")
	}
	var events []*models.ModEvent
	err := q.Find(&events).Error
	return events, err
}
