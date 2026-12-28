package {{ .RouterPackage }}

import (
	"{{ .ModuleName }}/internal/api/v1/{{ .ApiPackage }}"
	"github.com/gin-gonic/gin"
)

type {{ .BigHumpModel }}Router struct{}

var {{ .SmallHumpModel }}Api = {{ .ApiPackage }}.{{ .BigHumpModel }}Api{}

// todo 初始化
func (r {{ .BigHumpModel }}Router) Init{{ .BigHumpModel }}Router(Router *gin.RouterGroup) {

	{{ .SmallHumpModel }}Router := Router.Group("api/v1")
	{
		// 添加
		{{ .SmallHumpModel }}Router.POST("/{{ .RouterPath }}/create", {{ .SmallHumpModel }}Api.Create)
		// 删除
		{{ .SmallHumpModel }}Router.POST("/{{ .RouterPath }}/delete", {{ .SmallHumpModel }}Api.Delete)
		// 更新
		{{ .SmallHumpModel }}Router.POST("/{{ .RouterPath }}/update", {{ .SmallHumpModel }}Api.Update)
		// 获取单条详情
		{{ .SmallHumpModel }}Router.POST("/{{ .RouterPath }}/info", {{ .SmallHumpModel }}Api.Info)
		// 获取列表
		{{ .SmallHumpModel }}Router.POST("/{{ .RouterPath }}/list", {{ .SmallHumpModel }}Api.List)
	}
}
