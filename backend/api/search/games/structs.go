package games

import (
	"time"

	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/Alia5/steaminputdb.com/humaunion"
	"github.com/Alia5/steaminputdb.com/steam/steamtypes"
	"github.com/Alia5/steaminputdb.com/steamapi"
)

type AppsInclude struct {
	Assets           bool `json:"assets,omitempty,omitzero" default:"false" doc:"Include app assets in the response"`
	Info             bool `json:"info,omitempty,omitzero" default:"false" doc:"Include app information in the response"`
	Links            bool `json:"links,omitempty,omitzero" default:"false" doc:"Include app links in the response"`
	Ratings          bool `json:"ratings,omitempty,omitzero" default:"false" doc:"Include **Steam** store ratings in the response"`
	Platforms        bool `json:"platforms,omitempty,omitzero" default:"false" doc:"Include app platform information in the response"`
	Release          bool `json:"release,omitempty,omitzero" default:"false" doc:"Include app release information in the response"`
	SteamInputDBInfo bool `json:"steaminputdb_info,omitempty,omitzero" default:"false" doc:"Include Steam Input DB info"`
}

type SteamTypeIncludeFilter struct {
	IncludeGames *bool `json:"include_games,omitempty" default:"true" doc:"Include games in the search results"`
	IncludeDemos *bool `json:"include_demos,omitempty" default:"false" doc:"Include demos in the search results"`
	IncludeMods  *bool `json:"include_mods,omitempty" default:"false" doc:"Include mods in the search results"`
}

func (filter SteamTypeIncludeFilter) includesAllTypes() bool {
	includesGames := filter.IncludeGames == nil || *filter.IncludeGames
	includesDemos := filter.IncludeDemos != nil && *filter.IncludeDemos
	includesMods := filter.IncludeMods != nil && *filter.IncludeMods
	return includesGames && includesDemos && includesMods
}

type SteamInputDBInfoFilter struct {
	IsSteamInputDbEnhanced *bool                       `json:"is_steam_input_db_enhanced,omitzero,omitempty" nullable:"true"` // nolint
	ControllerSupport      *ControllerSupportFilter    `json:"controller_support,omitzero,omitempty"`
	MixedInput             *MixedInputFilter           `json:"mixed_input,omitzero,omitempty"`
	ControllerMod          *ControllerModFilter        `json:"controller_mod,omitzero,omitempty"`
	GlyphInfo              *GlyphInfoFilter            `json:"glyph_info,omitzero,omitempty"`
	SteamInputAPISupport   *SteamInputAPISupportFilter `json:"steam_input_api_support,omitzero,omitempty"`
	HardwareFeatures       *HardwareFeaturesFilter     `json:"hardware_features,omitzero,omitempty"`
}

type ControllerSupportFilter struct {
	Rating   models.ControllerSupportRating `json:"rating,omitzero,omitempty"`
	OrBetter bool                           `json:"or_better,omitzero,omitempty"`
}
type ControllerModFilter struct {
	HasMods *bool `json:"has_mods,omitempty,omitzero" nullable:"true"`
}
type MixedInputFilter struct {
	Type         *models.MixedInputSupportType `json:"type,omitzero,omitempty" nullable:"true"`
	OrBetter     bool                          `json:"or_better,omitzero,omitempty"`
	GlyphFlicker *bool                         `json:"glyph_flicker,omitempty,omitzero" nullable:"true"`
}

type GlyphInfoFilter struct {
	AutoDetect   *bool                      `json:"auto_detect,omitempty,omitzero" nullable:"true"`
	ManualSelect *bool                      `json:"manual_select,omitempty,omitzero" nullable:"true"`
	Controllers  steamtypes.ControllerTypes `json:"controllers,omitzero,omitempty"`
}

type SteamInputAPISupportFilter struct {
	Type                *models.SteamInputType           `json:"type,omitzero,omitempty" nullable:"true"`
	CameraSupportType   *models.SteamInputCameraSupport  `json:"camera_support_type,omitzero,omitempty" nullable:"true"`
	PixelsPer360Known   *bool                            `json:"pixels_per_360_known,omitzero,omitempty" nullable:"true"`
	SupportTags         models.SteamInputAPISupportTypes `json:"support_tags,omitzero,omitempty"`
	SteamInputAPIGlyphs models.AppGlyphTagTypes          `json:"steam_input_api_glyphs,omitzero,omitempty"`
}

type HardwareFeaturesFilter struct {
	Features []HardwareFeatureFilterItem `json:"features,omitzero,omitempty"`
}

type HardwareFeatureFilterItem struct {
	Feature          models.HWFeature                `json:"feature"`
	ControllerFamily *models.HWFeatureControllerType `json:"controller_family,omitempty,omitzero" nullable:"true"`
}

type AppFilter struct {
	SteamType    SteamTypeIncludeFilter  `json:"steam_type,omitzero,omitempty"`
	SteamInputDB *SteamInputDBInfoFilter `json:"steaminputdb_info,omitzero,omitempty"`
}

type AppOrderBy string

const (
	AppOrderByDefault                 AppOrderBy = "default"
	AppOrderByName                    AppOrderBy = "name"
	AppOrderByControllerSupportRating AppOrderBy = "controller_support_rating"
	AppOrderByUpdated                 AppOrderBy = "updated"
	AppOrderBySteamInputDBInfoUpdated AppOrderBy = "steaminputdb_info_updated"
	AppOrderByReleaseDate             AppOrderBy = "release_date"
)

type OrderDirection string

const (
	OrderAsc  OrderDirection = "asc"
	OrderDesc OrderDirection = "desc"
)

type AppOrder struct {
	By        AppOrderBy     `json:"by,omitempty,omitzero" default:"default" enum:"default,name,controller_support_rating,updated,steaminputdb_info_updated,release_date" doc:"Ignored for Steam Store results"`
	Direction OrderDirection `json:"direction,omitempty,omitzero" enum:"asc,desc"`
}

type AppsQueryBody struct {
	QueryText string      `json:"query_text" required:"true" maxLength:"100" doc:"The search query string"`
	Limit     uint32      `json:"limit,omitempty,omitzero" default:"5" maximum:"50" doc:"Maximum number of results to return"`
	Page      uint32      `json:"page,omitempty,omitzero" doc:"Page number for paginated results"`
	Filter    AppFilter   `json:"filter,omitzero"`
	Include   AppsInclude `json:"include,omitzero"`
	Raw       bool        `json:"raw,omitempty,omitzero" default:"false" doc:"Return raw Steam API response"`
	Order     *AppOrder   `json:"order,omitzero"`
}

type SearchAppsRequest struct {
	Body AppsQueryBody `additionalProperties:"false"`
}

type AppsResponse struct {
	Total int64     `json:"total" example:"123" doc:"Total number of matching items"`
	Items []AppItem `json:"items"`
}

type AppItem struct {
	AppID        *uint32                       `json:"app_id" example:"440"`
	Name         *string                       `json:"name" example:"Team Fortress 2"`
	StoreURLPath *string                       `json:"store_url_path" example:"app/440/Team_Fortress_2"`
	Type         string                        `json:"type" enum:"game,demo,mod" example:"game"`
	Links        *[]string                     `json:"links,omitempty,omitzero"`
	BasicInfo    *steamapi.StoreItem_BasicInfo `json:"basic_info,omitempty,omitzero"`
	Assets       *steamapi.StoreItem_Assets    `json:"assets,omitempty,omitzero"`
	Platforms    AppsPlatforms                 `json:"platforms,omitzero"`
	Release      AppsRelease                   `json:"release,omitzero"`
	//
	SteamInputDBInfo *SIDBControllerSupport `json:"steaminputdb_info,omitempty,omitzero"`
}

type AppsPlatforms struct {
	Windows      *bool `json:"windows" example:"true"`
	SteamOSLinux *bool `json:"steamos_linux" example:"true"`
	Mac          *bool `json:"mac" example:"false"`
	// TODO:
	// SteamVr
	//SteamDeckCOmpat
	//STeamOsCOmpat
}

type AppsRelease struct {
	SteamReleaseDate    time.Time `json:"steam_release_date,omitempty,omitzero"`
	OriginalReleaseDate time.Time `json:"original_release_date,omitempty,omitzero"`
}

type ResponseBody = humaunion.FieldsToOneOf[GamesResponseUnion]

type GamesResponseUnion struct {
	Apps *AppsResponse
	Raw  *steamapi.CStoreQuery_SearchSuggestions_Response
}

type SearchAppsResponse struct {
	Body ResponseBody
}

type SIDBControllerSupport struct {
	SteamInputDBRatingTotal models.ControllerSupportRating `json:"steaminputdb_rating_total"`
	ControllerSupportRating models.ControllerSupportRating `json:"controller_support_rating"`
	ControllerSupportNotes  *string                        `json:"controller_support_notes,omitempty"`
	ControllerSupportMods   []ControllerSupportMod         `json:"controller_support_mods,omitempty"`
	MixedInputInfo          *MixedInputInfo                `json:"mixed_input,omitempty"`
	GlyphInfo               *GlyphInfo                     `json:"glyphs,omitempty"`
	SteamInputAPISupport    *SteamInputAPISupport          `json:"steaminputapi_support,omitempty"`
	HWFeatures              []HWFeature                    `json:"hw_features,omitempty"`
	HWFeatureNotes          *string                        `json:"hw_feature_notes,omitempty"`
	ApprovedUserReportCount uint                           `json:"approved_user_report_count"`
}

type MixedInputInfo struct {
	MixedInputType *models.MixedInputSupportType  `json:"type,omitempty,omitzero" nullable:"true"`
	GlyphFlicker   *bool                          `json:"glyph_flicker,omitempty,omitzero" nullable:"true"`
	Notes          string                         `json:"notes,omitzero,omitempty"`
	Rating         models.ControllerSupportRating `json:"rating,omitempty,omitzero"`
}

type ControllerSupportMod struct {
	URL  string `json:"url" format:"url" required:"true"`
	Name string `json:"name,omitempty,omitzero"`
}

type GlyphInfo struct {
	AutoDetect   *bool                    `json:"autodetect,omitempty,omitzero" nullable:"true"`
	ManualSelect *bool                    `json:"manual_select,omitempty,omitzero" nullable:"true"`
	Notes        string                   `json:"notes,omitempty,omitzero"`
	Controllers  []GlyphControllerSupport `json:"controllers,omitempty"`
}

type GlyphControllerSupport struct {
	ControllerType *steamtypes.ControllerType `json:"controller_type,omitempty,omitzero" example:"controller_steamcontroller_gordon" doc:"Type of controller this configuration is designed for"`
	Notes          string                     `json:"notes,omitempty,omitzero"`
}

type SteamInputAPISupport struct {
	Glyphs models.AppGlyphTagTypes `json:"glyphs,omitempty,omitzero"`

	CameraSupport  *models.SteamInputCameraSupport  `json:"camera_support,omitempty,omitzero" nullable:"true"`
	PixelsPer360   *string                          `json:"pixels_per_360,omitempty,omitzero" nullable:"true"`
	SupportTags    models.SteamInputAPISupportTypes `json:"support_tags,omitempty"`
	SteamInputType *models.SteamInputType           `json:"steam_input_type,omitempty,omitzero" nullable:"true"`

	Rating models.ControllerSupportRating `json:"rating,omitempty,omitzero"`

	Notes string `json:"notes,omitempty,omitzero"`
}

type HWFeature struct {
	Feature          models.HWFeature               `json:"feature"`
	ControllerFamily models.HWFeatureControllerType `json:"controller_family"`
	Notes            string                         `json:"notes,omitempty,omitzero"`
}
