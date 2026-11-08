package userreport

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/Alia5/steaminputdb.com/api/steam/auth"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/Alia5/steaminputdb.com/db/dal/appinfo"
	"github.com/Alia5/steaminputdb.com/db/dal/userreport"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/Alia5/steaminputdb.com/steam/steamtypes"
	"github.com/danielgtaylor/huma/v2"
)

type SubmitUserReportRequest struct {
	AppID uint32 `path:"app_id" required:"true"`
	Body  CreateUserReport
}

type CreateUserReport struct {
	UserReport
	ID uuid.UUID `json:"id,omitempty,omitzero" readonly:"true" nullable:"false" format:"uuid"`
}
type UserReport struct {
	ID                    uuid.UUID               `json:"id" required:"true" readonly:"true" nullable:"false" format:"uuid"`
	CreatedAt             *time.Time              `json:"created_at,omitempty,omitzero" readonly:"true" nullable:"false" format:"date-time"`
	SteamUserId           *string                 `json:"steam_user_id,omitempty,omitzero" readonly:"true" nullable:"true"` // nolint
	State                 models.UserReportState  `json:"state" required:"false" readonly:"true" enum:"pending,approved,denied"`
	AppID                 uint32                  `json:"app_id" required:"false" readonly:"true" nullable:"false"`
	General               UserReportGeneralInfo   `json:"general"`
	Glyphs                *UserReportGlyphs       `json:"glyphs,omitempty,omitzero"`
	MixedInput            *UserReportMixedInput   `json:"mixed_input,omitempty,omitzero"`
	HWFeatures            *UserReportHWFeatures   `json:"hw_features,omitempty,omitzero"`
	SteamInputAPISupport  *UserReportSIAPISupport `json:"steaminputapi_support,omitempty,omitzero"`
	ControllerSupportMods []UserReportMod         `json:"controller_support_mods,omitempty,omitzero"`
	Rating                UserReportRating        `json:"rating"`
	GeneralNotes          *string                 `json:"general_notes,omitempty,omitzero"`
}

type UserReportGeneralInfo struct {
	UsedControllers          []steamtypes.ControllerType `json:"used_controllers,omitempty,omitzero"`
	UnlistedControllerName   *string                     `json:"unlisted_controller_name,omitempty,omitzero"`
	OperatingSystem          *string                     `json:"operating_system,omitempty,omitzero" enum:"windows,linux"`
	RemapperUsed             *bool                       `json:"remapper_used,omitempty,omitzero"`
	RemapperName             *string                     `json:"remapper_name,omitempty,omitzero"`
	CustomFirmwareDongleUsed *bool                       `json:"custom_firmware_dongle_used,omitempty,omitzero"`
	CustomFirmwareDongleName *string                     `json:"custom_firmware_dongle_name,omitempty,omitzero"`
}

type UserReportHWFeatures struct {
	Features []UserReportHWFeature `json:"features,omitempty,omitzero"`
	Notes    *string               `json:"notes,omitempty,omitzero"`
}

type UserReportHWFeature struct {
	Feature          models.HWFeature               `json:"feature"`
	ControllerFamily models.HWFeatureControllerType `json:"controller_family"`
	Selected         bool                           `json:"selected"`
	Notes            *string                        `json:"notes,omitempty,omitzero"`
}

type UserReportGlyphs struct {
	AutoDetect   *bool                       `json:"autodetect,omitempty,omitzero"`
	ManualSelect *bool                       `json:"manual_select,omitempty,omitzero"`
	Notes        *string                     `json:"notes,omitempty,omitzero"`
	Controllers  []UserReportGlyphController `json:"controllers,omitempty,omitzero"`
}

type UserReportGlyphController struct {
	ControllerType steamtypes.ControllerType `json:"controller_type"`
	Selected       bool                      `json:"selected"`
	Notes          *string                   `json:"notes,omitempty,omitzero"`
}

type UserReportMixedInput struct {
	Type         *models.MixedInputSupportType  `json:"type,omitempty,omitzero"`
	GlyphFlicker *bool                          `json:"glyph_flicker,omitempty,omitzero"`
	Notes        *string                        `json:"notes,omitempty,omitzero"`
	Rating       models.ControllerSupportRating `json:"rating,omitempty,omitzero"`
}

type UserReportSIAPISupport struct {
	Type              *models.SteamInputType          `json:"type,omitempty,omitzero"`
	CameraSupportType *models.SteamInputCameraSupport `json:"camera_support_type,omitempty,omitzero"`
	PixelsPer360      *string                         `json:"pixels_per_360,omitempty,omitzero"`
	CameraNotes       *string                         `json:"camera_notes,omitempty,omitzero"`
	Tags              []UserReportSIAPITag            `json:"tags,omitempty,omitzero"`
	Glyphs            []UserReportSIAPIGlyph          `json:"glyphs,omitempty,omitzero"`
	Rating            models.ControllerSupportRating  `json:"rating,omitempty,omitzero"`
	Notes             *string                         `json:"notes,omitempty,omitzero"`
}

type UserReportSIAPITag struct {
	Tag      models.SteamInputAPISupportType `json:"tag"`
	Selected bool                            `json:"selected"`
}

type UserReportSIAPIGlyph struct {
	Type     models.AppGlyphTagType `json:"type"`
	Selected bool                   `json:"selected"`
}

type UserReportMod struct {
	URL  string  `json:"url" format:"url"`
	Name *string `json:"name,omitempty,omitzero"`
}

type UserReportRating struct {
	SteamInputDBRatingTotal models.ControllerSupportRating `json:"steaminputdb_rating_total" required:"true"`
	ControllerSupportRating models.ControllerSupportRating `json:"controller_support_rating,omitempty,omitzero"`
}

type SubmitUserReportResponse struct {
	Body *UserReport
}

func SubmitUserReport(a huma.API, dal db.DAL) {
	huma.Register(a, huma.Operation{
		Method:      http.MethodPost,
		Path:        "/v1/userreport/{app_id}",
		Tags:        []string{"userreport", "games", "controller support"},
		Summary:     "Submit a user report for controller-, mixed-input- and SIAPI support",
		Description: `Submit a detailed user report for a game`,
		Errors: []int{
			http.StatusForbidden,
			http.StatusUnprocessableEntity,
			http.StatusUnauthorized,
			http.StatusNotFound,
		},
		Middlewares: huma.Middlewares{
			auth.ForceAuthMiddleware(a),
		},
	}, func(ctx context.Context, req *SubmitUserReportRequest) (*SubmitUserReportResponse, error) {
		steamID, err := auth.SteamIdFromContext(ctx)
		if err != nil {
			return nil, err
		}
		playerInfo, ok := auth.PlayerInfoFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("missing user info")
		}

		steamUser, err := dal.SteamUser().Get(ctx, steamID)
		if steamUser == nil || err != nil {
			steamUser = &models.SteamUser{
				SteamID:     steamID,
				PersonaName: playerInfo.PersonaName,
			}
			err = dal.SteamUser().Insert(ctx, steamUser)
			if err != nil {
				return nil, err
			}
		}
		if steamUser.IsBanned {
			return nil, huma.Error403Forbidden("You are banned.")
		}
		appInfo, err := dal.AppInfo().Get(ctx, req.AppID, appinfo.AppInfoInclude{})
		if err != nil || appInfo == nil {
			return nil, huma.Error404NotFound("app not found")
		}

		pendingReports, _ := dal.UserReport().Search(ctx, userreport.UserReportSearch{
			SteamID: &steamID,
			AppID:   &req.AppID,
			States:  []models.UserReportState{models.UserReportStatePending},
			Limit:   1,
		})
		if pendingReports != nil && len(pendingReports.Items) > 0 {
			return nil, huma.Error403Forbidden("A report from you that is waiting for approval already exists")
		}

		report := reqToDbReport(steamID, req)
		report, err = dal.UserReport().Insert(ctx, report)
		if err != nil {
			return nil, err
		}

		responseReport := dbToResponse(report)

		return &SubmitUserReportResponse{
			Body: responseReport,
		}, nil
	})
}
