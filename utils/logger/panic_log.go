package logger

import (
	"context"
	"fmt"
	"runtime/debug"

	"go.uber.org/zap"
	"gorm.io/gorm/logger"
)

type PanicLogEntity struct {
	Message string `json:"message"`
	Stack   string `json:"stack"`
}

func formatPanicObj(panicObj interface{}) string {
	switch v := panicObj.(type) {
	case string:
		return v
	case error:
		return v.Error()
	default:
		return fmt.Sprintf("%v", panicObj)
	}
}

func PanicLog(ctx context.Context, l logger.Interface, panicObj interface{}) {
	stack := string(debug.Stack())
	log := PanicLogEntity{
		Message: formatPanicObj(panicObj),
		Stack:   stack,
	}
	l.Error(ctx, "", zap.Any("panic", log))
}
