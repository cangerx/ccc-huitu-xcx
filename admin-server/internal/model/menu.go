package model

import "time"

// Menu 对齐前端 Api.SystemManage.Menu 契约（菜单管理页面用）
type Menu struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	ParentID  uint   `gorm:"default:0" json:"parentId"`
	MenuType  string `gorm:"size:8;default:2" json:"menuType"` // '1'目录 '2'菜单
	MenuName  string `gorm:"size:64" json:"menuName"`
	RouteName string `gorm:"uniqueIndex;size:64" json:"routeName"`
	RoutePath string `gorm:"size:128" json:"routePath"`
	Component string `gorm:"size:128" json:"component"`
	Icon      string `gorm:"size:64" json:"icon"`
	IconType  string `gorm:"size:8;default:1" json:"iconType"` // '1'iconify '2'本地

	// MenuPropsOfRoute：对齐前端路由 meta
	I18nKey         string `gorm:"size:64" json:"i18nKey"`
	KeepAlive       bool   `gorm:"default:false" json:"keepAlive"`
	Constant        bool   `gorm:"default:false" json:"constant"`
	Order           int    `gorm:"default:0" json:"order"`
	Href            string `gorm:"size:255" json:"href"`
	HideInMenu      bool   `gorm:"default:false" json:"hideInMenu"`
	ActiveMenu      string `gorm:"size:64" json:"activeMenu"`
	MultiTab        bool   `gorm:"default:false" json:"multiTab"`
	FixedIndexInTab *int   `json:"fixedIndexInTab"`
	Query           string `gorm:"type:text" json:"query,omitempty"` // JSON数组字符串，前端 {key,value}[]

	Status    *string   `gorm:"size:8;default:1" json:"status"` // '1'启用 '2'停用，未设置时序列化为 null
	CreateBy  string    `gorm:"size:64" json:"createBy"`
	UpdateBy  string    `gorm:"size:64" json:"updateBy"`
	CreatedAt time.Time `json:"createTime"`
	UpdatedAt time.Time `json:"updateTime"`

	Buttons  []MenuButton `gorm:"-" json:"buttons,omitempty"`
	Children []Menu       `gorm:"-" json:"children,omitempty"`
}

func (Menu) TableName() string {
	return "sys_menu"
}

// MenuButton 菜单下可配置的按钮定义，对应前端 Api.SystemManage.MenuButton
type MenuButton struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	MenuID uint   `gorm:"index" json:"menuId"`
	Code   string `gorm:"size:64" json:"code"`
	Desc   string `gorm:"size:128" json:"desc"`
}

func (MenuButton) TableName() string {
	return "sys_menu_button"
}

// MenuTree 角色-菜单授权弹窗用的树结构，对应前端 Api.SystemManage.MenuTree
type MenuTree struct {
	ID       uint       `json:"id"`
	Label    string     `json:"label"`
	PID      uint       `json:"pId"`
	Children []MenuTree `json:"children,omitempty"`
}

// MenuRoute 前端动态路由消费结构（VITE_AUTH_ROUTE_MODE=dynamic 时使用），对应 Api.Route.MenuRoute
type MenuRoute struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Path      string      `json:"path"`
	Component string      `json:"component,omitempty"`
	Meta      RouteMeta   `json:"meta"`
	Children  []MenuRoute `json:"children,omitempty"`
}

type RouteMeta struct {
	Title           string `json:"title"`
	I18nKey         string `json:"i18nKey,omitempty"`
	Icon            string `json:"icon,omitempty"`
	Order           int    `json:"order,omitempty"`
	KeepAlive       bool   `json:"keepAlive,omitempty"`
	Constant        bool   `json:"constant,omitempty"`
	Href            string `json:"href,omitempty"`
	HideInMenu      bool   `json:"hideInMenu,omitempty"`
	ActiveMenu      string `json:"activeMenu,omitempty"`
	MultiTab        bool   `json:"multiTab,omitempty"`
	FixedIndexInTab *int   `json:"fixedIndexInTab,omitempty"`
}
