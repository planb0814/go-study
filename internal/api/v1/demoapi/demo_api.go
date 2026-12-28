package demoapi

import (
	"go-study/internal/request/demorequest"
	"go-study/internal/service/demoservice"
	"go-study/utils/response"

	"github.com/gin-gonic/gin"
)

type DemoApi struct{}

var demoService = demoservice.DemoService{}

// Hello
// @Tags Demo
// @Summary 样例问候接口
// @Produce json
// @Param name query string false "名字"
// @Success 200 {object} response.Response{}
// @Router /api/v1/demo/hello [get]
func (a DemoApi) Hello(c *gin.Context) {
	var req demorequest.DemoHelloRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误", c)
		return
	}
	response.OkWithData(demoService.Hello(c.Request.Context(), &req), c)
}
