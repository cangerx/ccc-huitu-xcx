package model

import "time"

// Role 对齐前端 Api.SystemManage.Role 契约
type Role struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	RoleName  string    `gorm:"size:64" json:"roleName"`
	RoleCode  string    `gorm:"size:64;uniqueIndex" json:"roleCode"`
	RoleDesc  string    `gorm:"size:255" json:"roleDesc"`
	Status    *string   `gorm:"size:8;default:1" json:"status"` // '1'启用 '2'停用，未设置时序列化为 null
	CreateBy  string    `gorm:"size:64" json:"createBy"`
	UpdateBy  string    `gorm:"size:64" json:"updateBy"`
	CreatedAt time.Time `json:"createTime"`
	UpdatedAt time.Time `json:"updateTime"`
}

func (Role) TableName() string {
	return "sys_role"
}

// UserRole 用户-角色关联表。casbin的g策略是这张表的运行时缓存/查询入口，
// 写操作必须同时更新本表和casbin策略，保持两者一致（由service层负责）。
type UserRole struct {
	UserID uint `gorm:"primaryKey" json:"userId"`
	RoleID uint `gorm:"primaryKey" json:"roleId"`
}

func (UserRole) TableName() string {
	return "sys_user_role"
}

// RoleMenu 角色-菜单授权关联表，决定该角色能看到哪些菜单
type RoleMenu struct {
	RoleID uint `gorm:"primaryKey" json:"roleId"`
	MenuID uint `gorm:"primaryKey" json:"menuId"`
}

func (RoleMenu) TableName() string {
	return "sys_role_menu"
}

// RoleButton 角色-按钮授权关联表，决定该角色在某个菜单下能操作哪些按钮
type RoleButton struct {
	RoleID     uint   `gorm:"primaryKey" json:"roleId"`
	MenuID     uint   `gorm:"primaryKey" json:"menuId"`
	ButtonCode string `gorm:"primaryKey;size:64" json:"buttonCode"`
}

func (RoleButton) TableName() string {
	return "sys_role_button"
}
