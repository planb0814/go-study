package main

import (
	"context"
	"fmt"
	"os"

	"go.uber.org/zap"

	"go-study/internal/global"
	"go-study/internal/initialize"
	"go-study/utils/logger"
	"go-study/utils/version"
)

var (
	buildTime string
	goVersion string
)

// @title                       go-study
// @version                     0.0.1
// @description                 go-study swagger 文档
// @BasePath                    /
func main() {
	defer func() {
		if r := recover(); r != nil {
			if global.GIN_LOG != nil {
				logger.PanicLog(context.Background(), global.GIN_LOG, r)
			}
		}
	}()

	if buildInfo() {
		return
	}

	global.GIN_VP = initialize.Viper()
	global.GIN_VERSION = version.BuildVersion(version.VersionInfo{
		Major: global.GIN_CONFIG.Version.Major,
		Minor: global.GIN_CONFIG.Version.Minor,
		Patch: global.GIN_CONFIG.Version.Patch,
	})
	zapLogger := initialize.Zap()
	zap.ReplaceGlobals(zapLogger)
	global.GIN_LOG = logger.NewTracingLogger(zapLogger)
	global.GIN_DB = initialize.Gorm()
	global.InitSnowflakeNode()
	if global.GIN_DB != nil {
		db, _ := global.GIN_DB.DB()
		defer db.Close()
	}
	initialize.RunWindowsServer()
}

func buildInfo() bool {
	args := os.Args
	if len(args) == 2 && (args[1] == "--version" || args[1] == "-v") {
		fmt.Printf("Build Time: %s \n", buildTime)
		fmt.Printf("GoLang Version: %s \n", goVersion)
		fmt.Printf("App Version: %s \n", "0.0.1")
		return true
	}
	return false
}
