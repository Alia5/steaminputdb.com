package userreport

import (
	"context"
	"net/http"

	"github.com/Alia5/steaminputdb.com/api/steam/auth"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/dal/userreport"
	"github.com/danielgtaylor/huma/v2"
)

type ListUserReportsByAppRequest struct {
	AppID    uint32 `path:"app_id" required:"true"`
	Limit    uint32 `query:"limit" default:"20" maximum:"50" min:"1"`
	Page     uint32 `query:"page" default:"1"`
	Approved bool   `query:"approved" default:"true"`
	UserId   uint64 `query:"user_id" default:"0"`
	OrderBy  string `query:"order_by" default:"date" enum:"date,user_name"`
	Desc     bool   `query:"desc" default:"true"`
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

		// only allow listung unapproved for the same user, or admins/trusted mods
		if !req.Approved {
			steamId, err := auth.SteamIdFromContext(ctx)
			if err != nil {
				return nil, err
			}
			ok := req.UserId == steamId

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
		direction := userreport.OrderAsc
		if req.Desc {
			direction = userreport.OrderDesc
		}

		searchParams := userreport.UserReportSearch{
			AppID:    &req.AppID,
			Approved: &req.Approved,
			Limit:    int(req.Limit),
			Offset:   &offset,
			Order: &userreport.Order{
				By:        userreport.OrderBy(req.OrderBy),
				Direction: direction,
			},
		}
		if req.UserId != 0 {
			searchParams.SteamID = &req.UserId
		}
		result, err := dal.UserReport().Search(ctx, searchParams)
		if err != nil {
			return nil, err
		}

		items := make([]UserReport, 0, len(result.Items))
		for _, report := range result.Items {
			item, err := dbToResponse(report)
			if err != nil {
				return nil, err
			}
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
