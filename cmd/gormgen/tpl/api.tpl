package {{ .ApiPackage}}

import (
	"{{ .ModuleName }}/internal/constant"
	"{{ .ModuleName }}/internal/global"
	"{{ .ModuleName }}/utils/response"
	"{{ .ModuleName }}/internal/request/{{ .RequestPackage }}"
	"{{ .ModuleName }}/internal/service/{{ .ServicePackage }}"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type {{ .BigHumpModel }}Api struct {
}

var {{ .SmallHumpModel }}ServiceInstance = {{ .ServicePackage }}.{{ .BigHumpModel }}Service{}

// Create
// @Tags {{ .BigHumpModel }}
// @Summary {{ .BigHumpModel }}创建
// @Security ApiKeyAuth
// @accept json
// @Produce json
// @Param data body {{ .RequestPackage }}.{{ .BigHumpModel }}CreateRequest true "param"
// @Success   200   {object}  response.Response{}  "返回"
// @Router /api/v1/{{ .RouterPath }}/create [post]
func (a {{ .BigHumpModel }}Api) Create(c *gin.Context) {
	var req {{ .RequestPackage }}.{{ .BigHumpModel }}CreateRequest
	err := c.ShouldBind(&req)
	context := c.Request.Context()
	if err != nil {
		// 处理绑定错误
		global.GIN_LOG.Error(context, err.Error())
		response.FailWithError(err, constant.PARAM_MISS, c)
		return
	}
	err = {{ .SmallHumpModel }}ServiceInstance.Create(context, &req)
	if err != nil {
		global.GIN_LOG.Warn(context, "{{ .BigHumpModel }} Create err", zap.Error(err))
		response.FailWithMessage("创建失败", c)
		return
	}
	response.Ok(c)
}

// Delete
// @Tags {{ .BigHumpModel }}
// @Summary {{ .BigHumpModel }}删除
// @Security ApiKeyAuth
// @accept json
// @Produce json
// @Param data body {{ .RequestPackage }}.{{ .BigHumpModel }}DeleteRequest true "param"
// @Success   200   {object}  response.Response{}  "返回"
// @Router /api/v1/{{ .RouterPath }}/delete [post]
func (a {{ .BigHumpModel }}Api) Delete(c *gin.Context) {
	var req {{ .RequestPackage }}.{{ .BigHumpModel }}DeleteRequest
	err := c.ShouldBind(&req)
	context := c.Request.Context()
	if err != nil {
		// 处理绑定错误
		global.GIN_LOG.Error(context, err.Error())
		response.FailWithError(err, constant.PARAM_MISS, c)
		return
	}

	err = {{ .SmallHumpModel }}ServiceInstance.Delete(context, req.Id)
	if err != nil {
		global.GIN_LOG.Warn(context, "{{ .BigHumpModel }} Delete err", zap.Error(err))
		response.FailWithMessage("删除失败", c)
		return
	}
	response.Ok(c)
}

// Update
// @Tags {{ .BigHumpModel }}
// @Summary {{ .BigHumpModel }}更新数据
// @Security ApiKeyAuth
// @accept json
// @Produce json
// @Param data body {{ .RequestPackage }}.{{ .BigHumpModel }}UpdateRequest true "param"
// @Success   200   {object}  response.Response{}  "返回"
// @Router /api/v1/{{ .RouterPath }}/update [post]
func (a {{ .BigHumpModel }}Api) Update(c *gin.Context) {
	var req {{ .RequestPackage }}.{{ .BigHumpModel }}UpdateRequest
	err := c.ShouldBind(&req)
	context := c.Request.Context()
	if err != nil {
		// 处理绑定错误
		global.GIN_LOG.Error(context, err.Error())
		response.FailWithError(err, constant.PARAM_MISS, c)
		return
	}

	err = {{ .SmallHumpModel }}ServiceInstance.Update(context, &req)
	if err != nil {
		global.GIN_LOG.Warn(context, "{{ .BigHumpModel }} Create err", zap.Error(err))
		response.FailWithMessage("更新失败", c)
		return
	}
	response.Ok(c)
}

// Get
// @Tags {{ .BigHumpModel }}
// @Summary {{ .BigHumpModel }}获取详情
// @Security ApiKeyAuth
// @accept json
// @Produce json
// @Param data body {{ .RequestPackage }}.{{ .BigHumpModel }}DetailRequest true "param"
// @Success   200   {object}  response.RR[response.{{ .BigHumpModel }}Response]  "返回"
// @Router /api/v1/{{ .RouterPath }}/info [post]
func (a {{ .BigHumpModel }}Api) Info(c *gin.Context) {
	var req {{ .RequestPackage }}.{{ .BigHumpModel }}DetailRequest
	err := c.ShouldBind(&req)
	context := c.Request.Context()
	if err != nil {
		// 处理绑定错误
		global.GIN_LOG.Error(context, err.Error())
		response.FailWithError(err, constant.PARAM_MISS, c)
		return
	}

	info, err := {{ .SmallHumpModel }}ServiceInstance.Get(context, req.Id)
	if err != nil {
		global.GIN_LOG.Warn(context, "{{ .BigHumpModel }} Create err", zap.Error(err))
		response.FailWithMessage("获取详情失败", c)
		return
	}
	response.OkWithData(info, c)
}

// List
// @Tags {{ .BigHumpModel }}
// @Summary {{ .BigHumpModel }}获取列表
// @Security ApiKeyAuth
// @accept json
// @Produce json
// @Param data body {{ .RequestPackage }}.{{ .BigHumpModel }}ListRequest true "param"
// @Success   200   {object}  response.RR[{{ .SmallHumpModel }}response.{{ .BigHumpModel }}ListResponse]  "返回"
// @Router /api/v1/{{ .RouterPath }}/list [post]
func (a {{ .BigHumpModel }}Api) List(c *gin.Context) {
	var req {{ .RequestPackage }}.{{ .BigHumpModel }}ListRequest
	err := c.ShouldBind(&req)
	context := c.Request.Context()
	if err != nil {
		// 处理绑定错误
		global.GIN_LOG.Error(context, err.Error())
		response.FailWithError(err, constant.PARAM_MISS, c)
		return
	}

	list, err := {{ .SmallHumpModel }}ServiceInstance.List(context, &req)
	if err != nil {
		global.GIN_LOG.Warn(context, "{{ .BigHumpModel }} Create err", zap.Error(err))
		response.FailWithMessage("获取列表失败", c)
		return
	}
	response.OkWithData(list, c)
}