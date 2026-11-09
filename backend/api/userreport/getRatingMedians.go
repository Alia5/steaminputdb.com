package userreport

import (
	"context"
	"net/http"
	"os"

	"github.com/Alia5/steaminputdb.com/api/apikey"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/danielgtaylor/huma/v2"
)

type GetRatingMediansRequest struct {
	AppID uint32                 `path:"app_id" required:"true"`
	State models.UserReportState `query:"state" default:"approved" enum:"pending,approved,denied"`
}

type RatingMedians struct {
	TotalMedian             *models.ControllerSupportRating `json:"total_median,omitempty"`
	ControllerSupportMedian *models.ControllerSupportRating `json:"controller_support_median,omitempty"`
	MixedInputMedian        *models.ControllerSupportRating `json:"mixed_input_median,omitempty"`
	SIAPIMedian             *models.ControllerSupportRating `json:"steaminputapi_median,omitempty"`
}

type GetRatingMediansResponse struct {
	Body *RatingMedians
}

func GetRatingMedians(a huma.API, dal db.DAL) {
	huma.Register(a, huma.Operation{
		Method:      http.MethodGet,
		Path:        "/v1/private/userreport/app/{app_id}/rating-medians",
		Tags:        []string{"userreport", "games", "controller support"},
		Summary:     "Get user report rating medians",
		Description: "Median of each rating category over an app's user reports in the given state, unrated values excluded",
		Hidden:      os.Getenv("DEV") != "1",
		Middlewares: huma.Middlewares{
			apikey.Middleware(a, dal),
		},
	}, func(ctx context.Context, req *GetRatingMediansRequest) (*GetRatingMediansResponse, error) {
		medians, err := dal.UserReport().RatingMedians(ctx, req.AppID, req.State)
		if err != nil {
			return nil, err
		}
		return &GetRatingMediansResponse{
			Body: &RatingMedians{
				TotalMedian:             medians.TotalMedian,
				ControllerSupportMedian: medians.ControllerSupportMedian,
				MixedInputMedian:        medians.MixedInputMedian,
				SIAPIMedian:             medians.SIAPIMedian,
			},
		}, nil
	})
}
