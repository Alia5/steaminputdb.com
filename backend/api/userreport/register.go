package userreport

import (
	"github.com/Alia5/steaminputdb.com/api/memcache"
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
)

func RegisterRoutes(a huma.API, dal db.DAL, userInfoCache *memcache.Cache) {
	SubmitUserReport(a, dal)
	ListPendingUserReports(a, dal)
	GetUserReport(a, dal)
	ApproveUserReport(a, dal, userInfoCache)
	DenyUserReport(a, dal, userInfoCache)
	DeleteUserReport(a, dal, userInfoCache)
	ListUserReportsByUser(a, dal)
	ListUserReportsByApp(a, dal)
}
