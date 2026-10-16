package sixdownloads_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Alia5/steaminputdb.com/api/sixdownloads"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/models"
	sidbtest "github.com/Alia5/steaminputdb.com/testing"
	"github.com/stretchr/testify/assert"
)

type testCase struct {
	name             string
	setupMock        func(dal db.DAL) error
	expectedResponse string
	expectedStatus   int
}

func TestGetList(t *testing.T) {
	testCases := []testCase{
		{
			name: "SUCCESS",
			setupMock: func(dal db.DAL) error {
				mockStats := []models.SixDownloadStats{}
				for i := range 10 {
					mockStats = append(mockStats, models.SixDownloadStats{
						AssetName: fmt.Sprintf("asset%d", i),
						Downloads: int64(i * i),
					})
				}
				return dal.DB().Model(&mockStats).Create(&mockStats).Error
			},
			expectedResponse: `{
				"asset0": 0,
				"asset1": 1,
				"asset2": 4,
				"asset3": 9,
				"asset4": 16,
				"asset5": 25,
				"asset6": 36,
				"asset7": 49,
				"asset8": 64,
				"asset9": 81
			}`,
			expectedStatus: http.StatusOK,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			api, dal, err := sidbtest.MockAPI(t)
			assert.NoError(t, err)

			if tc.setupMock != nil {
				err := tc.setupMock(dal)
				assert.NoError(t, err)
			}

			sixdownloads.RegisterRoutes(api, dal)

			resp := api.Get("/v1/private/sixdownloads")
			assert.Equal(t, tc.expectedStatus, resp.Code)
			if tc.expectedResponse != "" {
				assert.JSONEq(t, tc.expectedResponse, resp.Body.String())
			}
		})
	}
}
func TestGetItem(t *testing.T) {

	testCases := []testCase{
		{
			name: "SUCCESS",
			setupMock: func(dal db.DAL) error {
				mockStats := []models.SixDownloadStats{}
				mockStats = append(mockStats, models.SixDownloadStats{
					AssetName: "some-asset-name",
					Downloads: 42,
				})
				return dal.DB().Model(&mockStats).Create(&mockStats).Error
			},
			expectedResponse: `{
				"some-asset-name": 42
			}`,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "404",
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			api, dal, err := sidbtest.MockAPI(t)
			assert.NoError(t, err)

			if tc.setupMock != nil {
				err := tc.setupMock(dal)
				assert.NoError(t, err)
			}

			sixdownloads.RegisterRoutes(api, dal)

			resp := api.Get("/v1/private/sixdownloads/some-asset-name")
			assert.Equal(t, tc.expectedStatus, resp.Code)
			if tc.expectedResponse != "" {
				assert.JSONEq(t, tc.expectedResponse, resp.Body.String())
			}
		})
	}
}

func TestIncrementCount(t *testing.T) {
	type tcase struct {
		testCase
		postAssertFunc func(dal db.DAL)
	}

	testCases := []tcase{
		{
			name:           "SUCCESS_CreatesItem",
			expectedStatus: http.StatusNoContent,
			postAssertFunc: func(dal db.DAL) {
				stat, err := dal.SixDownloadStats().Get(t.Context(), "some-asset-name")
				assert.NoError(t, err)
				assert.Equal(t, int64(1), stat.Downloads)
			},
		},
		{
			name: "SUCCESS_IncsExisting",
			setupMock: func(dal db.DAL) error {
				mockStats := []models.SixDownloadStats{}
				mockStats = append(mockStats, models.SixDownloadStats{
					AssetName: "some-asset-name",
					Downloads: 20,
				})
				return dal.DB().Model(&mockStats).Create(&mockStats).Error
			},
			expectedStatus: http.StatusNoContent,
			postAssertFunc: func(dal db.DAL) {
				stat, err := dal.SixDownloadStats().Get(t.Context(), "some-asset-name")
				assert.NoError(t, err)
				assert.Equal(t, int64(21), stat.Downloads)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			api, dal, err := sidbtest.MockAPI(t)
			assert.NoError(t, err)

			if tc.setupMock != nil {
				err := tc.setupMock(dal)
				assert.NoError(t, err)
			}

			sixdownloads.RegisterRoutes(api, dal)

			resp := api.Post("/v1/private/sixdownloads/some-asset-name")
			assert.Equal(t, tc.expectedStatus, resp.Code)
			if tc.expectedResponse != "" {
				assert.JSONEq(t, tc.expectedResponse, resp.Body.String())
			}
			if tc.postAssertFunc != nil {
				tc.postAssertFunc(dal)
			}
		})
	}
}
