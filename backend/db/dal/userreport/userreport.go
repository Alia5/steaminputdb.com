package userreport

import (
	"cmp"
	"context"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserReportSearch struct {
	SteamID  *uint64
	AppID    *uint32
	AppName  string
	UserName string
	States   []models.UserReportState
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
	OrderByDate                    OrderBy = "date"
	OrderByAppName                 OrderBy = "app_name"
	OrderByUserName                OrderBy = "user_name"
	OrderByRating                  OrderBy = "rating"
	OrderByControllerSupportRating OrderBy = "controller_support_rating"
	OrderByMixedInputRating        OrderBy = "mixed_input_rating"
	OrderBySIAPIRating             OrderBy = "siapi_rating"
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

type RatingMedians struct {
	TotalMedian             *models.ControllerSupportRating
	ControllerSupportMedian *models.ControllerSupportRating
	MixedInputMedian        *models.ControllerSupportRating
	SIAPIMedian             *models.ControllerSupportRating
}

const (
	newestReportWeight   = 2.0
	recentReportHalfLife = 30 * 24 * time.Hour
)

type DAL interface {
	Insert(ctx context.Context, report *models.UserReport) (*models.UserReport, error)
	Get(ctx context.Context, id uuid.UUID) (*models.UserReport, error)
	Search(ctx context.Context, search UserReportSearch) (*UserReportSearchResult, error)
	CountApprovedByUser(ctx context.Context, steamID uint64) (int64, error)
	RatingMedians(ctx context.Context, appID uint32, state models.UserReportState) (*RatingMedians, error)
	SetState(ctx context.Context, id uuid.UUID, state models.UserReportState, modEvent *models.ModEvent) (*models.UserReport, error)
	Delete(ctx context.Context, id uuid.UUID, modEvent *models.ModEvent) (*models.UserReport, error)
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
	if len(search.States) > 0 {
		q = q.Where("user_reports.state IN ?", search.States)
	}

	appName := strings.TrimSpace(search.AppName)
	orderByAppName := search.Order != nil && search.Order.By == OrderByAppName
	if appName != "" || orderByAppName {
		q = q.Joins("LEFT JOIN app_infos ON app_infos.app_id = user_reports.app_id")
	}
	if appName != "" {
		like := "%" + strings.ToLower(appName) + "%"
		nameCond := d.db.Where("LOWER(app_infos.name) LIKE ?", like)
		if d.db.Name() == "postgres" {
			nameCond = nameCond.Or("app_infos.name % ?", appName)
		}
		appID, err := strconv.ParseUint(appName, 10, 32)
		if err == nil {
			nameCond = nameCond.Or("user_reports.app_id = ?", uint32(appID))
		}
		q = q.Where(nameCond)
	}

	userName := strings.TrimSpace(search.UserName)
	orderByUserName := search.Order != nil && search.Order.By == OrderByUserName
	if userName != "" || orderByUserName {
		q = q.Joins("LEFT JOIN steam_users ON steam_users.steam_id = user_reports.steam_id")
	}
	if userName != "" {
		like := "%" + strings.ToLower(userName) + "%"
		nameCond := d.db.Where("LOWER(steam_users.persona_name) LIKE ?", like)
		if d.db.Name() == "postgres" {
			nameCond = nameCond.Or("steam_users.persona_name % ?", userName)
		}
		steamID, err := strconv.ParseUint(userName, 10, 64)
		if err == nil {
			nameCond = nameCond.Or("user_reports.steam_id = ?", steamID)
		}
		q = q.Where(nameCond)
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
	case orderByAppName:
		q = q.Order("app_infos.name " + direction)
	case orderByUserName:
		q = q.Order("steam_users.persona_name " + direction)
	case search.Order != nil && search.Order.By == OrderByRating:
		q = q.Order("user_reports.steam_input_db_rating_total " + direction).Order("user_reports.created_at DESC")
	case search.Order != nil && search.Order.By == OrderByControllerSupportRating:
		q = q.Order("user_reports.controller_support_rating " + direction).Order("user_reports.created_at DESC")
	case search.Order != nil && search.Order.By == OrderByMixedInputRating:
		q = q.Order("user_reports.mixed_input_rating " + direction).Order("user_reports.created_at DESC")
	case search.Order != nil && search.Order.By == OrderBySIAPIRating:
		q = q.Order("user_reports.si_api_rating " + direction).Order("user_reports.created_at DESC")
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

func (d *dal) CountApprovedByUser(ctx context.Context, steamID uint64) (int64, error) {
	var count int64
	err := d.db.WithContext(ctx).Model(&models.UserReport{}).
		Where("steam_id = ? AND state = ?", steamID, models.UserReportStateApproved).
		Count(&count).Error
	return count, err
}

func (d *dal) RatingMedians(ctx context.Context, appID uint32, state models.UserReportState) (*RatingMedians, error) {
	reports := []models.UserReport{}
	err := d.db.WithContext(ctx).
		Select("created_at, steam_input_db_rating_total, controller_support_rating, mixed_input_rating, si_api_rating").
		Where("app_id = ? AND state = ?", appID, state).
		Find(&reports).Error
	if err != nil {
		return nil, err
	}
	now := time.Now()
	return &RatingMedians{
		TotalMedian: recencyWeightedMedian(reports, now, func(report models.UserReport) models.ControllerSupportRating {
			return report.SteamInputDBRatingTotal
		}),
		ControllerSupportMedian: recencyWeightedMedian(reports, now, func(report models.UserReport) models.ControllerSupportRating {
			return report.ControllerSupportRating
		}),
		MixedInputMedian: recencyWeightedMedian(reports, now, func(report models.UserReport) models.ControllerSupportRating {
			return report.MixedInput.MixedInputRating
		}),
		SIAPIMedian: recencyWeightedMedian(reports, now, func(report models.UserReport) models.ControllerSupportRating {
			return report.SIAPI.SIAPIRating
		}),
	}, nil
}

func recencyWeightedMedian(
	reports []models.UserReport,
	now time.Time,
	ratingOf func(report models.UserReport) models.ControllerSupportRating,
) *models.ControllerSupportRating {
	type weightedRating struct {
		rating models.ControllerSupportRating
		weight float64
	}
	rated := []weightedRating{}
	totalWeight := 0.0
	for _, report := range reports {
		rating := ratingOf(report)
		if rating <= 0 {
			continue
		}
		halfLives := now.Sub(report.CreatedAt).Hours() / recentReportHalfLife.Hours()
		weight := 1 + (newestReportWeight-1)*math.Pow(0.5, halfLives)
		rated = append(rated, weightedRating{
			rating: rating,
			weight: weight,
		})
		totalWeight += weight
	}
	slices.SortFunc(rated, func(a, b weightedRating) int {
		return cmp.Compare(a.rating, b.rating)
	})
	cumulativeWeight := 0.0
	for _, entry := range rated {
		cumulativeWeight += entry.weight
		if cumulativeWeight >= totalWeight/2 {
			return &entry.rating
		}
	}
	return nil
}

func (d *dal) SetState(ctx context.Context, id uuid.UUID, state models.UserReportState, modEvent *models.ModEvent) (*models.UserReport, error) {
	if modEvent.UserSteamID == nil {
		return nil, gorm.ErrInvalidData
	}
	report := &models.UserReport{}
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(report).Clauses(clause.Returning{}).Where("id = ?", id).Update("state", state)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return tx.Create(modEvent).Error
	})
	if err != nil {
		return nil, err
	}
	return report, nil
}

func (d *dal) Delete(ctx context.Context, id uuid.UUID, modEvent *models.ModEvent) (*models.UserReport, error) {
	if modEvent.UserSteamID == nil {
		return nil, gorm.ErrInvalidData
	}
	report := &models.UserReport{}
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Clauses(clause.Returning{}).Where("id = ?", id).Delete(report)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		deleted, err := json.Marshal(report)
		if err != nil {
			return err
		}
		modEvent.Info = deleted
		return tx.Create(modEvent).Error
	})
	if err != nil {
		return nil, err
	}
	return report, nil
}
