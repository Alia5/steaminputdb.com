package appinfo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Alia5/steaminputdb.com/api/ctx"
	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/api/search/games"
	"github.com/Alia5/steaminputdb.com/api/steam/auth"
	"github.com/Alia5/steaminputdb.com/db"
	appinfodal "github.com/Alia5/steaminputdb.com/db/dal/appinfo"
	"github.com/Alia5/steaminputdb.com/humaunion"
	"github.com/Alia5/steaminputdb.com/steam/client"
	"github.com/Alia5/steaminputdb.com/steamapi"
	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

type AppInfoResponse struct {
	Body AppInfoResponseBody
}

type AppInfoRequest struct {
	AppID             uint32 `path:"app_id" required:"true"`
	Raw               bool   `query:"raw" default:"false"`
	ControllerSupport bool   `query:"controller_support" default:"false"`
	OfficialConfigs   bool   `query:"official_configs" default:"false"`
	ForceRefresh      bool   `query:"force_refresh" default:"false"`
	SteamInputDBInfo  bool   `query:"steaminputdb_info" default:"false"`
}

type AppInfoResponseBody = humaunion.FieldsToOneOf[AppInfoResponseUnion]

type AppInfoResponseUnion struct {
	AppInfoItem *AppInfoItem
	Raw         *steamapi.CStoreBrowse_GetItems_Response
}

func registerGetAppInfo(a huma.API, dal db.DAL, sc client.Client, useMemCache bool, cache *memcache.Cache) {
	huma.Register(
		a,
		huma.Operation{
			Method:      http.MethodGet,
			Path:        "/v1/steam/appinfo/{app_id}",
			Tags:        []string{"steam", "games", "controller support"},
			Summary:     "Get Steam app and steaminputdb controller support infos",
			Description: "Retrieve app information from Steam Store for a given app ID, additionally and optionally include steaminputdb controller support info",
			Errors: []int{
				http.StatusBadGateway,
				http.StatusNotFound,
				http.StatusForbidden,
			},
			Middlewares: huma.Middlewares{
				auth.ExtractSteamInfoMiddleware,
			},
		},
		func(c context.Context, req *AppInfoRequest) (*AppInfoResponse, error) {

			rawAllowed, err := isAllowedRawInfo(c, dal, req)
			if err != nil {
				return nil, err
			}

			if req.Raw && !rawAllowed {
				return nil, huma.Error403Forbidden("")
			}

			cacheKey := fmt.Sprint(req.AppID)

			if useMemCache && !req.Raw && !req.ForceRefresh {
				cached, ok := memcache.Get[*AppInfoItem](cache, cacheKey)
				if ok {
					slog.Debug("returning cached app info", "app_id", req.AppID)
					data, err := json.Marshal(cached)
					if err != nil {
						return nil, err
					}
					var res AppInfoItem
					if err := json.Unmarshal(data, &res); err != nil {
						return nil, err
					}
					if !req.ControllerSupport {
						res.ControllerSupport = nil
					}
					if !req.OfficialConfigs {
						res.OfficialConfigs = nil
					}
					if !req.SteamInputDBInfo {
						res.SteamInputDBInfo = nil
					}
					respBody := AppInfoResponseBody{}
					respBody.Value.AppInfoItem = &res
					return &AppInfoResponse{Body: respBody}, nil
				}
			}

			dbInfo, dbErr := dal.AppInfo().Get(c, req.AppID, appinfodal.AppInfoInclude{
				ControllerSupport: true,
				Assets:            true,
				Links:             true,
				Creators:          true,
				OfficialConfigs:   true,
				SteamInputDBInfo:  true,
			})
			if dbErr != nil && !errors.Is(dbErr, gorm.ErrRecordNotFound) {
				return nil, huma.Error502BadGateway("database error", dbErr)
			}

			if dbErr == nil && !req.ForceRefresh && time.Since(dbInfo.UpdatedAt) < dbMaxAge {
				wrapper := mapModelToResponse(dbInfo)
				if useMemCache {
					cache.Store(cacheKey, wrapper)
				}
				res := *wrapper
				if !req.ControllerSupport {
					res.ControllerSupport = nil
				}
				if !req.OfficialConfigs {
					res.OfficialConfigs = nil
				}
				if !req.SteamInputDBInfo {
					res.SteamInputDBInfo = nil
				}
				respBody := AppInfoResponseBody{}
				respBody.Value.AppInfoItem = &res
				return &AppInfoResponse{Body: respBody}, nil
			}

			storeItem, err := fetchFromSteamAPI(c, req)
			if err != nil {
				return nil, err
			}

			if storeItem.Raw == nil {
				return nil, huma.Error404NotFound("item not found")
			}

			if req.Raw {
				respBody := AppInfoResponseBody{}
				respBody.Value.Raw = storeItem.Raw
				return &AppInfoResponse{
					Body: respBody,
				}, nil
			}

			if len(storeItem.Raw.StoreItems) == 0 {
				return nil, huma.Error404NotFound("item not found")
			}

			appInfo := games.MapStoreItemToModel(storeItem.SteamStoreItem)
			// handle special configs
			if storeItem.SteamStoreItem.GetSuccess() != 1 {
				appInfo.AppID = req.AppID
				appInfo.StoreURLPath = ""
			}
			if specialAppName, ok := specialAppNames[req.AppID]; ok {
				appInfo.Name = specialAppName
			}
			picsInfo, err := fetchFromSteamClient(c, sc, req.AppID)
			if err != nil {
				if strings.Contains(err.Error(), "no PICS info") {
					return nil, huma.Error404NotFound("item not found")
				}
				slog.Error("steam client fetch failed", "error", err)
				return nil, huma.Error502BadGateway("steam client error", err)
			}
			enrichModelFromPICS(appInfo, picsInfo)

			if dbErr != nil {
				if err := dal.AppInfo().Insert(c, appInfo); err != nil {
					slog.Error("db insert failed", "error", err)
					return nil, err
				}
			} else {
				if err := dal.AppInfo().UpdateBaseInfo(c, appInfo); err != nil {
					slog.Error("db update failed", "error", err)
					return nil, err
				}
				appInfo.SteamInputDBRatingTotal = dbInfo.SteamInputDBRatingTotal
				appInfo.ControllerSupportRating = dbInfo.ControllerSupportRating
				appInfo.ControllerSupportNotes = dbInfo.ControllerSupportNotes
				appInfo.MixedInputInfo = dbInfo.MixedInputInfo
				appInfo.SteamInputAPISupport = dbInfo.SteamInputAPISupport
				appInfo.HWFeatures = dbInfo.HWFeatures
				appInfo.HWFeatureNotes = dbInfo.HWFeatureNotes
				appInfo.Glyphs = dbInfo.Glyphs
			}

			record := &appinfodal.AppInfoRecord{AppInfo: *appInfo}
			if dbErr == nil {
				record.ApprovedUserReportCount = dbInfo.ApprovedUserReportCount
			}
			infoItem := mapModelToResponse(record)

			if useMemCache {
				cache.Store(cacheKey, infoItem)
			}
			res := *infoItem
			if !req.ControllerSupport {
				res.ControllerSupport = nil
			}
			if !req.OfficialConfigs {
				res.OfficialConfigs = nil
			}
			if !req.SteamInputDBInfo {
				res.SteamInputDBInfo = nil
			}
			respBody := AppInfoResponseBody{}
			respBody.Value.AppInfoItem = &res
			return &AppInfoResponse{Body: respBody}, nil
		},
	)
}

type StoreAPIResult struct {
	SteamStoreItem *steamapi.StoreItem
	Raw            *steamapi.CStoreBrowse_GetItems_Response
}

func fetchFromSteamAPI(c context.Context, req *AppInfoRequest) (*StoreAPIResult, error) {
	resp, err := steamapi.DefaultClient.GetItems(c, &steamapi.CStoreBrowse_GetItems_Request{
		Ids: []*steamapi.StoreItemID{
			{
				Appid: &req.AppID,
			},
		},
		Context: &steamapi.StoreBrowseContext{
			Language:    new("english"),
			CountryCode: new("US"),
		},
		DataRequest: &steamapi.StoreBrowseItemDataRequest{
			IncludeAssets:    new(true),
			IncludeBasicInfo: new(true),
			IncludeLinks:     new(true),
			IncludeRatings:   new(true),
			IncludePlatforms: new(true),
			IncludeRelease:   new(true),
		},
	})
	if err != nil {
		if errors.Is(err, steamapi.ErrRequest) {
			if strings.Contains(err.Error(), "HTTP error 404") {
				return nil, huma.Error404NotFound("app not found", err)
			}
			return nil, huma.Error502BadGateway("failed to get steam app info", err)
		}
		return nil, err
	}
	result := &StoreAPIResult{Raw: resp}
	if len(resp.StoreItems) > 0 {
		result.SteamStoreItem = resp.StoreItems[0]
	}
	return result, nil
}

func isAllowedRawInfo(c context.Context, dal db.DAL, req *AppInfoRequest) (bool, error) {
	rawAllowed := os.Getenv("DEV") == "1"
	if !rawAllowed && (req.Raw || req.ForceRefresh) {
		steamID, ok := c.Value(ctx.KeySteamID).(string)
		if !ok || steamID == "" {
			return false, huma.Error403Forbidden("authentication error")
		}

		steamID64, err := strconv.ParseUint(steamID, 10, 64)
		if err != nil {
			return false, huma.Error403Forbidden("invalid steam ID")
		}

		userInfo, err := dal.SteamUser().Get(c, steamID64)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return false, huma.Error403Forbidden("user not found")
			}
			return false, huma.Error502BadGateway("database error", err)
		}
		if !userInfo.IsAdmin {
			return false, huma.Error403Forbidden("insufficient permissions")
		}
		rawAllowed = true
	}
	return rawAllowed, nil
}
