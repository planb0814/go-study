package {{ .BizPackage }}

import (
	"context"
	"{{ .ModuleName }}/internal/model/{{.ModelPackage}}"
)

type {{ .BigHumpModel }}Biz struct{
}

var {{ .SmallHumpModel }}ModelInstance = {{.ModelPackage}}.{{ .BigHumpModel }}Model{}

// 结构体
type {{ .BigHumpModel }} struct{
{{ .ModelStruct }}
}



// filter 查询条件
type {{ .BigHumpModel }}ListFilter struct{

    // todo other filter query
    Page int `json:"page" form:"page"` //当前页码
    PageSize int `json:"page_size" form:"page_size"` //每页数据条数
}

// 将biz 的 do struct 转换为 entity
func (b {{ .BigHumpModel }}Biz) convertTo{{ .BigHumpModel }}Entity(info *{{ .BigHumpModel }}) *{{.ModelPackage}}.{{ .BigHumpModel }}Entity {

    entity := &{{.ModelPackage}}.{{ .BigHumpModel }}Entity{}
    if info == nil {
        return entity
    }
{{ .BizStructToEntity }}
    return entity
}


// 将 entity 转换为 biz 的 do struct
func (b {{ .BigHumpModel }}Biz) convertEntityTo{{ .BigHumpModel }}(entity *{{.ModelPackage}}.{{ .BigHumpModel }}Entity) *{{ .BigHumpModel }} {

    info := &{{ .BigHumpModel }}{}
    if entity == nil {
        return info
    }
{{ .EntityToBizStruct }}
    return info
}

// 将 {{ .BigHumpModel }}列表转换为map格式
func (b {{ .BigHumpModel }}Biz) Convert{{ .BigHumpModel }}ListToMap(list []*{{ .BigHumpModel }}) map[int]*{{ .BigHumpModel }} {

    res := make(map[int]*{{ .BigHumpModel }})
    if len(list) >= 0 {
        for _, item := range list {
            // todo 主键不是id的需要修改一下
            res[item.Id] = item
        }
    }
    return res
}

// 插入
func (b {{ .BigHumpModel }}Biz) Create(ctx context.Context, info *{{ .BigHumpModel }}) (int, error) {

    // 数据转换
    {{ .SmallHumpModel }}Entity := b.convertTo{{ .BigHumpModel }}Entity(info)
	return {{ .SmallHumpModel }}ModelInstance.Create(ctx,{{ .SmallHumpModel }}Entity)
}

// 删除单条数据
func (b {{ .BigHumpModel }}Biz) Delete(ctx context.Context, id int) error {

    return {{ .SmallHumpModel }}ModelInstance.Delete(ctx,id)
}


// 根据结构体更新 0值忽略
func (b {{ .BigHumpModel }}Biz) Update(ctx context.Context, info *{{ .BigHumpModel }}) error {

	// 数据转换
    {{ .SmallHumpModel }}Entity := b.convertTo{{ .BigHumpModel }}Entity(info)
	return {{ .SmallHumpModel }}ModelInstance.Update(ctx,{{ .SmallHumpModel }}Entity)
}


// 获取单条数据byId
func (b {{ .BigHumpModel }}Biz) Get(ctx context.Context, id int, fields string) (*{{ .BigHumpModel }}, error) {

	info := new({{ .BigHumpModel }})
	entity, err := {{ .SmallHumpModel }}ModelInstance.Get(ctx, id, fields)
	if err == nil {
		info = b.convertEntityTo{{ .BigHumpModel }}(entity)
	}
	return info, err
}

// 获取单条数据条件
func (b {{ .BigHumpModel }}Biz) GetByFilter(ctx context.Context, filter *{{ .BigHumpModel }}ListFilter, fields string) (*{{ .BigHumpModel }}, error) {

	info := new({{ .BigHumpModel }})
	modelListFiler := &{{.ModelPackage}}.{{ .BigHumpModel }}ListFilter{
		
	}
	entity, err := {{ .SmallHumpModel }}ModelInstance.GetByFilter(ctx, modelListFiler, fields)
	if err == nil {
		info = b.convertEntityTo{{ .BigHumpModel }}(entity)
	}
	return info, err
}

// 获取列表
func (b {{ .BigHumpModel }}Biz) List(ctx context.Context, filter *{{ .BigHumpModel }}ListFilter, withTotal bool, fields string) ([]*{{ .BigHumpModel }}, int64, error) {

    res := make([]*{{ .BigHumpModel }}, 0)

    // todo yours filter fields
    modelListFiler := &{{.ModelPackage}}.{{ .BigHumpModel }}ListFilter{
        Page : filter.Page,
        PageSize : filter.PageSize,

    }

	{{ .SmallHumpModel }}EntityList, total, err := {{ .SmallHumpModel }}ModelInstance.List(ctx, modelListFiler, withTotal, fields)
	if err == nil {
        for _, entity := range {{ .SmallHumpModel }}EntityList{
            info := b.convertEntityTo{{ .BigHumpModel }}(entity)
            res = append(res, info)
        }
	}
	return res, total, err
}
