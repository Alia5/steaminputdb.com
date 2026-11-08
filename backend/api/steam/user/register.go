package user

import (
	"github.com/Alia5/steaminputdb.com/db"
	"github.com/danielgtaylor/huma/v2"
)

func RegisterRoutes(a huma.API, dal db.DAL, opts ...bool) {
	registerInfo(a, dal, opts...)
	registerDelete(a, dal)
}
