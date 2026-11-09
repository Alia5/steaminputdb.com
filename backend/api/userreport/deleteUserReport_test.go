package userreport_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/api/userreport"
	"github.com/Alia5/steaminputdb.com/config"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/dal/modlog"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/Alia5/steaminputdb.com/steam/steamtypes"
	sidbtest "github.com/Alia5/steaminputdb.com/testing"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestDeleteUserReport(t *testing.T) {
	type testCase struct {
		name           string
		path           string
		setupToken     func() string
		expectedStatus int
		expectedBody   string
		setup          func(t *testing.T)
		extraChecks    func(t *testing.T, dal db.DAL)
	}

	moderatorToken := func() string {
		claims := jwt.MapClaims{
			"sub": "76561197997352479",
			"exp": time.Now().Add(time.Hour).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString([]byte(config.Parsed.JWTSecret))
		return tokenString
	}

	var dal db.DAL

	insertModerator := func(t *testing.T) {
		err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
			SteamID:     76561197997352479,
			PersonaName: "TestMod",
			TrustedMod:  true,
		})
		require.NoError(t, err)
	}
	insertReport := func(t *testing.T) {
		_, err := dal.UserReport().Insert(context.Background(), &models.UserReport{
			ID:                      uuid.MustParse("00000000-0000-0000-0000-000000000001"),
			CreatedAt:               time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
			UserSteamID:             new(uint64(76561197997352479)),
			AppID:                   999999,
			SteamInputDBRatingTotal: 2,
			General: models.UserReportGeneral{
				UsedControllers: []steamtypes.ControllerType{steamtypes.ControllerTypePS5},
			},
		})
		require.NoError(t, err)
	}

	testCases := []testCase{
		{
			name:           "UNAUTHENTICATED",
			path:           "/v1/userreport/00000000-0000-0000-0000-000000000001",
			expectedStatus: http.StatusUnauthorized,
			expectedBody: `{
				"title": "Unauthorized",
				"status": 401,
				"detail": "missing token"
			}`,
		},
		{
			name:           "USER_UNKNOWN",
			path:           "/v1/userreport/00000000-0000-0000-0000-000000000001",
			setupToken:     moderatorToken,
			expectedStatus: http.StatusForbidden,
			expectedBody: `{
				"title": "Forbidden",
				"status": 403,
				"detail": "authentication error"
			}`,
		},
		{
			name:           "NOT_MODERATOR_OTHER_USER",
			path:           "/v1/userreport/00000000-0000-0000-0000-000000000001",
			setupToken:     moderatorToken,
			expectedStatus: http.StatusForbidden,
			expectedBody: `{
				"title": "Forbidden",
				"status": 403,
				"detail": "moderator privileges required"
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
					UserSteamID:             new(uint64(1)),
					AppID:                   999999,
					SteamInputDBRatingTotal: 2,
					General: models.UserReportGeneral{
						UsedControllers: []steamtypes.ControllerType{steamtypes.ControllerTypePS5},
					},
				})
				require.NoError(t, err)
			},
			extraChecks: func(t *testing.T, dal db.DAL) {
				_, err := dal.UserReport().Get(context.Background(), uuid.MustParse("00000000-0000-0000-0000-000000000001"))
				require.NoError(t, err)
			},
		},
		{
			name:           "NOT_MODERATOR_NOT_FOUND",
			path:           "/v1/userreport/00000000-0000-0000-0000-000000000001",
			setupToken:     moderatorToken,
			expectedStatus: http.StatusNotFound,
			expectedBody: `{
				"title": "Not Found",
				"status": 404,
				"detail": "report not found"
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
			name:           "SUCCESS_OWN",
			path:           "/v1/userreport/00000000-0000-0000-0000-000000000001",
			setupToken:     moderatorToken,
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
				"hw_features": {},
				"steaminputapi_support": {}
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
				})
				require.NoError(t, err)
				insertReport(t)
			},
			extraChecks: func(t *testing.T, dal db.DAL) {
				_, err := dal.UserReport().Get(context.Background(), uuid.MustParse("00000000-0000-0000-0000-000000000001"))
				assert.True(t, errors.Is(err, gorm.ErrRecordNotFound))
			},
		},
		{
			name:           "NOT_FOUND",
			path:           "/v1/userreport/00000000-0000-0000-0000-000000000001",
			setupToken:     moderatorToken,
			expectedStatus: http.StatusNotFound,
			expectedBody: `{
				"title": "Not Found",
				"status": 404,
				"detail": "report not found"
			}`,
			setup: insertModerator,
			extraChecks: func(t *testing.T, dal db.DAL) {
				events, err := dal.ModLog().Search(context.Background(), &modlog.ModLogSearch{})
				require.NoError(t, err)
				assert.Empty(t, events)
			},
		},
		{
			name:           "SUCCESS",
			path:           "/v1/userreport/00000000-0000-0000-0000-000000000001",
			setupToken:     moderatorToken,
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
				"hw_features": {},
				"steaminputapi_support": {}
			}`,
			setup: func(t *testing.T) {
				insertModerator(t)
				insertReport(t)
			},
			extraChecks: func(t *testing.T, dal db.DAL) {
				_, err := dal.UserReport().Get(context.Background(), uuid.MustParse("00000000-0000-0000-0000-000000000001"))
				assert.True(t, errors.Is(err, gorm.ErrRecordNotFound))

				events, err := dal.ModLog().Search(context.Background(), &modlog.ModLogSearch{})
				require.NoError(t, err)
				require.Len(t, events, 1)
				assert.Equal(t, models.ModEventTypeUserReportDeleted, events[0].Event)
				require.NotNil(t, events[0].UserSteamID)
				assert.Equal(t, uint64(76561197997352479), *events[0].UserSteamID)
				assert.Contains(t, string(events[0].Info), `"ID":"00000000-0000-0000-0000-000000000001"`)
				assert.Contains(t, string(events[0].Info), `"AppID":999999`)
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

			var token string
			if tc.setupToken != nil {
				token = tc.setupToken()
			}

			var cookieHeader string
			if token != "" {
				cookieHeader = "Cookie: token=" + token
			}

			var resp *httptest.ResponseRecorder
			if cookieHeader != "" {
				resp = api.Delete(tc.path, cookieHeader)
			} else {
				resp = api.Delete(tc.path)
			}

			assert.Equal(t, tc.expectedStatus, resp.Code, "body: %s", resp.Body.String())
			if tc.expectedBody != "" {
				assert.JSONEq(t, tc.expectedBody, resp.Body.String())
			}
			if tc.extraChecks != nil {
				tc.extraChecks(t, dal)
			}
		})
	}
}
