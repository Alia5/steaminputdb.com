package userreport

import (
	"context"
	"errors"
	"net/http"

	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GetUserReportRequest struct {
	ID uuid.UUID `path:"id" required:"true" format:"uuid"`
}

type GetUserReportResponse struct {
	Body *UserReport
}

func GetUserReport(a huma.API, dal db.DAL) {
	huma.Register(a, huma.Operation{
		Method:      http.MethodGet,
		Path:        "/v1/userreport/{id}",
		Tags:        []string{"userreport", "games", "controller support"},
		Summary:     "Get a user report",
		Description: `Get a single user report by its ID`,
		Errors: []int{
			http.StatusNotFound,
			http.StatusUnprocessableEntity,
		},
	}, func(ctx context.Context, req *GetUserReportRequest) (*GetUserReportResponse, error) {
		report, err := dal.UserReport().Get(ctx, req.ID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, huma.Error404NotFound("report not found")
			}
			return nil, err
		}

		responseReport, err := dbToResponse(report)
		if err != nil {
			return nil, err
		}

		return &GetUserReportResponse{
			Body: responseReport,
		}, nil
	})
}
