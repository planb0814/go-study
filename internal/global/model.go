package global

import "time"

type GIN_MODEL struct {
	ID uint `json:"id" form:"id" gorm:"primarykey column:id"` // 主键ID
}

type GIN_MODEL_USER struct {
	Id     int `json:"id" form:"id" gorm:"primarykey column:id"`     // 主键ID
	UserId int `json:"user_id" form:"user_id" gorm:"column:user_id"` // 用户ID
}

type GIN_COMMON_ID_MODEL struct {
	ID int `json:"id" gorm:"column:id;primarykey"` // 主键ID
}

type GIN_COMMON_MODEL struct {
	ID         int        `json:"id" gorm:"column:id;primarykey"`        // 主键ID
	IsDeleted  int        `json:"is_deleted" gorm:"column:is_deleted"`   // 是否删除 1：是 0：否
	CreateTime time.Time  `json:"create_time" gorm:"column:create_time"` // 创建时间
	UpdateTime time.Time  `json:"update_time" gorm:"column:update_time"` // 更新时间
	DeleteTime *time.Time `json:"delete_time" gorm:"column:delete_time"` // 删除时间
}
