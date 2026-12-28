package initialize

import (
	"context"
	"fmt"
	"time"

	"go-study/internal/global"

	"go.uber.org/zap"
)

type server interface {
	ListenAndServe() error
}

func RunWindowsServer() {
	if global.GIN_CONFIG.System.UseRedis {
		Redis()
	}

	DBList()
	defer func() {
		for _, db := range global.GIN_DBList {
			if db == nil {
				continue
			}
			sqlDB, _ := db.DB()
			sqlDB.Close()
		}
	}()

	global.InitGlobal()
	Router := Routers()

	ctx := context.Background()
	addr := global.GIN_CONFIG.System.Addr
	if addr == 0 {
		addr = 8080
	}
	address := fmt.Sprintf(":%d", addr)
	s := initServer(address, Router)
	time.Sleep(10 * time.Microsecond)
	global.GIN_LOG.Info(ctx, "server run success on ", zap.String("address", address))
	if err := s.ListenAndServe(); err != nil {
		global.GIN_LOG.Warn(ctx, err.Error())
	}
}
