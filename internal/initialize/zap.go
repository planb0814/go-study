package initialize

import (
	"fmt"
	"os"

	"go-study/internal/global"
	utils_zap "go-study/utils/zap"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func Zap() (logger *zap.Logger) {
	if global.GIN_CONFIG.Zap.Director != "" {
		if _, err := os.Stat(global.GIN_CONFIG.Zap.Director); os.IsNotExist(err) {
			fmt.Printf("create %v directory\n", global.GIN_CONFIG.Zap.Director)
			_ = os.MkdirAll(global.GIN_CONFIG.Zap.Director, os.ModePerm)
		}
	}

	cores := utils_zap.Zap.GetZapCores()
	logger = zap.New(zapcore.NewTee(cores...))
	if global.GIN_CONFIG.Zap.ShowLine || global.GIN_CONFIG.Zap.Format == "" || global.GIN_CONFIG.Zap.Format == "json" {
		logger = logger.WithOptions(zap.AddCaller())
	}
	return logger
}
