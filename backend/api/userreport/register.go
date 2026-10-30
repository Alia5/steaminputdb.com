package userreport

import (
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
)

func RegisterRoutes(a huma.API, dal db.DAL) {
	SubmitUserReport(a, dal)
	GetUserReport(a, dal)
	ListUserReportsByUser(a, dal)
	ListUserReportsByApp(a, dal)
}
