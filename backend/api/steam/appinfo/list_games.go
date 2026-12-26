package appinfo

import (
	"context"
	"net/http"
	"time"

	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
)

type ListGamesResponse struct {
	Body []Game
}

type Game struct {
	AppID                     uint32     `json:"app_id" example:"440"`
	SteamInputDBInfoUpdatedAt *time.Time `json:"steaminputdb_info_updated_at,omitempty"`
}

func registerListGames(a huma.API, dal db.DAL) {
	huma.Register(
		a,
		huma.Operation{
			Method:      http.MethodGet,
			Path:        "/v1/steam/games",
			Tags:        []string{"steam", "games"},
			Summary:     "List all known Steam games",
			Description: "List the app IDs of all Steam games known to SteamInputDB and when their controller support info was last updated",
			Errors: []int{
				http.StatusBadGateway,
			},
		},
		func(c context.Context, _ *struct{}) (*ListGamesResponse, error) {
			dbGames, err := dal.AppInfo().ListGames(c)
			if err != nil {
				return nil, huma.Error502BadGateway("database error", err)
			}

			games := make([]Game, len(dbGames))
			for i, dbGame := range dbGames {
				games[i] = Game(dbGame)
			}
			return &ListGamesResponse{
				Body: games,
			}, nil
		},
	)
}
