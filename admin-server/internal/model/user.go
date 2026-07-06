package model

import "time"

// User 对齐前端 Api.SystemManage.User 契约
type User struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Username   string    `gorm:"uniqueIndex;size:64" json:"userName"`
	Password   string    `gorm:"size:255" json:"-"`
	UserGender *string   `gorm:"size:8" json:"userGender"` // '1'男 '2'女，未设置时序列化为 null 而不是空字符串
	Nickname   string    `gorm:"size:64" json:"nickName"`
	UserPhone  string    `gorm:"size:32" json:"userPhone"`
	UserEmail  string    `gorm:"size:128" json:"userEmail"`
	Avatar     string    `gorm:"size:255" json:"avatar"`
	Points     int64     `gorm:"default:0" json:"points"` // 算力余额，AI生成任务消耗
	Status     *string   `gorm:"size:8;default:1" json:"status"` // '1'启用 '2'停用，未设置时序列化为 null
	CreateBy   string    `gorm:"size:64" json:"createBy"`
	UpdateBy   string    `gorm:"size:64" json:"updateBy"`
	CreatedAt  time.Time `json:"createTime"`
	UpdatedAt  time.Time `json:"updateTime"`

	Roles []string `gorm:"-" json:"userRoles"` // 从 casbin/sys_user_role 查出来，不落表
}

func (User) TableName() string {
	return "sys_user"
}
