package search

import (
	"context"
	"net/http"

	"github.com/Alia5/steaminputdb.com/api/search/configs"
	"github.com/Alia5/steaminputdb.com/api/search/games"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
)

func RegisterRoutes(a huma.API, dal db.DAL) {
	configs.RegisterRoutes(a)
	games.RegisterRoutes(a, dal)
	registerRoute(a, dal)
}

func registerRoute(a huma.API, dal db.DAL) {

	huma.Register(
		a,
		huma.Operation{
			Method:  http.MethodPost,
			Path:    "/v1/search/",
			Tags:    []string{"search"},
			Summary: "Search Steam games and configurations all at once",
			Description: `Search for games that are available on Steam
**and** Search for SteamInput configurations for Steam and non-Steam games
**all at once**

This endpoint supports no pagination and has pretty strict limits, it's intended for the "main-page" of the Frontend only
`,
			Errors: []int{
				http.StatusUnprocessableEntity,
				http.StatusForbidden,
				http.StatusUnauthorized,
			},
		},
		func(ctx context.Context, req *Request) (*Response, error) {
			return Handler(ctx, req, dal)
		},
	)
}

func Handler(ctx context.Context, req *Request, dal db.DAL) (*Response, error) {
	gamesCh := make(chan *games.AppsResponse)
	configsCh := make(chan *configs.ConfigsResponse)
	errCh := make(chan error, 2)

	go func() {
		gamesResp, err := games.Handler(ctx, dal, &games.SearchAppsRequest{
			Body: games.AppsQueryBody{
				QueryText: req.Body.SearchTerm,
				Limit:     req.Body.LimitGames,
				Filter: games.AppFilter{
					SteamType: games.SteamTypeIncludeFilter{
						IncludeGames: new(true),
						IncludeDemos: new(true),
						IncludeMods:  new(true),
					},
				},
				Include: games.AppsInclude{
					Assets:           true,
					SteamInputDBInfo: true,
				},
			},
		})
		if err != nil {
			errCh <- err
			return
		}
		r := gamesResp.Body.Value.Apps
		if r == nil {
			errCh <- nil
			return
		}
		gamesCh <- r
	}()

	go func() {
		configsResp, err := configs.Handler(ctx, &configs.Request{
			Body: configs.ConfigQueryBody{
				QueryText: req.Body.SearchTerm,
				ConfigPagination: configs.ConfigPagination{
					Limit: req.Body.LimitConfigs,
				},
				Rank: configs.ConfigRank{
					TrendingPeriod: 30,
					By:             configs.RankedByTrend,
				},
			},
		})
		if err != nil {
			errCh <- err
			return
		}
		r := configsResp.Body.Value.Configs
		if r == nil {
			errCh <- nil
			return
		}
		configsCh <- r
	}()

	var gamesResp *games.AppsResponse
	var configsResp *configs.ConfigsResponse

	for range 2 {
		select {
		case err := <-errCh:
			return nil, err
		case gamesResp = <-gamesCh:
		case configsResp = <-configsCh:
		}
	}

	return &Response{
		Body: SearchResponseBody{
			Games:   gamesResp.Items,
			Configs: configsResp.Items,
		},
	}, nil
}
