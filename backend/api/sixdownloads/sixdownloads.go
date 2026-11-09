package sixdownloads

import (
	"context"
	"errors"
	"net/http"
	"os"

	"github.com/Alia5/steaminputdb.com/api/private"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

type SixDownloadsResponse struct {
	Body map[string]int64
}

type SixDownloadRequest struct {
	AssetName string `path:"assetName"`
}

func RegisterRoutes(a huma.API, dal db.DAL) {
	huma.Register(
		a,
		huma.Operation{
			Method: http.MethodGet,
			Path:   "/v1/private/sixdownloads",
			Hidden: os.Getenv("DEV") != "1",
			Middlewares: huma.Middlewares{
				private.Middleware(a),
			},
		},
		func(ctx context.Context, _ *struct{}) (*SixDownloadsResponse, error) {

			stats, err := dal.SixDownloadStats().All(ctx)
			if err != nil {
				return nil, err
			}
			body := make(map[string]int64)
			for _, s := range stats {
				body[s.AssetName] = s.Downloads
			}

			return &SixDownloadsResponse{
				Body: body,
			}, nil
		},
	)
	huma.Register(
		a,
		huma.Operation{
			Method: http.MethodGet,
			Path:   "/v1/private/sixdownloads/{assetName}",
			Hidden: os.Getenv("DEV") != "1",
			Middlewares: huma.Middlewares{
				private.Middleware(a),
			},
		},
		func(ctx context.Context, req *SixDownloadRequest) (*SixDownloadsResponse, error) {

			stat, err := dal.SixDownloadStats().Get(ctx, req.AssetName)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, huma.Error404NotFound("item not found")
				}
				return nil, err
			}
			body := make(map[string]int64)
			body[stat.AssetName] = stat.Downloads

			return &SixDownloadsResponse{
				Body: body,
			}, nil
		},
	)
	huma.Register(
		a,
		huma.Operation{
			Method: http.MethodPost,
			Path:   "/v1/private/sixdownloads/{assetName}",
			Hidden: os.Getenv("DEV") != "1",
			Middlewares: huma.Middlewares{
				private.Middleware(a),
			},
		},
		func(ctx context.Context, req *SixDownloadRequest) (*struct{}, error) {
			err := dal.SixDownloadStats().Increment(ctx, req.AssetName)
			return nil, err
		},
	)
}
