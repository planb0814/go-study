package demomodel

import (
	"context"

	"go-study/internal/global"
)

type DemoModel struct{}

func (m DemoModel) PingDB(ctx context.Context) bool {
	if global.GIN_DB == nil {
		return false
	}
	sqlDB, err := global.GIN_DB.DB()
	if err != nil {
		return false
	}
	return sqlDB.PingContext(ctx) == nil
}
