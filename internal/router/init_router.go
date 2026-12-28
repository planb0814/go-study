package router

import (
	"go-study/internal/global"
	"go-study/internal/middleware"
	"go-study/internal/router/demorouter"
	"go-study/utils/ginmiddleware"

	"github.com/gin-gonic/gin"
)

var demoRouter = demorouter.DemoRouter{}

func InitRouter(router *gin.RouterGroup) {
	router.Use(
		ginmiddleware.PanicLog(global.GIN_MIDDLEWARE_PROVIDER),
		ginmiddleware.CommTrace(global.GIN_MIDDLEWARE_PROVIDER),
		ginmiddleware.RequestLog(global.GIN_MIDDLEWARE_PROVIDER),
		middleware.CloseNotifyMiddleware(),
	)
	demoRouter.InitDemoRouter(router)
}
