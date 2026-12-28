package {{ .ModelPackage }}

import (
	"context"
	"{{ .ModuleName }}/internal/constant"
	"{{ .ModuleName }}/internal/global"
	"errors"
	"{{ .ModuleName }}/utils/errorutil"
	"gorm.io/gorm"
	"time"
)

// 数据表实体
type {{ .BigHumpModel }}Entity struct{
{{ .ModelStruct }}
}

// 函数方法归属体
type {{ .BigHumpModel }}Model struct {
}

// 表名
func {{ .BigHumpModel }}TableName() string {
    return "{{ .Model }}"
}


// filter 查询条件
type {{ .BigHumpModel }}ListFilter struct {
    // todo other filter query
    Page int `json:"page" form:"page"` //当前页码
    PageSize int `json:"page_size" form:"page_size"` //每页数据条数
}

// 插入数据
func (m {{ .BigHumpModel }}Model) Create(ctx context.Context, info *{{ .BigHumpModel }}Entity) (int, error) {

	db := global.{{ .DBConst }}.WithContext(ctx).Table({{ .BigHumpModel }}TableName())
	// 创建记录
	err := db.Create(info).Error
	if err != nil {
		ceErr := errorutil.NewErrorWrap(err , constant.MSG_NOT_READABLE, "")
		return info.Id, ceErr
	}
	return info.Id, nil
}

// 删除数据 - 软删
func (m {{ .BigHumpModel }}Model) Delete(ctx context.Context, id int) error {

	db := global.{{ .DBConst }}.WithContext(ctx).Table({{ .BigHumpModel }}TableName())
	now := time.Now().Unix()
	err := db.Where("id = ?", id).Update("delete_at", now).Update("is_delete", 1).Error
	if err != nil {
		err = errorutil.NewErrorWrap(err , constant.MSG_NOT_READABLE, "")
	}
	return err
}

// 更新全部非零数据
func (m {{ .BigHumpModel }}Model) Update(ctx context.Context, info *{{ .BigHumpModel }}Entity) error {

	db := global.{{ .DBConst }}.WithContext(ctx).Table({{ .BigHumpModel }}TableName())
	err := db.Updates(info).Error
	if err != nil {
		err = errorutil.NewErrorWrap(err , constant.MSG_NOT_READABLE, "")
	}
	return err
}

// 根据id获取数据
func (m {{ .BigHumpModel }}Model) Get(ctx context.Context, id int, fields string) (*{{ .BigHumpModel }}Entity, error) {

	info := new({{ .BigHumpModel }}Entity)
	db := global.{{ .DBConst }}.WithContext(ctx).Table({{ .BigHumpModel }}TableName())
	err := db.Select(fields).Where("id = ?", id).Find(info).Limit(1).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		ceErr := errorutil.NewErrorWrap(err, constant.MSG_NOT_READABLE, "")
		return info, ceErr
	}
	return info, nil
}

// GetByFilter
func (m {{ .BigHumpModel }}Model) GetByFilter(ctx context.Context, filter *{{ .BigHumpModel }}ListFilter, fields string) (*{{ .BigHumpModel }}Entity, error) {

	info := new({{ .BigHumpModel }}Entity)
	db := global.GIN_DB.WithContext(ctx).Table({{ .BigHumpModel }}TableName())
	// todo buildQuery
	m.buildQuery(db, filter)
	err := db.Select(fields).Find(info).Limit(1).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		ceErr := errorutil.NewErrorWrap(err, constant.MSG_NOT_READABLE, "")
		return info, ceErr
	}
	return info, nil
}

// 获取列表
func (m {{ .BigHumpModel }}Model) List(ctx context.Context, filter *{{ .BigHumpModel }}ListFilter, withTotal bool, fields string) ([]*{{ .BigHumpModel }}Entity, int64, error) {

    var total int64
    list := make([]*{{ .BigHumpModel }}Entity, 0)

	db := global.{{ .DBConst }}.WithContext(ctx).Table({{ .BigHumpModel }}TableName())
	// todo buildQuery
	m.buildQuery(db, filter)

    // 是否查询总数，部分场景下不需要
    if withTotal{
        if err := db.Count(&total).Error; err != nil {
            ceErr := errorutil.NewErrorWrap(err, constant.MSG_NOT_READABLE, "")
            return list, 0, ceErr
        }
    }
    // 分页查询
	if filter.Page != 0 && filter.PageSize != 0 {
		page := filter.Page
		pageSize := filter.PageSize
		db = db.Limit(pageSize).Offset((page - 1) * pageSize)
	}
	err := db.Select(fields).Find(&list).Error
	if err != nil {
		err = errorutil.NewErrorWrap(err , constant.MSG_NOT_READABLE, "")
	}
	return list, total, err
}

func (m {{ .BigHumpModel }}Model) buildQuery(db *gorm.DB, filter *{{ .BigHumpModel }}ListFilter){

	// todo filter
}