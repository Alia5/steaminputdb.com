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

type ListUserReportsState string

const (
	ListUserReportsStateAll        ListUserReportsState = "all"
	ListUserReportsStateUnrejected ListUserReportsState = "unrejected"
	ListUserReportsStatePending    ListUserReportsState = "pending"
	ListUserReportsStateApproved   ListUserReportsState = "approved"
	ListUserReportsStateDenied     ListUserReportsState = "denied"
)

type ListUserReportsByAppRequest struct {
	AppID    uint32                    `path:"app_id" required:"true"`
	Limit    uint32                    `query:"limit" default:"20" maximum:"50" min:"1"`
	Page     uint32                    `query:"page" default:"1"`
	State    ListUserReportsState      `query:"state" default:"approved" enum:"all,unrejected,pending,approved,denied"`
	UserId   string                    `query:"user_id"` // nolint
	UserName string                    `query:"user_name"`
	OrderBy  string                    `query:"order_by" default:"date" enum:"date,user_name,rating,controller_support_rating,mixed_input_rating,siapi_rating"`
	OrderDir userreport.OrderDirection `query:"order_dir" default:"desc" enum:"asc,desc"`
}

type UserReportListResponse struct {
	Body UserReportList
}

type UserReportList struct {
	Total int64        `json:"total"`
	Items []UserReport `json:"items"`
}

func ListUserReportsByApp(a huma.API, dal db.DAL) {
	huma.Register(a, huma.Operation{
		Method:  http.MethodGet,
		Path:    "/v1/userreport/app/{app_id}",
		Tags:    []string{"userreport", "games", "controller support"},
		Summary: "List user reports for a game",
		Description: `
List user reports submitted for a game

Listing not yet approved reports is restricted to the same logged in user or moderators
`,
		Errors: []int{
			http.StatusUnprocessableEntity,
			http.StatusForbidden,
		},
		Middlewares: huma.Middlewares{
			auth.ExtractSteamInfoMiddleware,
		},
	}, func(ctx context.Context, req *ListUserReportsByAppRequest) (*UserReportListResponse, error) {

		var userID64 uint64
		if req.UserId != "" {
			var err error
			userID64, err = strconv.ParseUint(req.UserId, 10, 64)
			if err != nil {
				return nil, huma.Error422UnprocessableEntity("invalid user_id", err)
			}
		}

		// only allow listing not approved for the same user, or admins/trusted mods
		if req.State != ListUserReportsStateApproved {
			steamId, err := auth.SteamIdFromContext(ctx) // nolint
			if err != nil {
				return nil, err
			}
			ok := userID64 == steamId

			if !ok {
				steamUser, err := dal.SteamUser().Get(ctx, steamId)
				if err != nil {
					return nil, err
				}
				ok := steamUser.IsAdmin || steamUser.TrustedMod
				if !ok {
					return nil, huma.Error403Forbidden("listing unapproved reports not allowed")
				}
			}
		}

		offset := int(req.Limit * (req.Page - 1))

		searchParams := userreport.UserReportSearch{
			AppID:    &req.AppID,
			UserName: req.UserName,
			Limit:    int(req.Limit),
			Offset:   &offset,
			Order: &userreport.Order{
				By:        userreport.OrderBy(req.OrderBy),
				Direction: req.OrderDir,
			},
		}
		if userID64 != 0 {
			searchParams.SteamID = &userID64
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
