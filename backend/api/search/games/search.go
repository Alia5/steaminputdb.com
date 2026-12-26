package games

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/dal/appinfo"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/Alia5/steaminputdb.com/steamapi"
	"github.com/danielgtaylor/huma/v2"
)

const specialAppType = ""

func RegisterRoutes(a huma.API, dal db.DAL) {
	huma.Register(
		a,
		huma.Operation{
			Method:  http.MethodPost,
			Path:    "/v1/search/games",
			Tags:    []string{"search", "games", "controller support"},
			Summary: "Search Steam games",
			Description: `Search for games that are available on Steam  
Supports filtering by SteamInputDB controller support info

Without ` + "`steaminputdb_info`" + `-filters, requests bypass SteamInputDBs own database and pagination is disabled.
			`,
			Errors: []int{
				http.StatusUnprocessableEntity,
				http.StatusForbidden,
				http.StatusUnauthorized,
			},
		},
		func(ctx context.Context, req *SearchAppsRequest) (*SearchAppsResponse, error) {
			return Handler(ctx, dal, req)
		},
	)
}

func Handler(ctx context.Context, dal db.DAL, req *SearchAppsRequest) (*SearchAppsResponse, error) {

	if req.Body.Order != nil && req.Body.Order.By == AppOrderByControllerSupportRating {
		filter := req.Body.Filter.SteamInputDB
		noFilter := filter == nil || *filter == (SteamInputDBInfoFilter{})
		if noFilter && strings.TrimSpace(req.Body.QueryText) == "" {
			req.Body.Filter.SteamInputDB = &SteamInputDBInfoFilter{
				IsSteamInputDbEnhanced: new(true),
			}
		}
	}

	if req.Body.Filter.SteamInputDB != nil {
		return searchLocalDB(ctx, dal, req)
	}

	return searchSteamStoreEnhanced(ctx, dal, req)
}

func searchLocalDB(ctx context.Context, dal db.DAL, req *SearchAppsRequest) (*SearchAppsResponse, error) {
	page := max(req.Body.Page, 1)
	offset := int(req.Body.Limit * (page - 1))

	search := appinfo.AppInfoSearch{
		SearchTerm: req.Body.QueryText,
		Limit:      int(req.Body.Limit),
		Offset:     &offset,
		Include: appinfo.AppInfoInclude{
			Assets:           req.Body.Include.Assets,
			Links:            req.Body.Include.Links,
			Creators:         req.Body.Include.Info,
			SteamInputDBInfo: req.Body.Include.SteamInputDBInfo,
		},
	}

	steamAppTypes := []string{}
	if req.Body.Filter.SteamType.IncludeGames == nil || *req.Body.Filter.SteamType.IncludeGames {
		steamAppTypes = append(steamAppTypes, "game")
	}
	if req.Body.Filter.SteamType.IncludeDemos != nil && *req.Body.Filter.SteamType.IncludeDemos {
		steamAppTypes = append(steamAppTypes, "demo")
	}
	if req.Body.Filter.SteamType.IncludeMods != nil && *req.Body.Filter.SteamType.IncludeMods {
		steamAppTypes = append(steamAppTypes, "mod")
	}
	if req.Body.Filter.SteamType.includesAllTypes() {
		steamAppTypes = append(steamAppTypes, specialAppType)
	}

	filter := req.Body.Filter.SteamInputDB
	search.AppInfo = &appinfo.AppInfoFilter{
		SteamAppTypes:        steamAppTypes,
		SteamInputDbEnhanced: filter.IsSteamInputDbEnhanced,
	}
	if filter.ControllerSupport != nil {
		search.AppInfo.ControllerSupportRating = &filter.ControllerSupport.Rating
		search.AppInfo.ControllerSupportRatingOrBetter = filter.ControllerSupport.OrBetter
	}

	if filter.MixedInput != nil {
		search.MixedInputInfo = &appinfo.AppMixedInputInfoFilter{
			MixedInputSupport:         filter.MixedInput.Type,
			MixedInputSupportOrBetter: filter.MixedInput.OrBetter,
			MixedInputGlyphFlicker:    filter.MixedInput.GlyphFlicker,
		}
	}

	if filter.ControllerMod != nil {
		if search.MixedInputInfo == nil {
			search.MixedInputInfo = &appinfo.AppMixedInputInfoFilter{}
		}
		search.MixedInputInfo.HasMixedInputModLinks = filter.ControllerMod.HasMods
	}

	if filter.GlyphInfo != nil {
		search.Glyphs = &appinfo.AppGlyphsFilter{
			AutoGlyphDetect:       filter.GlyphInfo.AutoDetect,
			ManualGlyphSelect:     filter.GlyphInfo.ManualSelect,
			GlyphCtrlSupportTypes: filter.GlyphInfo.Controllers,
		}
	}

	if filter.SteamInputAPISupport != nil {
		search.SteamInputAPISupport = &appinfo.AppSteamInputAPISupportFilter{
			SIAPIType:              filter.SteamInputAPISupport.Type,
			SIAPICameraSupport:     filter.SteamInputAPISupport.CameraSupportType,
			SIAPIPixelsPer360Known: filter.SteamInputAPISupport.PixelsPer360Known,
			SIAPISupportTypes:      filter.SteamInputAPISupport.SupportTags,
		}
		if search.Glyphs == nil {
			search.Glyphs = &appinfo.AppGlyphsFilter{}
		}
		search.Glyphs.GlyphTags = filter.SteamInputAPISupport.SteamInputAPIGlyphs
	}

	if filter.HardwareFeatures != nil {
		for _, feature := range filter.HardwareFeatures.Features {
			search.HWFeatures = append(search.HWFeatures, appinfo.AppHWFeaturesFilter{
				HWFeature:               feature.Feature,
				HWFeatureControllerType: feature.ControllerFamily,
			})
		}
	}

	if req.Body.Order != nil {
		search.Order = &appinfo.AppOrder{
			Direction: appinfo.OrderDirection(req.Body.Order.Direction),
		}
		switch req.Body.Order.By {
		case AppOrderByName:
			search.Order.By = appinfo.AppOrderByName
		case AppOrderByControllerSupportRating:
			search.Order.By = appinfo.AppOrderByControllerSupportRating
		case AppOrderByUpdated:
			search.Order.By = appinfo.AppOrderByUpdatedAt
		case AppOrderBySteamInputDBInfoUpdated:
			search.Order.By = appinfo.AppOrderBySteamInputDBInfoUpdatedAt
		case AppOrderByReleaseDate:
			search.Order.By = appinfo.AppOrderBySteamReleaseDate
		}
	}

	result, err := dal.AppInfo().Find(ctx, search)
	if err != nil {
		return nil, err
	}

	items := make([]AppItem, len(result.Items))
	for i, appInfo := range result.Items {
		items[i].AppID = &appInfo.AppID
		items[i].Name = &appInfo.Name
		items[i].StoreURLPath = &appInfo.StoreURLPath
		items[i].Type = appInfo.Type
		items[i].Platforms = AppsPlatforms{
			Windows:      appInfo.Platforms.Windows,
			SteamOSLinux: appInfo.Platforms.SteamOSLinux,
			Mac:          appInfo.Platforms.Mac,
		}

		if appInfo.Release.SteamReleaseDate != nil {
			items[i].Release.SteamReleaseDate = *appInfo.Release.SteamReleaseDate
		}
		if appInfo.Release.OriginalReleaseDate != nil {
			items[i].Release.OriginalReleaseDate = *appInfo.Release.OriginalReleaseDate
		}

		if appInfo.Assets != nil {
			items[i].Assets = &steamapi.StoreItem_Assets{
				AssetUrlFormat:     appInfo.Assets.AssetURLFormat,
				MainCapsule:        appInfo.Assets.MainCapsule,
				SmallCapsule:       appInfo.Assets.SmallCapsule,
				Header:             appInfo.Assets.Header,
				PackageHeader:      appInfo.Assets.PackageHeader,
				PageBackground:     appInfo.Assets.PageBackground,
				HeroCapsule:        appInfo.Assets.HeroCapsule,
				HeroCapsule_2X:     appInfo.Assets.HeroCapsule2X,
				LibraryCapsule:     appInfo.Assets.LibraryCapsule,
				LibraryCapsule_2X:  appInfo.Assets.LibraryCapsule2X,
				LibraryHero:        appInfo.Assets.LibraryHero,
				LibraryHero_2X:     appInfo.Assets.LibraryHero2X,
				CommunityIcon:      appInfo.Assets.CommunityIcon,
				ClanAvatar:         appInfo.Assets.ClanAvatar,
				PageBackgroundPath: appInfo.Assets.PageBackgroundPath,
				RawPageBackground:  appInfo.Assets.RawPageBackground,
			}
		}

		if len(appInfo.Links) > 0 {
			items[i].Links = &[]string{}
			for _, link := range appInfo.Links {
				*items[i].Links = append(*items[i].Links, link.URL)
			}
		}

		if appInfo.ShortDescription != nil || len(appInfo.CreatorLinks) > 0 {
			items[i].BasicInfo = &steamapi.StoreItem_BasicInfo{
				ShortDescription: appInfo.ShortDescription,
			}
			for _, creatorLink := range appInfo.CreatorLinks {
				if creatorLink.AppCreator == nil {
					continue
				}
				link := &steamapi.StoreItem_BasicInfo_CreatorHomeLink{
					Name: &creatorLink.AppCreator.Name,
				}
				if creatorLink.AppCreator.CreatorClanAccountID != 0 {
					link.CreatorClanAccountId = &creatorLink.AppCreator.CreatorClanAccountID
				}
				switch creatorLink.RoleID {
				case models.AppCreatorRoleIDPublisher:
					items[i].BasicInfo.Publishers = append(items[i].BasicInfo.Publishers, link)
				case models.AppCreatorRoleIDDeveloper:
					items[i].BasicInfo.Developers = append(items[i].BasicInfo.Developers, link)
				case models.AppCreatorRoleIDFranchise:
					items[i].BasicInfo.Franchises = append(items[i].BasicInfo.Franchises, link)
				}
			}
		}

		if req.Body.Include.SteamInputDBInfo {
			items[i].SteamInputDBInfo = MapSteamInputDBInfo(&appInfo)
		}
	}

	respBody := ResponseBody{}
	respBody.Value.Apps = &AppsResponse{
		Total: result.Total,
		Items: items,
	}
	return &SearchAppsResponse{
		Body: respBody,
	}, nil
}

func searchSteamStoreEnhanced(ctx context.Context, dal db.DAL, req *SearchAppsRequest) (*SearchAppsResponse, error) {

	query := &steamapi.CStoreQuery_SearchSuggestions_Request{
		SearchTerm: &req.Body.QueryText,
		MaxResults: &req.Body.Limit,
		Context: &steamapi.StoreBrowseContext{
			Language:    new("english"),
			CountryCode: new("US"),
		},
		Filters: &steamapi.CStoreQueryFilters{
			ReleasedOnly: new(true),
			TypeFilters: &steamapi.CStoreQueryFilters_TypeFilters{
				IncludeGames: req.Body.Filter.SteamType.IncludeGames,
				IncludeDemos: req.Body.Filter.SteamType.IncludeDemos,
				IncludeMods:  req.Body.Filter.SteamType.IncludeMods,
			},
		},
		DataRequest: &steamapi.StoreBrowseItemDataRequest{
			IncludeAssets:    &req.Body.Include.Assets,
			IncludeBasicInfo: &req.Body.Include.Info,
			IncludeLinks:     &req.Body.Include.Links,
			IncludeRatings:   &req.Body.Include.Ratings,
			IncludePlatforms: &req.Body.Include.Platforms,
			IncludeRelease:   &req.Body.Include.Release,
		},
	}
	slog.Debug("Querying Steam SearchStore API with",
		"query", query,
	)

	queryResp, err := steamapi.DefaultClient.SearchSuggestions(ctx, query)
	if err != nil {
		if errors.Is(err, steamapi.ErrRequest) {
			return nil, huma.Error502BadGateway("failed to get steam user info: %v", err)
		}
		return nil, err
	}

	if req.Body.Raw {
		respBody := ResponseBody{}
		respBody.Value.Raw = queryResp
		return &SearchAppsResponse{
			Body: respBody,
		}, nil
	}

	dbAppInfoMap := map[uint32]appinfo.AppInfoRecord{}
	if req.Body.Include.SteamInputDBInfo {
		appIds := make([]uint32, 0, len(queryResp.StoreItems))
		for _, storeItem := range queryResp.StoreItems {
			if storeItem.Appid == nil {
				continue
			}
			appIds = append(appIds, *storeItem.Appid)
		}

		dbAppInfos, err := dal.AppInfo().GetList(ctx, appIds, appinfo.AppInfoInclude{
			SteamInputDBInfo: true,
		})

		if err != nil {
			return nil, err
		}

		for _, info := range dbAppInfos {
			dbAppInfoMap[info.AppID] = info
		}
	}

	total := int64(queryResp.Metadata.GetTotalMatchingRecords())
	if req.Body.Filter.SteamType.includesAllTypes() && strings.TrimSpace(req.Body.QueryText) != "" {
		specialApps, err := dal.AppInfo().Find(ctx, appinfo.AppInfoSearch{
			SearchTerm: req.Body.QueryText,
			Limit:      int(req.Body.Limit),
			AppInfo: &appinfo.AppInfoFilter{
				SteamAppTypes: []string{specialAppType},
			},
			Include: appinfo.AppInfoInclude{
				SteamInputDBInfo: req.Body.Include.SteamInputDBInfo,
			},
		})
		if err != nil {
			return nil, err
		}
		for _, specialApp := range specialApps.Items {
			isStoreResult := slices.ContainsFunc(queryResp.StoreItems, func(storeItem *steamapi.StoreItem) bool {
				return storeItem.GetAppid() == specialApp.AppID
			})
			if isStoreResult {
				continue
			}
			queryResp.StoreItems = append(queryResp.StoreItems, &steamapi.StoreItem{
				Appid:        &specialApp.AppID,
				Name:         &specialApp.Name,
				StoreUrlPath: &specialApp.StoreURLPath,
			})
			if req.Body.Include.SteamInputDBInfo {
				dbAppInfoMap[specialApp.AppID] = specialApp
			}
			total++
		}
	}

	if req.Body.Order != nil && req.Body.Order.By != AppOrderByDefault {
		slices.SortStableFunc(
			queryResp.StoreItems,
			func(a, b *steamapi.StoreItem) int {
				r := 0
				switch req.Body.Order.By {
				case AppOrderByName:
					r = strings.Compare(strings.ToLower(a.GetName()), strings.ToLower(b.GetName()))
				case AppOrderByReleaseDate:
					r = cmp.Compare(
						a.GetRelease().GetSteamReleaseDate(),
						b.GetRelease().GetSteamReleaseDate(),
					)
				case AppOrderByControllerSupportRating:
					r = cmp.Compare(
						dbAppInfoMap[a.GetAppid()].SteamInputDBRatingTotal,
						dbAppInfoMap[b.GetAppid()].SteamInputDBRatingTotal,
					)
				}
				if req.Body.Order.Direction == OrderDesc {
					return -r
				}
				return r
			})
	}

	items := make([]AppItem, len(queryResp.StoreItems))
	for i, storeItem := range queryResp.StoreItems {
		items[i].AppID = storeItem.Appid
		items[i].Name = storeItem.Name
		items[i].StoreURLPath = storeItem.StoreUrlPath

		if storeItem.Type != nil {
			items[i].Type = TypeToString(storeItem.Type)
		}

		if storeItem.Links != nil {
			items[i].Links = &[]string{}
			for _, link := range storeItem.Links {
				if link == nil || link.Url == nil {
					continue
				}
				*items[i].Links = append(*items[i].Links, *link.Url)
			}
		}
		items[i].BasicInfo = storeItem.BasicInfo
		items[i].Assets = storeItem.Assets
		if storeItem.Platforms != nil {
			items[i].Platforms = AppsPlatforms{
				Windows:      storeItem.Platforms.Windows,
				SteamOSLinux: storeItem.Platforms.SteamosLinux,
				Mac:          storeItem.Platforms.Mac,
			}
		}

		if storeItem.Release != nil {
			items[i].Release = AppsRelease{}
			if storeItem.Release.SteamReleaseDate != nil {
				items[i].Release.SteamReleaseDate = time.Unix(int64(*storeItem.Release.SteamReleaseDate), 0)
			}
			if storeItem.Release.OriginalReleaseDate != nil && *storeItem.Release.OriginalReleaseDate != 0 {
				items[i].Release.OriginalReleaseDate = time.Unix(int64(*storeItem.Release.OriginalReleaseDate), 0)
			}
		}

		if storeItem.Appid != nil {
			if info, ok := dbAppInfoMap[*storeItem.Appid]; ok {
				items[i].SteamInputDBInfo = MapSteamInputDBInfo(&info)
			}
		}
	}

	respBody := ResponseBody{}
	respBody.Value.Apps = &AppsResponse{
		Total: total,
		Items: items,
	}
	return &SearchAppsResponse{
		Body: respBody,
	}, nil
}

func TypeToString(t *int32) string {
	if t == nil {
		return ""
	}
	switch *t {
	case 0:
		return "game"
	case 1:
		return "demo"
	case 2:
		return "mod"
	default:
		return "unknown"
	}
}
