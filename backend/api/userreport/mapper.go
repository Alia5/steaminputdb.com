package userreport

import (
	"strconv"

	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/Alia5/steaminputdb.com/steam/steamtypes"
)

func reqToDbReport(steamId uint64, req *SubmitUserReportRequest) *models.UserReport { // nolint
	report := &models.UserReport{
		UserSteamID: &steamId,
		AppID:       req.AppID,
		State:       models.UserReportStatePending,

		SteamInputDBRatingTotal: req.Body.Rating.SteamInputDBRatingTotal,
		ControllerSupportRating: req.Body.Rating.ControllerSupportRating,
		GeneralNotes:            req.Body.GeneralNotes,
	}

	report.General = models.UserReportGeneral{
		OperatingSystem:          req.Body.General.OperatingSystem,
		RemapperUsed:             req.Body.General.RemapperUsed,
		CustomFirmwareDongleUsed: req.Body.General.CustomFirmwareDongleUsed,
	}
	if report.General.RemapperUsed != nil && *report.General.RemapperUsed {
		report.General.RemapperName = req.Body.General.RemapperName
	}
	if report.General.CustomFirmwareDongleUsed != nil && *report.General.CustomFirmwareDongleUsed {
		report.General.CustomFirmwareDongleName = req.Body.General.CustomFirmwareDongleName
	}
	for _, c := range req.Body.General.UsedControllers {
		report.General.UsedControllers = append(report.General.UsedControllers, c)
		if c == steamtypes.ControllerTypeGeneric {
			report.General.UnlistedControllerName = req.Body.General.UnlistedControllerName
		}
	}
	if req.Body.Glyphs != nil {
		report.Glyphs = models.UserReportGlyphs{
			AutoDetect:   req.Body.Glyphs.AutoDetect,
			ManualSelect: req.Body.Glyphs.ManualSelect,
			Notes:        req.Body.Glyphs.Notes,
		}
		for _, c := range req.Body.Glyphs.Controllers {
			report.Glyphs.Controllers = append(report.Glyphs.Controllers, models.ReportGlyph{
				ControllerType: c.ControllerType,
				Selected:       c.Selected,
				Notes:          c.Notes,
			})
		}
	}
	if req.Body.MixedInput != nil {
		report.MixedInput = models.UserReportMixedInput{
			MixedInputSupport:      req.Body.MixedInput.Type,
			MixedInputGlyphFlicker: req.Body.MixedInput.GlyphFlicker,
			MixedInputNotes:        req.Body.MixedInput.Notes,
			MixedInputRating:       req.Body.MixedInput.Rating,
		}
	}
	if req.Body.HWFeatures != nil {
		report.HWFeatureNotes = req.Body.HWFeatures.Notes
		for _, f := range req.Body.HWFeatures.Features {
			report.HWFeatures = append(report.HWFeatures, models.UserReportHWFeature{
				HWFeature:               f.Feature,
				HWFeatureControllerType: f.ControllerFamily,
				Selected:                f.Selected,
				Notes:                   f.Notes,
			})
		}
	}
	if req.Body.SteamInputAPISupport != nil {
		report.SIAPI = models.UserReportSIAPISupport{
			SIAPIType:              req.Body.SteamInputAPISupport.Type,
			SIAPICameraSupportType: req.Body.SteamInputAPISupport.CameraSupportType,
			SIAPICameraNotes:       req.Body.SteamInputAPISupport.CameraNotes,
			SIAPINotes:             req.Body.SteamInputAPISupport.Notes,
			SIAPIPixelsPer360:      req.Body.SteamInputAPISupport.PixelsPer360,
			SIAPIRating:            req.Body.SteamInputAPISupport.Rating,
		}

		for _, t := range req.Body.SteamInputAPISupport.Tags {
			report.SIAPI.SIAPITags = append(report.SIAPI.SIAPITags, models.ReportSIAPITag{
				Tag:      t.Tag,
				Selected: t.Selected,
			})
		}
		for _, g := range req.Body.SteamInputAPISupport.Glyphs {
			report.SIAPI.SIAPIGlyphs = append(report.SIAPI.SIAPIGlyphs, models.ReportSIAPIGlyph{
				Type:     g.Type,
				Selected: g.Selected,
			})
		}
	}
	for _, m := range req.Body.ControllerSupportMods {
		report.ControllerSupportMods = append(report.ControllerSupportMods, models.UserReportControllerSupportMod{
			URL:  m.URL,
			Name: m.Name,
		})
	}

	return report
}

func dbToResponse(report *models.UserReport) *UserReport {
	res := &UserReport{
		ID:        report.ID,
		CreatedAt: &report.CreatedAt,
		State:     report.State,
		AppID:     report.AppID,
		Rating: UserReportRating{
			SteamInputDBRatingTotal: report.SteamInputDBRatingTotal,
			ControllerSupportRating: report.ControllerSupportRating,
		},
		General: UserReportGeneralInfo{
			UsedControllers:          report.General.UsedControllers,
			UnlistedControllerName:   report.General.UnlistedControllerName,
			OperatingSystem:          report.General.OperatingSystem,
			RemapperUsed:             report.General.RemapperUsed,
			RemapperName:             report.General.RemapperName,
			CustomFirmwareDongleUsed: report.General.CustomFirmwareDongleUsed,
			CustomFirmwareDongleName: report.General.CustomFirmwareDongleName,
		},
		Glyphs: &UserReportGlyphs{
			AutoDetect:   report.Glyphs.AutoDetect,
			ManualSelect: report.Glyphs.ManualSelect,
			Notes:        report.Glyphs.Notes,
		},
		MixedInput: &UserReportMixedInput{
			Type:         report.MixedInput.MixedInputSupport,
			GlyphFlicker: report.MixedInput.MixedInputGlyphFlicker,
			Notes:        report.MixedInput.MixedInputNotes,
			Rating:       report.MixedInput.MixedInputRating,
		},
		HWFeatures: &UserReportHWFeatures{
			Notes: report.HWFeatureNotes,
		},
		SteamInputAPISupport: &UserReportSIAPISupport{
			Type:              report.SIAPI.SIAPIType,
			CameraSupportType: report.SIAPI.SIAPICameraSupportType,
			PixelsPer360:      report.SIAPI.SIAPIPixelsPer360,
			CameraNotes:       report.SIAPI.SIAPICameraNotes,
			Rating:            report.SIAPI.SIAPIRating,
			Notes:             report.SIAPI.SIAPINotes,
		},
		GeneralNotes: report.GeneralNotes,
	}
	if report.UserSteamID != nil {
		res.SteamUserId = new(strconv.FormatUint(*report.UserSteamID, 10))
	}
	for _, c := range report.Glyphs.Controllers {
		res.Glyphs.Controllers = append(res.Glyphs.Controllers, UserReportGlyphController{
			ControllerType: c.ControllerType,
			Selected:       c.Selected,
			Notes:          c.Notes,
		})
	}
	for _, f := range report.HWFeatures {
		res.HWFeatures.Features = append(res.HWFeatures.Features, UserReportHWFeature{
			Feature:          f.HWFeature,
			ControllerFamily: f.HWFeatureControllerType,
			Selected:         f.Selected,
			Notes:            f.Notes,
		})
	}
	for _, t := range report.SIAPI.SIAPITags {
		res.SteamInputAPISupport.Tags = append(res.SteamInputAPISupport.Tags, UserReportSIAPITag{
			Tag:      t.Tag,
			Selected: t.Selected,
		})
	}
	for _, g := range report.SIAPI.SIAPIGlyphs {
		res.SteamInputAPISupport.Glyphs = append(res.SteamInputAPISupport.Glyphs, UserReportSIAPIGlyph{
			Type:     g.Type,
			Selected: g.Selected,
		})
	}
	for _, m := range report.ControllerSupportMods {
		res.ControllerSupportMods = append(res.ControllerSupportMods, UserReportMod{
			URL:  m.URL,
			Name: m.Name,
		})
	}
	return res
}
