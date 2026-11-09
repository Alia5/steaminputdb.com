package userreport

import (
	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
)

func RegisterRoutes(a huma.API, dal db.DAL, userInfoCache *memcache.Cache, appInfoCache *memcache.Cache) {
	SubmitUserReport(a, dal)
	ListPendingUserReports(a, dal)
	GetUserReport(a, dal)
	GetRatingMedians(a, dal)
	ApproveUserReport(a, dal, userInfoCache, appInfoCache)
	DenyUserReport(a, dal, userInfoCache, appInfoCache)
	DeleteUserReport(a, dal, userInfoCache, appInfoCache)
	ListUserReportsByUser(a, dal)
	ListUserReportsByApp(a, dal)
}
