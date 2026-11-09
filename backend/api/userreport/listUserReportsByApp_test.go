package userreport_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/api/userreport"
	"github.com/Alia5/steaminputdb.com/config"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/Alia5/steaminputdb.com/steam/steamtypes"
	sidbtest "github.com/Alia5/steaminputdb.com/testing"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListUserReportsByApp(t *testing.T) {
	type testCase struct {
		name           string
		path           string
		query          string
		expectedStatus int
		expectedBody   string
		setup          func(t *testing.T)
	}

	claims := jwt.MapClaims{
		"sub": "76561197997352479",
		"exp": time.Now().Add(time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(config.Parsed.JWTSecret))
	cookieHeader := "Cookie: token=" + tokenString

	var dal db.DAL

	testCases := []testCase{
		{
			name:           "EMPTY",
			path:           "/v1/userreport/app/999999",
			expectedStatus: http.StatusOK,
			expectedBody: `{
				"total": 0,
				"items": []
			}`,
		},
		{
			name:           "DEFAULT_ONLY_APPROVED",
			path:           "/v1/userreport/app/999999",
			expectedStatus: http.StatusOK,
			expectedBody: `{
				"total": 1,
				"items": [
					{
						"id": "00000000-0000-0000-0000-000000000001",
						"created_at": "2026-01-02T03:04:05Z",
						"steam_user_id": "76561197997352479",
						"state": "approved",
						"app_id": 999999,
						"rating": {
							"steaminputdb_rating_total": 2
						},
						"general": {
							"used_controllers": ["controller_ps5"]
						},
						"glyphs": {},
						"mixed_input": {},
						"hw_features": {},
						"steaminputapi_support": {}
					}
				]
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
					State:                   models.UserReportStateApproved,
					SteamInputDBRatingTotal: 2,
					General: models.UserReportGeneral{
						UsedControllers: []steamtypes.ControllerType{
							steamtypes.ControllerTypePS5,
						},
					},
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:                      uuid.MustParse("00000000-0000-0000-0000-000000000002"),
					CreatedAt:               time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC),
					UserSteamID:             new(uint64(76561197997352479)),
					AppID:                   999999,
					SteamInputDBRatingTotal: 3,
					General: models.UserReportGeneral{
						UsedControllers: []steamtypes.ControllerType{
							steamtypes.ControllerTypeXboxOne,
						},
					},
				})
				require.NoError(t, err)
			},
		},
		{
			name:           "USER_NAME_FILTER",
			path:           "/v1/userreport/app/999999",
			query:          "?user_name=other",
			expectedStatus: http.StatusOK,
			expectedBody: `{
				"total": 1,
				"items": [
					{
						"id": "00000000-0000-0000-0000-000000000002",
						"created_at": "2026-01-03T03:04:05Z",
						"steam_user_id": "1",
						"state": "approved",
						"app_id": 999999,
						"rating": {
							"steaminputdb_rating_total": 3
						},
						"general": {},
						"glyphs": {},
						"mixed_input": {},
						"hw_features": {},
						"steaminputapi_support": {}
					}
				]
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
				})
				require.NoError(t, err)
				err = dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     1,
					PersonaName: "OtherUser",
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:                      uuid.MustParse("00000000-0000-0000-0000-000000000001"),
					CreatedAt:               time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
					UserSteamID:             new(uint64(76561197997352479)),
					AppID:                   999999,
					State:                   models.UserReportStateApproved,
					SteamInputDBRatingTotal: 2,
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:                      uuid.MustParse("00000000-0000-0000-0000-000000000002"),
					CreatedAt:               time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC),
					UserSteamID:             new(uint64(1)),
					AppID:                   999999,
					State:                   models.UserReportStateApproved,
					SteamInputDBRatingTotal: 3,
				})
				require.NoError(t, err)
			},
		},
		{
			name:           "ORDER_BY_USER_NAME_ASC",
			path:           "/v1/userreport/app/999999",
			query:          "?order_by=user_name&order_dir=asc",
			expectedStatus: http.StatusOK,
			expectedBody: `{
				"total": 2,
				"items": [
					{
						"id": "00000000-0000-0000-0000-000000000002",
						"created_at": "2026-01-03T03:04:05Z",
						"steam_user_id": "1",
						"state": "approved",
						"app_id": 999999,
						"rating": {
							"steaminputdb_rating_total": 3
						},
						"general": {},
						"glyphs": {},
						"mixed_input": {},
						"hw_features": {},
						"steaminputapi_support": {}
					},
					{
						"id": "00000000-0000-0000-0000-000000000001",
						"created_at": "2026-01-02T03:04:05Z",
						"steam_user_id": "76561197997352479",
						"state": "approved",
						"app_id": 999999,
						"rating": {
							"steaminputdb_rating_total": 2
						},
						"general": {},
						"glyphs": {},
						"mixed_input": {},
						"hw_features": {},
						"steaminputapi_support": {}
					}
				]
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
				})
				require.NoError(t, err)
				err = dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     1,
					PersonaName: "OtherUser",
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:                      uuid.MustParse("00000000-0000-0000-0000-000000000001"),
					CreatedAt:               time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
					UserSteamID:             new(uint64(76561197997352479)),
					AppID:                   999999,
					State:                   models.UserReportStateApproved,
					SteamInputDBRatingTotal: 2,
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:                      uuid.MustParse("00000000-0000-0000-0000-000000000002"),
					CreatedAt:               time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC),
					UserSteamID:             new(uint64(1)),
					AppID:                   999999,
					State:                   models.UserReportStateApproved,
					SteamInputDBRatingTotal: 3,
				})
				require.NoError(t, err)
			},
		},
		{
			name:           "UNAPPROVED_NO_USER_FORBIDDEN",
			path:           "/v1/userreport/app/999999",
			query:          "?state=pending",
			expectedStatus: http.StatusForbidden,
			expectedBody: `{
				"title": "Forbidden",
				"status": 403,
				"detail": "listing unapproved reports not allowed"
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
				})
				require.NoError(t, err)
			},
		},
		{
			name:           "UNAPPROVED_OTHER_USER_FORBIDDEN",
			path:           "/v1/userreport/app/999999",
			query:          "?state=pending&user_id=1",
			expectedStatus: http.StatusForbidden,
			expectedBody: `{
				"title": "Forbidden",
				"status": 403,
				"detail": "listing unapproved reports not allowed"
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
				})
				require.NoError(t, err)
			},
		},
		{
			name:           "SUCCESS_UNAPPROVED_OWN",
			path:           "/v1/userreport/app/999999",
			query:          "?state=pending&user_id=76561197997352479",
			expectedStatus: http.StatusOK,
			expectedBody: `{
				"total": 1,
				"items": [
					{
						"id": "00000000-0000-0000-0000-000000000002",
						"created_at": "2026-01-03T03:04:05Z",
						"steam_user_id": "76561197997352479",
						"state": "pending",
						"app_id": 999999,
						"rating": {
							"steaminputdb_rating_total": 3
						},
						"general": {
							"used_controllers": ["controller_xboxone"]
						},
						"glyphs": {},
						"mixed_input": {},
						"hw_features": {},
						"steaminputapi_support": {}
					}
				]
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:                      uuid.MustParse("00000000-0000-0000-0000-000000000002"),
					CreatedAt:               time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC),
					UserSteamID:             new(uint64(76561197997352479)),
					AppID:                   999999,
					SteamInputDBRatingTotal: 3,
					General: models.UserReportGeneral{
						UsedControllers: []steamtypes.ControllerType{
							steamtypes.ControllerTypeXboxOne,
						},
					},
				})
				require.NoError(t, err)
			},
		},
		{
			name:           "SUCCESS_UNREJECTED_OWN",
			path:           "/v1/userreport/app/999999",
			query:          "?state=unrejected&user_id=76561197997352479",
			expectedStatus: http.StatusOK,
			expectedBody: `{
				"total": 2,
				"items": [
					{
						"id": "00000000-0000-0000-0000-000000000002",
						"created_at": "2026-01-03T03:04:05Z",
						"steam_user_id": "76561197997352479",
						"state": "pending",
						"app_id": 999999,
						"rating": {
							"steaminputdb_rating_total": 3
						},
						"general": {
							"used_controllers": ["controller_xboxone"]
						},
						"glyphs": {},
						"mixed_input": {},
						"hw_features": {},
						"steaminputapi_support": {}
					},
					{
						"id": "00000000-0000-0000-0000-000000000001",
						"created_at": "2026-01-02T03:04:05Z",
						"steam_user_id": "76561197997352479",
						"state": "approved",
						"app_id": 999999,
						"rating": {
							"steaminputdb_rating_total": 2
						},
						"general": {
							"used_controllers": ["controller_ps5"]
						},
						"glyphs": {},
						"mixed_input": {},
						"hw_features": {},
						"steaminputapi_support": {}
					}
				]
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
					State:                   models.UserReportStateApproved,
					SteamInputDBRatingTotal: 2,
					General: models.UserReportGeneral{
						UsedControllers: []steamtypes.ControllerType{
							steamtypes.ControllerTypePS5,
						},
					},
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:                      uuid.MustParse("00000000-0000-0000-0000-000000000002"),
					CreatedAt:               time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC),
					UserSteamID:             new(uint64(76561197997352479)),
					AppID:                   999999,
					SteamInputDBRatingTotal: 3,
					General: models.UserReportGeneral{
						UsedControllers: []steamtypes.ControllerType{
							steamtypes.ControllerTypeXboxOne,
						},
					},
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:                      uuid.MustParse("00000000-0000-0000-0000-000000000003"),
					CreatedAt:               time.Date(2026, 1, 4, 3, 4, 5, 0, time.UTC),
					UserSteamID:             new(uint64(76561197997352479)),
					AppID:                   999999,
					State:                   models.UserReportStateDenied,
					SteamInputDBRatingTotal: 1,
					General: models.UserReportGeneral{
						UsedControllers: []steamtypes.ControllerType{
							steamtypes.ControllerTypeXboxOne,
						},
					},
				})
				require.NoError(t, err)
			},
		},
		{
			name:           "SUCCESS_UNAPPROVED_ADMIN",
			path:           "/v1/userreport/app/999999",
			query:          "?state=pending",
			expectedStatus: http.StatusOK,
			expectedBody: `{
				"total": 1,
				"items": [
					{
						"id": "00000000-0000-0000-0000-000000000002",
						"created_at": "2026-01-03T03:04:05Z",
						"steam_user_id": "1",
						"state": "pending",
						"app_id": 999999,
						"rating": {
							"steaminputdb_rating_total": 3
						},
						"general": {
							"used_controllers": ["controller_xboxone"]
						},
						"glyphs": {},
						"mixed_input": {},
						"hw_features": {},
						"steaminputapi_support": {}
					}
				]
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
					IsAdmin:     true,
				})
				require.NoError(t, err)
				err = dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     1,
					PersonaName: "OtherUser",
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:                      uuid.MustParse("00000000-0000-0000-0000-000000000002"),
					CreatedAt:               time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC),
					UserSteamID:             new(uint64(1)),
					AppID:                   999999,
					SteamInputDBRatingTotal: 3,
					General: models.UserReportGeneral{
						UsedControllers: []steamtypes.ControllerType{
							steamtypes.ControllerTypeXboxOne,
						},
					},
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

			resp := api.Get(tc.path+tc.query, cookieHeader)

			assert.Equal(t, tc.expectedStatus, resp.Code, "body: %s", resp.Body.String())
			if tc.expectedBody != "" {
				assert.JSONEq(t, tc.expectedBody, resp.Body.String())
			}
		})
	}
}
