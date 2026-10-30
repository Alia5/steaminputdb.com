package userreport

import (
	"context"

	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserReportSearch struct {
	SteamID  *uint64
	AppID    *uint32
	Approved *bool
	Limit    int
	Offset   *int
	Order    *Order
}

type UserReportSearchResult struct {
	Total int64
	Items []*models.UserReport
}

type OrderBy string

const (
	OrderByDate     OrderBy = "date"
	OrderByAppName  OrderBy = "app_name"
	OrderByUserName OrderBy = "user_name"
)

type OrderDirection string

const (
	OrderAsc  OrderDirection = "asc"
	OrderDesc OrderDirection = "desc"
)

type Order struct {
	By        OrderBy
	Direction OrderDirection
}

type DAL interface {
	Insert(ctx context.Context, report *models.UserReport) (*models.UserReport, error)
	Get(ctx context.Context, id uuid.UUID) (*models.UserReport, error)
	Search(ctx context.Context, search UserReportSearch) (*UserReportSearchResult, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type dal struct {
	db *gorm.DB
}

func New(db *gorm.DB) DAL {
	return &dal{db: db}
}

func (d *dal) Insert(ctx context.Context, report *models.UserReport) (*models.UserReport, error) {
	err := d.db.WithContext(ctx).Create(report).Error
	if err != nil {
		return nil, err
	}
	return report, nil
}

func (d *dal) Get(ctx context.Context, id uuid.UUID) (*models.UserReport, error) {
	report := &models.UserReport{}
	res := d.db.WithContext(ctx).Limit(1).Find(report, "id = ?", id)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return report, nil
}

func (d *dal) Search(ctx context.Context, search UserReportSearch) (*UserReportSearchResult, error) {
	q := d.db.WithContext(ctx).Model(&models.UserReport{})
	if search.SteamID != nil {
		q = q.Where("user_reports.steam_id = ?", *search.SteamID)
	}
	if search.AppID != nil {
		q = q.Where("user_reports.app_id = ?", *search.AppID)
	}
	if search.Approved != nil {
		q = q.Where("user_reports.approved = ?", *search.Approved)
	}

	result := &UserReportSearchResult{}
	err := q.Session(&gorm.Session{}).Count(&result.Total).Error
	if err != nil {
		return nil, err
	}

	direction := "DESC"
	if search.Order != nil && search.Order.Direction == OrderAsc {
		direction = "ASC"
	}
	switch {
	case search.Order != nil && search.Order.By == OrderByAppName:
		q = q.Joins("LEFT JOIN app_infos ON app_infos.app_id = user_reports.app_id").
			Order("app_infos.name " + direction)
	case search.Order != nil && search.Order.By == OrderByUserName:
		q = q.Joins("LEFT JOIN steam_users ON steam_users.steam_id = user_reports.steam_id").
			Order("steam_users.persona_name " + direction)
	default:
		q = q.Order("user_reports.created_at " + direction)
	}

	if search.Offset != nil {
		q = q.Offset(*search.Offset)
	}
	if search.Limit > 0 {
		q = q.Limit(search.Limit)
	}
	err = q.Find(&result.Items).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (d *dal) Delete(ctx context.Context, id uuid.UUID) error {
	return d.db.WithContext(ctx).Delete(&models.UserReport{}, "id = ?", id).Error
}
