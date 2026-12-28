package demorouter

import (
	"go-study/internal/api/v1/demoapi"

	"github.com/gin-gonic/gin"
)

type DemoRouter struct{}

var demoApi = demoapi.DemoApi{}

func (r DemoRouter) InitDemoRouter(router *gin.RouterGroup) {
	demoGroup := router.Group("api/v1/demo")
	{
		demoGroup.GET("/hello", demoApi.Hello)
	}
}
