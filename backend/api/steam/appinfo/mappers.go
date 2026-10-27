package appinfo

import (
	"github.com/Alia5/steaminputdb.com/api/search/games"
	"github.com/Alia5/steaminputdb.com/db/models"
	"github.com/Alia5/steaminputdb.com/steamapi"
	"github.com/Alia5/steaminputdb.com/types"
)

func mapModelToResponse(appInfo *models.AppInfo) *AppInfoItem {
	wrapper := &AppInfoItem{
		AppItem: games.AppItem{
			AppID:        &appInfo.AppID,
			Name:         &appInfo.Name,
			StoreURLPath: &appInfo.StoreURLPath,
			Type:         appInfo.Type,
			Platforms: games.AppsPlatforms{
				Windows:      appInfo.Platforms.Windows,
				SteamOSLinux: appInfo.Platforms.SteamOSLinux,
				Mac:          appInfo.Platforms.Mac,
			},
		},
	}
	wrapper.SteamInputDBInfo = games.MapSteamInputDBInfo(appInfo)

	if appInfo.Release.SteamReleaseDate != nil {
		wrapper.Release.SteamReleaseDate = *appInfo.Release.SteamReleaseDate
	}
	if appInfo.Release.OriginalReleaseDate != nil {
		wrapper.Release.OriginalReleaseDate = *appInfo.Release.OriginalReleaseDate
	}
	if appInfo.Assets != nil {
		wrapper.Assets = &steamapi.StoreItem_Assets{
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
		links := make([]string, 0, len(appInfo.Links))
		for _, link := range appInfo.Links {
			links = append(links, link.URL)
		}
		wrapper.Links = &links
	}
	if appInfo.ShortDescription != nil || len(appInfo.CreatorLinks) > 0 {
		bi := &steamapi.StoreItem_BasicInfo{}
		if appInfo.ShortDescription != nil {
			bi.ShortDescription = appInfo.ShortDescription
		}
		for _, cl := range appInfo.CreatorLinks {
			creator := cl.AppCreator
			if creator == nil {
				continue
			}
			name := creator.Name
			link := &steamapi.StoreItem_BasicInfo_CreatorHomeLink{
				Name: &name,
			}
			if creator.CreatorClanAccountID != 0 {
				clanID := creator.CreatorClanAccountID
				link.CreatorClanAccountId = &clanID
			}
			switch cl.RoleID {
			case models.AppCreatorRoleIDPublisher:
				bi.Publishers = append(bi.Publishers, link)
			case models.AppCreatorRoleIDDeveloper:
				bi.Developers = append(bi.Developers, link)
			case models.AppCreatorRoleIDFranchise:
				bi.Franchises = append(bi.Franchises, link)
			}
		}
		wrapper.BasicInfo = bi
	}
	if appInfo.ControllerSupport != nil {
		wrapper.ControllerSupport = &ControllerSupport{
			SupportLevel:         appInfo.ControllerSupport.SupportLevel,
			DS4WiredSupport:      appInfo.ControllerSupport.DS4WiredSupport,
			DS4WirelessSupport:   appInfo.ControllerSupport.DS4WirelessSupport,
			DS5WiredSupport:      appInfo.ControllerSupport.DS5WiredSupport,
			DS5WirelessSupport:   appInfo.ControllerSupport.DS5WirelessSupport,
			SteamInputAPISupport: appInfo.ControllerSupport.SteamInputAPISupport,
		}
		if wrapper.SteamInputDBInfo != nil {
			if appInfo.ControllerSupport.SupportLevel != nil &&
				*appInfo.ControllerSupport.SupportLevel == types.ControllerSupportLevelNone {
				wrapper.SteamInputDBInfo.ControllerSupportRating = models.ControllerSupportRatingWood
			}
		}
	}
	if len(appInfo.OfficialConfigs) > 0 {
		oc := make(officialConfigs, len(appInfo.OfficialConfigs))
		for _, cfg := range appInfo.OfficialConfigs {
			oc[cfg.ControllerType] = configID(cfg.ConfigID)
		}
		wrapper.OfficialConfigs = &oc
	}

	return wrapper
}
