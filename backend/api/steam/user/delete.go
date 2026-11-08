package user

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strconv"

	"github.com/Alia5/steaminputdb.com/api/steam/auth"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

type DeleteUserResponse struct {
	Status int
}

type DeleteUserRequest struct {
	UserID         string `path:"userID"`
	IncludeReports bool   `query:"includeReports" default:"false"`
}

func registerDelete(a huma.API, dal db.DAL) {
	huma.Register(
		a,
		huma.Operation{
			Method: http.MethodDelete,
			Path:   "/v1/user/{userID}",
			Tags:   []string{"user"},
			Middlewares: huma.Middlewares{
				auth.ForceAuthMiddleware(a),
			},
			Hidden: os.Getenv("DEV") != "1",
			Errors: []int{
				http.StatusUnauthorized,
				http.StatusForbidden,
				http.StatusNotFound,
			},
		},
		func(ctx context.Context, i *DeleteUserRequest) (*DeleteUserResponse, error) {
			steamID, err := auth.SteamIdFromContext(ctx)
			if err != nil {
				return nil, err
			}
			userID, err := strconv.ParseUint(i.UserID, 10, 64)
			if err != nil {
				return nil, huma.Error404NotFound("user not found")
			}
			if steamID != userID {
				steamUser, err := dal.SteamUser().Get(ctx, steamID)
				if err != nil || !steamUser.IsAdmin {
					return nil, huma.Error403Forbidden("admin privileges required")
				}
			}
			err = dal.SteamUser().Delete(ctx, userID, i.IncludeReports)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, huma.Error404NotFound("user not found")
				}
				return nil, err
			}
			return &DeleteUserResponse{
				Status: http.StatusNoContent,
			}, nil
		},
	)
}
