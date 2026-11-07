package userreport

import (
	"context"
	"net/http"
	"strconv"

	"github.com/Alia5/steaminputdb.com/api/steam/auth"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/dal/userreport"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/danielgtaylor/huma/v2"
)

type ListUserReportsByUserRequest struct {
	SteamID  string                    `path:"steam_id" required:"true"`
	AppID    uint32                    `query:"app_id" default:"0"`
	AppName  string                    `query:"app_name"`
	Limit    uint32                    `query:"limit" default:"20" maximum:"50" min:"1"`
	Page     uint32                    `query:"page" default:"1"`
	State    ListUserReportsState      `query:"state" default:"approved" enum:"all,unrejected,pending,approved,denied"`
	OrderBy  string                    `query:"order_by" default:"date" enum:"date,app_name,rating,controller_support_rating,mixed_input_rating,siapi_rating"`
	OrderDir userreport.OrderDirection `query:"order_dir" default:"desc" enum:"asc,desc"`
}

func ListUserReportsByUser(a huma.API, dal db.DAL) {
	huma.Register(a, huma.Operation{
		Method:  http.MethodGet,
		Path:    "/v1/userreport/user/{steam_id}",
		Tags:    []string{"userreport", "user", "controller support"},
		Summary: "List reports of a user",
		Description: `List reports submitted by a Steam user

Listing not yet approved reports is restricted to the same logged in user or moderators
`,
		Errors: []int{
			http.StatusUnprocessableEntity,
			http.StatusForbidden,
		},
		Middlewares: huma.Middlewares{
			auth.ExtractSteamInfoMiddleware,
		},
	}, func(ctx context.Context, req *ListUserReportsByUserRequest) (*UserReportListResponse, error) {
		steamID64, err := strconv.ParseUint(req.SteamID, 10, 64)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("invalid steam_id", err)
		}

		// only allow listing not approved for the same user, or admins/trusted mods
		if req.State != ListUserReportsStateApproved {
			steamId, err := auth.SteamIdFromContext(ctx) // nolint
			if err != nil {
				return nil, err
			}
			ok := steamID64 == steamId

			if !ok {
				steamUser, err := dal.SteamUser().Get(ctx, steamId)
				if err != nil {
					return nil, err
				}
				ok := steamUser.IsAdmin || steamUser.TrustedMod
				if !ok {
					return nil, huma.Error403Forbidden("filtering for not allowed")
				}
			}
		}

		offset := int(req.Limit * (req.Page - 1))

		searchParams := userreport.UserReportSearch{
			SteamID: &steamID64,
			AppName: req.AppName,
			Limit:   int(req.Limit),
			Offset:  &offset,
			Order: &userreport.Order{
				By:        userreport.OrderBy(req.OrderBy),
				Direction: req.OrderDir,
			},
		}
		if req.AppID != 0 {
			searchParams.AppID = &req.AppID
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
			item := dbToResponse(report)
			items = append(items, *item)
		}

		return &UserReportListResponse{
			Body: UserReportList{
				Total: result.Total,
				Items: items,
			},
		}, nil
	})
}
