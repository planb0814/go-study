package {{ .ServicePackage }}

import (
	"context"
	"{{ .ModuleName }}/internal/biz/{{.BizPackage}}"
	"{{ .ModuleName }}/internal/global"
	"{{ .ModuleName }}/internal/response/{{ .ResponsePackage }}"
    "{{ .ModuleName }}/internal/request/{{ .RequestPackage }}"
    "fmt"
    "go.uber.org/zap"
)

type {{ .BigHumpModel }}Service struct {
}

var {{ .SmallHumpModel }}BizInstance = {{.BizPackage}}.{{ .BigHumpModel }}Biz{}


// 将biz返回的struct转换为response
func (s {{ .BigHumpModel }}Service) convertTo{{ .BigHumpModel }}Response(bizInfo *{{.BizPackage}}.{{ .BigHumpModel }}) *{{ .ResponsePackage }}.{{ .BigHumpModel }}Response {

    res := &{{ .ResponsePackage }}.{{ .BigHumpModel }}Response{}
    if bizInfo == nil {
        return res
    }
{{ .BizStructToResponse }}
    return res
}

// 插入
func (s {{ .BigHumpModel }}Service) Create(ctx context.Context, req *{{ .RequestPackage }}.{{ .BigHumpModel }}CreateRequest) error {

    info := &{{.BizPackage}}.{{ .BigHumpModel }}{}
    // todo 删减字段
    {{ .RequestStructToBiz }}
	id, err := {{ .SmallHumpModel }}BizInstance.Create(ctx, info)
	if err != nil {
        global.GIN_LOG.Warn(ctx, "create {{ .SmallHumpModel }} failed", zap.Error(err))
        return err
    }
    if id < 1 {
        global.GIN_LOG.Warn(ctx, "create demo return id is zero")
        return fmt.Errorf("create {{ .SmallHumpModel }} return id is zero")
    }
    return nil
}

// 删除单条数据
func (s {{ .BigHumpModel }}Service) Delete(ctx context.Context, id int) error {

    return {{ .SmallHumpModel }}BizInstance.Delete(ctx,id)
}


// 根据结构体更新 0值忽略
func (s {{ .BigHumpModel }}Service) Update(ctx context.Context, req *{{ .RequestPackage }}.{{ .BigHumpModel }}UpdateRequest) error {

     info := &{{.BizPackage}}.{{ .BigHumpModel }}{}
    // todo 删减字段
 {{ .RequestStructToBiz }}
    return {{ .SmallHumpModel }}BizInstance.Update(ctx, info)
}

// 获取单条数据byId
func (s {{ .BigHumpModel }}Service) Get(ctx context.Context, id int) (*{{ .ResponsePackage }}.{{ .BigHumpModel }}Response, error) {

	res := &{{ .ResponsePackage }}.{{ .BigHumpModel }}Response{}
	// todo your fields
	fields := "*"
	info, err := {{ .SmallHumpModel }}BizInstance.Get(ctx, id, fields)
	if err == nil {
		res = s.convertTo{{ .BigHumpModel }}Response(info)
	}
	return res, err
}


// 获取列表
func (s {{ .BigHumpModel }}Service) List(ctx context.Context, req *{{ .RequestPackage }}.{{ .BigHumpModel }}ListRequest) (*{{ .ResponsePackage }}.{{ .BigHumpModel }}ListResponse, error) {

    res := &{{ .ResponsePackage }}.{{ .BigHumpModel }}ListResponse{}

    if req.Page < 1 {
        req.Page = 1
    }
    if req.PageSize < 1 {
        req.PageSize = 10
    }

    // todo yours filter fields
    listFiler := &{{.BizPackage}}.{{ .BigHumpModel }}ListFilter{
        Page : req.Page,
        PageSize : req.PageSize,
    }

    // todo your fields
    fields := "*"
	{{ .SmallHumpModel }}List, total, err := {{ .SmallHumpModel }}BizInstance.List(ctx, listFiler, true, fields)
	list := make([]*{{ .ResponsePackage }}.{{ .BigHumpModel }}Response, 0)
	if err == nil {
        for _, v := range {{ .SmallHumpModel }}List{
            info := s.convertTo{{ .BigHumpModel }}Response(v)
            list = append(list, info)
        }
	}
	res.Total = total
	res.List = list
	return res, err
}
