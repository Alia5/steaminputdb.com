package userreport

import (
	"context"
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

type DeleteUserReportRequest struct {
	ID uuid.UUID `path:"id" required:"true" format:"uuid"`
}

type DeleteUserReportResponse struct {
	Body *UserReport
}

func DeleteUserReport(a huma.API, dal db.DAL, userInfoCache *memcache.Cache, appInfoCache *memcache.Cache) {
	huma.Register(a, huma.Operation{
		Method:  http.MethodDelete,
		Path:    "/v1/userreport/{id}",
		Tags:    []string{"userreport", "games", "controller support"},
		Summary: "Delete a user report",
		Description: `Delete a user report by its ID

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
	}, func(ctx context.Context, req *DeleteUserReportRequest) (*DeleteUserReportResponse, error) {
		steamID, err := auth.SteamIdFromContext(ctx)
		if err != nil {
			return nil, err
		}
		steamUser, err := dal.SteamUser().Get(ctx, steamID)
		if steamUser == nil || err != nil {
			return nil, huma.Error403Forbidden("authentication error")
		}
		if !steamUser.IsAdmin && !steamUser.TrustedMod {
			existing, err := dal.UserReport().Get(ctx, req.ID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, huma.Error404NotFound("report not found")
				}
				return nil, err
			}
			if existing.UserSteamID == nil || *existing.UserSteamID != steamID {
				return nil, huma.Error403Forbidden("moderator privileges required")
			}
		}

		modEvent := &models.ModEvent{
			Event:       models.ModEventTypeUserReportDeleted,
			UserSteamID: &steamID,
		}

		report, err := dal.UserReport().Delete(ctx, req.ID, modEvent)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, huma.Error404NotFound("report not found")
			}
			return nil, err
		}
		user.DeleteCachedInfo(userInfoCache, report.UserSteamID)
		appinfo.DeleteCachedAppInfo(appInfoCache, report.AppID)

		return &DeleteUserReportResponse{
			Body: dbToResponse(report),
		}, nil
	})
}
