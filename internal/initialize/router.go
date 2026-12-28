package initialize

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	"go-study/internal/constant"
	"go-study/internal/docs"
	"go-study/internal/global"
	"go-study/internal/middleware"
	"go-study/internal/router"
)

func Routers() *gin.Engine {
	Router := gin.New()
	Router.Use(middleware.CorsByRules(), gin.Recovery())

	prefix := global.GIN_CONFIG.System.RouterPrefix
	if prefix != "" && prefix[0] != '/' {
		prefix = "/" + prefix
	}
	docs.SwaggerInfo.BasePath = prefix
	if docs.SwaggerInfo.BasePath == "" {
		docs.SwaggerInfo.BasePath = "/"
	}
	if global.GIN_CONFIG.System.Env != constant.ENV_PROD_LOWWER {
		swaggerPath := prefix + "/swagger/*any"
		Router.GET(swaggerPath, ginSwagger.WrapHandler(swaggerFiles.Handler))
		global.GIN_LOG.Info(context.Background(), swaggerPath)
	}

	health := func(c *gin.Context) {
		startTime := time.Now()
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
		elapsed := time.Since(startTime)
		if elapsed > 5*time.Second {
			global.GIN_LOG.Error(context.Background(), "health check elapsed", zap.Any("elapsed", elapsed.Milliseconds()))
		}
	}

	Router.GET("/health", health)
	Router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	PublicGroup := Router.Group(prefix)
	if prefix != "" {
		PublicGroup.GET("/health", health)
		PublicGroup.GET("/metrics", gin.WrapH(promhttp.Handler()))
	}
	go func() {
		pprof.RouteRegister(PublicGroup, "/debug/pprof")
	}()

	router.InitRouter(PublicGroup)

	global.GIN_LOG.Info(context.Background(), "router register success")
	return Router
}
