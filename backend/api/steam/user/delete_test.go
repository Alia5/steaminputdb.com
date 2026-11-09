package user_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/api/steam/user"
	"github.com/Alia5/steaminputdb.com/config"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/models"
	sidbtest "github.com/Alia5/steaminputdb.com/testing"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestDeleteUser(t *testing.T) {
	type testCase struct {
		name           string
		path           string
		setupToken     func() string
		expectedStatus int
		expectedBody   string
		setup          func(t *testing.T)
		extraChecks    func(t *testing.T, dal db.DAL)
	}

	userToken := func() string {
		claims := jwt.MapClaims{
			"sub": "76561197997352479",
			"exp": time.Now().Add(time.Hour).Unix(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString([]byte(config.Parsed.JWTSecret))
		return tokenString
	}

	var dal db.DAL

	testCases := []testCase{
		{
			name:           "UNAUTHENTICATED",
			path:           "/v1/user/76561197997352479",
			expectedStatus: http.StatusUnauthorized,
			expectedBody: `{
				"title": "Unauthorized",
				"status": 401,
				"detail": "missing token"
			}`,
		},
		{
			name:           "INVALID_USER_ID",
			path:           "/v1/user/invalid",
			setupToken:     userToken,
			expectedStatus: http.StatusNotFound,
			expectedBody: `{
				"title": "Not Found",
				"status": 404,
				"detail": "user not found"
			}`,
		},
		{
			name:           "OTHER_USER_REQUESTER_UNKNOWN",
			path:           "/v1/user/76561197960265728",
			setupToken:     userToken,
			expectedStatus: http.StatusForbidden,
			expectedBody: `{
				"title": "Forbidden",
				"status": 403,
				"detail": "admin privileges required"
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197960265728,
					PersonaName: "OtherUser",
				})
				require.NoError(t, err)
			},
		},
		{
			name:           "OTHER_USER_TRUSTED_MOD",
			path:           "/v1/user/76561197960265728",
			setupToken:     userToken,
			expectedStatus: http.StatusForbidden,
			expectedBody: `{
				"title": "Forbidden",
				"status": 403,
				"detail": "admin privileges required"
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestMod",
					TrustedMod:  true,
				})
				require.NoError(t, err)
				err = dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197960265728,
					PersonaName: "OtherUser",
				})
				require.NoError(t, err)
			},
			extraChecks: func(t *testing.T, dal db.DAL) {
				_, err := dal.SteamUser().Get(context.Background(), 76561197960265728)
				require.NoError(t, err)
			},
		},
		{
			name:           "NOT_FOUND",
			path:           "/v1/user/76561197997352479",
			setupToken:     userToken,
			expectedStatus: http.StatusNotFound,
			expectedBody: `{
				"title": "Not Found",
				"status": 404,
				"detail": "user not found"
			}`,
		},
		{
			name:           "SUCCESS_OWN",
			path:           "/v1/user/76561197997352479",
			setupToken:     userToken,
			expectedStatus: http.StatusNoContent,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:          uuid.MustParse("00000000-0000-0000-0000-000000000001"),
					UserSteamID: new(uint64(76561197997352479)),
					AppID:       999999,
				})
				require.NoError(t, err)
			},
			extraChecks: func(t *testing.T, dal db.DAL) {
				_, err := dal.SteamUser().Get(context.Background(), 76561197997352479)
				assert.True(t, errors.Is(err, gorm.ErrRecordNotFound))
				report, err := dal.UserReport().Get(
					context.Background(),
					uuid.MustParse("00000000-0000-0000-0000-000000000001"),
				)
				require.NoError(t, err)
				assert.Nil(t, report.UserSteamID)
			},
		},
		{
			name:           "SUCCESS_OWN_INCLUDE_REPORTS",
			path:           "/v1/user/76561197997352479?includeReports=true",
			setupToken:     userToken,
			expectedStatus: http.StatusNoContent,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					ID:          uuid.MustParse("00000000-0000-0000-0000-000000000001"),
					UserSteamID: new(uint64(76561197997352479)),
					AppID:       999999,
				})
				require.NoError(t, err)
			},
			extraChecks: func(t *testing.T, dal db.DAL) {
				_, err := dal.SteamUser().Get(context.Background(), 76561197997352479)
				assert.True(t, errors.Is(err, gorm.ErrRecordNotFound))
				_, err = dal.UserReport().Get(context.Background(), uuid.MustParse("00000000-0000-0000-0000-000000000001"))
				assert.True(t, errors.Is(err, gorm.ErrRecordNotFound))
			},
		},
		{
			name:           "SUCCESS_ADMIN_OTHER_USER",
			path:           "/v1/user/76561197960265728",
			setupToken:     userToken,
			expectedStatus: http.StatusNoContent,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestAdmin",
					IsAdmin:     true,
				})
				require.NoError(t, err)
				err = dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197960265728,
					PersonaName: "OtherUser",
				})
				require.NoError(t, err)
			},
			extraChecks: func(t *testing.T, dal db.DAL) {
				_, err := dal.SteamUser().Get(context.Background(), 76561197960265728)
				assert.True(t, errors.Is(err, gorm.ErrRecordNotFound))
				_, err = dal.SteamUser().Get(context.Background(), 76561197997352479)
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
			user.RegisterRoutes(api, dal, memcache.New(time.Hour, 100))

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
