package auth

import (
	"context"
	"strconv"
	"time"

	"github.com/Alia5/steaminputdb.com/api/ctx"
	"github.com/danielgtaylor/huma/v2"
)

type UserJWTInfo struct {
	CommunityVisibilityState int       `json:"communityvisibilitystate"` // TODO:enum
	PersonaName              string    `json:"personaname"`
	ProfileURL               string    `json:"profileurl"`
	Avatar                   string    `json:"avatar"`
	AvatarMedium             string    `json:"avatarmedium"`
	AvatarFull               string    `json:"avatarfull"`
	AvatarHash               string    `json:"avatarhash"`
	LastLogOff               time.Time `json:"lastlogoff"`
	PrimaryClanID            string    `json:"primaryclanid"`
	TimeCreated              time.Time `json:"timecreated"`
	LocCountryCode           string    `json:"loccountrycode"`
}

func SteamIdFromContext(c context.Context) (uint64, error) { // nolint
	steamID, ok := c.Value(ctx.KeySteamID).(string)
	if !ok || steamID == "" {
		return 0, huma.Error401Unauthorized("authentication error")
	}
	steamID64, err := strconv.ParseUint(steamID, 10, 64)
	if err != nil {
		return 0, huma.Error401Unauthorized("invalid steam ID")
	}
	return steamID64, nil
}

func PlayerInfoFromContext(c context.Context) (*UserJWTInfo, bool) {
	info, ok := c.Value(ctx.KeyUserJWTInfo).(UserJWTInfo)
	return &info, ok
}
