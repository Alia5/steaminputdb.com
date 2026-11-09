package userreport_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/api/userreport"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/Alia5/steaminputdb.com/steam/steamtypes"
	sidbtest "github.com/Alia5/steaminputdb.com/testing"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUserReport(t *testing.T) {
	type testCase struct {
		name           string
		path           string
		query          string
		expectedStatus int
		expectedBody   string
		setup          func(t *testing.T)
	}

	var dal db.DAL

	testCases := []testCase{
		{
			name:           "INVALID_ID",
			path:           "/v1/userreport/not-a-uuid",
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name:           "NOT_FOUND",
			path:           "/v1/userreport/00000000-0000-0000-0000-000000000001",
			expectedStatus: http.StatusNotFound,
			expectedBody: `{
				"title": "Not Found",
				"status": 404,
				"detail": "report not found"
			}`,
		},
		{
			name:           "SUCCESS",
			path:           "/v1/userreport/00000000-0000-0000-0000-000000000001",
			expectedStatus: http.StatusOK,
			expectedBody: `{
				"id": "00000000-0000-0000-0000-000000000001",
				"created_at": "2026-01-02T03:04:05Z",
				"steam_user_id": "76561197997352479",
				"state": "pending",
				"app_id": 999999,
				"rating": {
					"steaminputdb_rating_total": 2
				},
				"general": {
					"used_controllers": ["controller_ps5"]
				},
				"glyphs": {},
				"mixed_input": {},
				"hw_features": {
					"notes": "hw notes"
				},
				"steaminputapi_support": {},
				"general_notes": "general notes"
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:                      uuid.MustParse("00000000-0000-0000-0000-000000000001"),
					CreatedAt:               time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
					UserSteamID:             new(uint64(76561197997352479)),
					AppID:                   999999,
					SteamInputDBRatingTotal: 2,
					General: models.UserReportGeneral{
						UsedControllers: []steamtypes.ControllerType{steamtypes.ControllerTypePS5},
					},
					HWFeatureNotes: new("hw notes"),
					GeneralNotes:   new("general notes"),
				})
				require.NoError(t, err)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var api humatest.TestAPI
			var err error
			api, dal, err = sidbtest.MockAPI(t)
			require.NoError(t, err)
			userreport.RegisterRoutes(api, dal, memcache.New(time.Hour, 100), memcache.New(time.Hour, 100))

			if tc.setup != nil {
				tc.setup(t)
			}

			resp := api.Get(tc.path + tc.query)

			assert.Equal(t, tc.expectedStatus, resp.Code, "body: %s", resp.Body.String())
			if tc.expectedBody != "" {
				assert.JSONEq(t, tc.expectedBody, resp.Body.String())
			}
		})
	}
}
