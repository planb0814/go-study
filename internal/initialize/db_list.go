package initialize

import (
	"go-study/config"
	"go-study/internal/global"

	"gorm.io/gorm"
)

const sys = "system"

func DBList() {
	dbMap := make(map[string]*gorm.DB)
	for _, info := range global.GIN_CONFIG.DBList {
		if info.Disable {
			continue
		}
		switch info.Type {
		case "mysql":
			dbMap[info.AliasName] = GormMysqlByConfig(config.Mysql{GeneralDB: info.GeneralDB})
		default:
			continue
		}
	}
	if sysDB, ok := dbMap[sys]; ok && sysDB != nil {
		global.GIN_DB = sysDB
	}
	global.GIN_DBList = dbMap
}
