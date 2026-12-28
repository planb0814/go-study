package zap

import (
	"os"

	"go-study/internal/global"

	"go.uber.org/zap/zapcore"
)

var FileRotatelogs = new(fileRotatelogs)

type fileRotatelogs struct{}

func (r *fileRotatelogs) GetWriteSyncer(level string) zapcore.WriteSyncer {
	if global.GIN_CONFIG.Zap.Director == "" {
		return zapcore.AddSync(os.Stdout)
	}
	fileWriter := NewCutter(global.GIN_CONFIG.Zap.Director, level, WithCutterFormat("2006-01-02"))
	if global.GIN_CONFIG.Zap.LogInConsole {
		return zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout), zapcore.AddSync(fileWriter))
	}
	return zapcore.AddSync(fileWriter)
}
