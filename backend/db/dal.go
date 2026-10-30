package db

import (
	"github.com/Alia5/steaminputdb.com/db/dal/appinfo"
	"github.com/Alia5/steaminputdb.com/db/dal/modlog"
	"github.com/Alia5/steaminputdb.com/db/dal/sixdownloadstats"
	"github.com/Alia5/steaminputdb.com/db/dal/steamuser"
	"github.com/Alia5/steaminputdb.com/db/dal/userreport"
	"gorm.io/gorm"
)

type DAL interface {
	AppInfo() appinfo.DAL
	SteamUser() steamuser.DAL
	DB() *gorm.DB
	SixDownloadStats() sixdownloadstats.DAL
	ModLog() modlog.DAL
	UserReport() userreport.DAL
}

type dal struct {
	db           *gorm.DB
	appInfo      appinfo.DAL
	steamUser    steamuser.DAL
	sixDownloads sixdownloadstats.DAL
	modLog       modlog.DAL
	userReport   userreport.DAL
}

func newDAL(db *gorm.DB) DAL {
	return &dal{
		db:           db,
		appInfo:      appinfo.New(db),
		steamUser:    steamuser.New(db),
		sixDownloads: sixdownloadstats.New(db),
		modLog:       modlog.New(db),
		userReport:   userreport.New(db),
	}
}

func (d *dal) AppInfo() appinfo.DAL {
	return d.appInfo
}

func (d *dal) SteamUser() steamuser.DAL {
	return d.steamUser
}

func (d *dal) DB() *gorm.DB {
	return d.db
}

func (d *dal) SixDownloadStats() sixdownloadstats.DAL {
	return d.sixDownloads
}

func (d *dal) ModLog() modlog.DAL {
	return d.modLog
}

func (d *dal) UserReport() userreport.DAL {
	return d.userReport
}
