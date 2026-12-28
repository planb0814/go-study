package initialize

import (
	"gorm.io/gorm"
)

// Gorm 初始化 MySQL 并产生数据库全局变量
func Gorm() *gorm.DB {
	return GormMysql()
}
