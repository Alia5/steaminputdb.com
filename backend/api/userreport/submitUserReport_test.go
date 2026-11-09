package userreport_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/api/userreport"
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

var reqBody = `{
		"rating": {
			"steaminputdb_rating_total": 4,
			"controller_support_rating": 3
		},
		"general": {
			"used_controllers": ["controller_xboxone", "controller_generic"],
			"unlisted_controller_name": "8BitDo",
			"operating_system": "linux",
			"remapper_used": true,
			"remapper_name": "reWASD",
			"custom_firmware_dongle_used": false
		},
		"glyphs": {
			"autodetect": true,
			"manual_select": false,
			"notes": "glyph notes",
			"controllers": [
				{
					"controller_type": "controller_ps5",
					"selected": true,
					"notes": "ps5"
				},
				{
					"controller_type": "controller_xboxone",
					"selected": false
				}
			]
		},
		"mixed_input": {
			"type": 2,
			"glyph_flicker": false,
			"notes": "mixed notes",
			"rating": 4
		},
		"hw_features": {
			"notes": "hw notes",
			"features": [
				{
					"feature": 2,
					"controller_family": 0,
					"selected": true,
					"notes": "rumble"
				}
			]
		},
		"steaminputapi_support": {
			"type": 3,
			"camera_support_type": 3,
			"pixels_per_360": "1234",
			"tags": [
				{
					"tag": 2,
					"selected": true
				}
			],
			"glyphs": [
				{
					"type": 1,
					"selected": true
				}
			],
			"rating": 4,
			"notes": "siapi notes"
		},
		"controller_support_mods": [
			{
				"url": "https://example.com/a",
				"name": "Mod A"
			}
		],
		"general_notes": "general notes"
	}`

func TestSubmitUserReport(t *testing.T) {
	type testCase struct {
		name           string
		path           string
		body           string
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
			name:           "APP_NOT_FOUND",
			path:           "/v1/userreport/999998",
			body:           reqBody,
			expectedStatus: http.StatusNotFound,
			expectedBody: `{
				"title": "Not Found",
				"status": 404,
				"detail": "app not found"
			}`,
		},
		{
			name:           "BANNED",
			path:           "/v1/userreport/999999",
			body:           reqBody,
			expectedStatus: http.StatusForbidden,
			expectedBody: `{
				"title": "Forbidden",
				"status": 403,
				"detail": "You are banned."
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
					IsBanned:    true,
				})
				require.NoError(t, err)
			},
		},
		{
			name:           "UNAPPROVED_REPORT_ALREADY_EXISTS",
			path:           "/v1/userreport/999999",
			body:           reqBody,
			expectedStatus: http.StatusForbidden,
			expectedBody: `{
				"title": "Forbidden",
				"status": 403,
				"detail": "A report from you that is waiting for approval already exists"
			}`,
			setup: func(t *testing.T) {
				err := dal.SteamUser().Insert(context.Background(), &models.SteamUser{
					SteamID:     76561197997352479,
					PersonaName: "TestUser",
				})
				require.NoError(t, err)
				_, err = dal.UserReport().Insert(context.Background(), &models.UserReport{
					UserSteamID:             new(uint64(76561197997352479)),
					AppID:                   999999,
					SteamInputDBRatingTotal: 1,
				})
				require.NoError(t, err)
			},
		},
		{
			name: "MISSING_RATING",
			path: "/v1/userreport/999999",
			body: `{
				"general": {
					"used_controllers": ["controller_xboxone"]
				},
				"controller_support_mods": []
			}`,
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name:           "SUCCESS",
			path:           "/v1/userreport/999999",
			body:           reqBody,
			expectedStatus: http.StatusOK,
			expectedBody: `{
				"id": "00000000-0000-0000-0000-000000000001",
				"created_at": "2026-01-02T03:04:05Z",
				"steam_user_id": "76561197997352479",
				"state": "pending",
				"app_id": 999999,
				"rating": {
					"steaminputdb_rating_total": 4,
					"controller_support_rating": 3
				},
				"general": {
					"used_controllers": ["controller_xboxone", "controller_generic"],
					"unlisted_controller_name": "8BitDo",
					"operating_system": "linux",
					"remapper_used": true,
					"remapper_name": "reWASD",
					"custom_firmware_dongle_used": false
				},
				"glyphs": {
					"autodetect": true,
					"manual_select": false,
					"notes": "glyph notes",
					"controllers": [
						{
							"controller_type": "controller_ps5",
							"selected": true,
							"notes": "ps5"
						},
						{
							"controller_type": "controller_xboxone",
							"selected": false
						}
					]
				},
				"mixed_input": {
					"type": 2,
					"glyph_flicker": false,
					"notes": "mixed notes",
					"rating": 4
				},
				"hw_features": {
					"notes": "hw notes",
					"features": [
						{
							"feature": 2,
							"controller_family": 0,
							"selected": true,
							"notes": "rumble"
						}
					]
				},
				"steaminputapi_support": {
					"type": 3,
					"camera_support_type": 3,
					"pixels_per_360": "1234",
					"tags": [
						{
							"tag": 2,
							"selected": true
						}
					],
					"glyphs": [
						{
							"type": 1,
							"selected": true
						}
					],
					"rating": 4,
					"notes": "siapi notes"
				},
				"controller_support_mods": [
					{
						"url": "https://example.com/a",
						"name": "Mod A"
					}
				],
				"general_notes": "general notes"
			}`,
		},
		{
			name: "SUCCESS_MINIMAL",
			path: "/v1/userreport/999999",
			body: `{
				"rating": {
					"steaminputdb_rating_total": 2
				},
				"general": {
					"used_controllers": ["controller_ps5"]
				},
				"controller_support_mods": []
			}`,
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
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var api humatest.TestAPI
			var err error
			api, dal, err = sidbtest.MockAPI(t)
			require.NoError(t, err)
			err = dal.AppInfo().Insert(context.Background(), &models.AppInfo{
				AppID: 999999,
				Name:  "Test App",
			})
			require.NoError(t, err)
			err = dal.DB().Callback().Create().Before("gorm:create").Register("test:fixed_report_ids", func(db *gorm.DB) {
				if report, ok := db.Statement.Dest.(*models.UserReport); ok {
					report.ID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
					report.CreatedAt = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
				}
			})
			require.NoError(t, err)
			userreport.RegisterRoutes(api, dal, memcache.New(time.Hour, 100), memcache.New(time.Hour, 100))

			if tc.setup != nil {
				tc.setup(t)
			}

			resp := api.Post(tc.path+tc.query, cookieHeader, strings.NewReader(tc.body))

			assert.Equal(t, tc.expectedStatus, resp.Code, "body: %s", resp.Body.String())
			if tc.expectedBody != "" {
				assert.JSONEq(t, tc.expectedBody, resp.Body.String())
			}
		})
	}
}
