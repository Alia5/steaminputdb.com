package userreport

import (
	"context"
	"net/http"

	"github.com/Alia5/steaminputdb.com/api/steam/auth"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/dal/userreport"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/danielgtaylor/huma/v2"
)

type ListPendingUserReportsRequest struct {
	Limit uint32               `query:"limit" default:"20" maximum:"50" min:"1"`
	Page  uint32               `query:"page" default:"1"`
	State ListUserReportsState `query:"state" default:"pending" enum:"all,unrejected,pending,approved,denied"`
}

func ListPendingUserReports(a huma.API, dal db.DAL) {
	huma.Register(a, huma.Operation{
		Method:  http.MethodGet,
		Path:    "/v1/userreport/pending",
		Tags:    []string{"userreport", "controller support"},
		Summary: "List pending user reports",
		Description: `List pending user reports of all games and users

This endpoint requires admin/moderator privileges`,
		Errors: []int{
			http.StatusUnauthorized,
			http.StatusForbidden,
		},
		Middlewares: huma.Middlewares{
			auth.ForceAuthMiddleware(a),
		},
	}, func(ctx context.Context, req *ListPendingUserReportsRequest) (*UserReportListResponse, error) {
		steamID, err := auth.SteamIdFromContext(ctx)
		if err != nil {
			return nil, err
		}
		steamUser, err := dal.SteamUser().Get(ctx, steamID)
		if steamUser == nil || err != nil {
			return nil, huma.Error401Unauthorized("authentication error")
		}
		if !steamUser.IsAdmin && !steamUser.TrustedMod {
			return nil, huma.Error403Forbidden("moderator privileges required")
		}

		offset := int(req.Limit * (req.Page - 1))

		searchParams := userreport.UserReportSearch{
			Limit:  int(req.Limit),
			Offset: &offset,
		}
		switch req.State {
		case ListUserReportsStateAll:
			searchParams.States = nil
		case ListUserReportsStateUnrejected:
			searchParams.States = []models.UserReportState{models.UserReportStatePending, models.UserReportStateApproved}
		case ListUserReportsStatePending:
			searchParams.States = []models.UserReportState{models.UserReportStatePending}
		case ListUserReportsStateApproved:
			searchParams.States = []models.UserReportState{models.UserReportStateApproved}
		case ListUserReportsStateDenied:
			searchParams.States = []models.UserReportState{models.UserReportStateDenied}
		}

		result, err := dal.UserReport().Search(ctx, searchParams)
		if err != nil {
			return nil, err
		}

		items := make([]UserReport, 0, len(result.Items))
		for _, report := range result.Items {
			items = append(items, *dbToResponse(report))
		}

		return &UserReportListResponse{
			Body: UserReportList{
				Total: result.Total,
				Items: items,
			},
		}, nil
	})
}
