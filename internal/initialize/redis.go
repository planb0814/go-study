package initialize

import (
	"context"
	"fmt"
	"time"

	"go-study/internal/global"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func Redis() {
	redisCfg := global.GIN_CONFIG.Redis
	poolSize := 10
	if redisCfg.PoolSize > 0 {
		poolSize = redisCfg.PoolSize
	}
	client := redis.NewClient(&redis.Options{
		Addr:         redisCfg.Addr,
		Password:     redisCfg.Password,
		DB:           redisCfg.DB,
		PoolSize:     poolSize,
		MinIdleConns: redisCfg.MinIdleConns,
		PoolTimeout:  30 * time.Second,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	})
	pong, err := client.Ping(context.Background()).Result()
	if err != nil {
		global.GIN_LOG.Error(context.Background(), fmt.Sprintf("redis connect ping failed, err:%v", err))
		return
	}
	global.GIN_LOG.Info(context.Background(), "redis connect ping response:", zap.String("pong", pong))
	global.GIN_REDIS = client
}
