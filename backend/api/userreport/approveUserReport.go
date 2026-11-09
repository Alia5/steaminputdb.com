package userreport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/api/steam/appinfo"
	"github.com/Alia5/steaminputdb.com/api/steam/auth"
	"github.com/Alia5/steaminputdb.com/api/steam/user"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ApproveUserReportRequest struct {
	ID uuid.UUID `path:"id" required:"true" format:"uuid"`
}

type ApproveUserReportResponse struct {
	Body *UserReport
}

func ApproveUserReport(a huma.API, dal db.DAL, userInfoCache *memcache.Cache, appInfoCache *memcache.Cache) {
	huma.Register(a, huma.Operation{
		Method:  http.MethodPatch,
		Path:    "/v1/userreport/{id}/approve",
		Tags:    []string{"userreport", "games", "controller support"},
		Summary: "Approve a user report",
		Description: `Approve a user report by its ID

This endpoint requires admin/moderator privileges`,
		Errors: []int{
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusUnprocessableEntity,
		},
		Middlewares: huma.Middlewares{
			auth.ForceAuthMiddleware(a),
		},
	}, func(ctx context.Context, req *ApproveUserReportRequest) (*ApproveUserReportResponse, error) {
		steamID, err := auth.SteamIdFromContext(ctx)
		if err != nil {
			return nil, err
		}
		steamUser, err := dal.SteamUser().Get(ctx, steamID)
		if steamUser == nil || err != nil {
			return nil, huma.Error403Forbidden("authentication error")
		}
		if !steamUser.IsAdmin && !steamUser.TrustedMod {
			return nil, huma.Error403Forbidden("moderator privileges required")
		}

		eventData, _ := json.Marshal(req)
		modEvent := &models.ModEvent{
			Event:       models.ModEventTypeUserReportApproved,
			UserSteamID: &steamID,
			Info:        eventData,
		}

		report, err := dal.UserReport().SetState(ctx, req.ID, models.UserReportStateApproved, modEvent)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, huma.Error404NotFound("report not found")
			}
			return nil, err
		}
		user.DeleteCachedInfo(userInfoCache, report.UserSteamID)
		appinfo.DeleteCachedAppInfo(appInfoCache, report.AppID)

		return &ApproveUserReportResponse{
			Body: dbToResponse(report),
		}, nil
	})
}
