package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
	"ai-xcx-admin/internal/service"
)

type SystemMenuHandler struct {
	db *gorm.DB
}

func NewSystemMenuHandler(db *gorm.DB) *SystemMenuHandler {
	return &SystemMenuHandler{db: db}
}

// GetMenuListV2 对应前端 fetchGetMenuListV2，树状分页列表
func (h *SystemMenuHandler) GetMenuListV2(c *gin.Context) {
	current, _ := strconv.Atoi(c.DefaultQuery("current", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "50"))
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 50
	}

	var total int64
	h.db.Model(&model.Menu{}).Where("parent_id = 0").Count(&total)

	var topMenus []model.Menu
	h.db.Where("parent_id = 0").Order("`order` asc").Offset((current - 1) * size).Limit(size).Find(&topMenus)

	var allMenus []model.Menu
	h.db.Order("`order` asc").Find(&allMenus)
	attachChildrenAndButtons(h.db, allMenus)

	tree := filterTopLevel(allMenus, topMenus)

	c.JSON(http.StatusOK, model.Success(gin.H{
		"current": current,
		"size":    size,
		"total":   total,
		"records": tree,
	}))
}

func attachChildrenAndButtons(db *gorm.DB, menus []model.Menu) {
	var allButtons []model.MenuButton
	db.Find(&allButtons)
	buttonsByMenu := make(map[uint][]model.MenuButton)
	for _, b := range allButtons {
		buttonsByMenu[b.MenuID] = append(buttonsByMenu[b.MenuID], b)
	}

	byID := make(map[uint]*model.Menu, len(menus))
	for i := range menus {
		menus[i].Buttons = buttonsByMenu[menus[i].ID]
		byID[menus[i].ID] = &menus[i]
	}
	for i := range menus {
		if menus[i].ParentID == 0 {
			continue
		}
		if parent, ok := byID[menus[i].ParentID]; ok {
			parent.Children = append(parent.Children, menus[i])
		}
	}
}

func filterTopLevel(all []model.Menu, top []model.Menu) []model.Menu {
	byID := make(map[uint]model.Menu, len(all))
	for _, m := range all {
		byID[m.ID] = m
	}
	result := make([]model.Menu, 0, len(top))
	for _, t := range top {
		if full, ok := byID[t.ID]; ok {
			result = append(result, full)
		}
	}
	return result
}

// GetAllPages 对应前端 fetchGetAllPages，返回所有页面组件名，用于菜单表单的 page 下拉框
// 目前维护一份静态清单，对齐 admin-web/src/views 目录下的业务页面
func (h *SystemMenuHandler) GetAllPages(c *gin.Context) {
	pages := append([]string{"home"}, service.ManageRoutePageNames()...)
	c.JSON(http.StatusOK, model.Success(pages))
}

type menuRequest struct {
	ID              uint               `json:"id"`
	ParentID        uint               `json:"parentId"`
	MenuType        string             `json:"menuType" binding:"required"`
	MenuName        string             `json:"menuName" binding:"required"`
	RouteName       string             `json:"routeName" binding:"required"`
	RoutePath       string             `json:"routePath" binding:"required"`
	Component       string             `json:"component"`
	Icon            string             `json:"icon"`
	IconType        string             `json:"iconType"`
	I18nKey         string             `json:"i18nKey"`
	KeepAlive       bool               `json:"keepAlive"`
	Constant        bool               `json:"constant"`
	Order           int                `json:"order"`
	Href            string             `json:"href"`
	HideInMenu      bool               `json:"hideInMenu"`
	ActiveMenu      string             `json:"activeMenu"`
	MultiTab        bool               `json:"multiTab"`
	FixedIndexInTab *int               `json:"fixedIndexInTab"`
	Status          string             `json:"status"`
	Buttons         []model.MenuButton `json:"buttons"`
}

// AddMenu 对应前端 fetchAddMenu
func (h *SystemMenuHandler) AddMenu(c *gin.Context) {
	var req menuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	menu := menuFromRequest(req)
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&menu).Error; err != nil {
			return err
		}
		return saveMenuButtons(tx, menu.ID, req.Buttons)
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "创建菜单失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

// UpdateMenu 对应前端 fetchUpdateMenu
func (h *SystemMenuHandler) UpdateMenu(c *gin.Context) {
	var req menuRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	menu := menuFromRequest(req)
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Menu{}).Where("id = ?", req.ID).Updates(&menu).Error; err != nil {
			return err
		}
		return saveMenuButtons(tx, req.ID, req.Buttons)
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "更新菜单失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func menuFromRequest(req menuRequest) model.Menu {
	return model.Menu{
		ID:              req.ID,
		ParentID:        req.ParentID,
		MenuType:        req.MenuType,
		MenuName:        req.MenuName,
		RouteName:       req.RouteName,
		RoutePath:       req.RoutePath,
		Component:       req.Component,
		Icon:            req.Icon,
		IconType:        req.IconType,
		I18nKey:         req.I18nKey,
		KeepAlive:       req.KeepAlive,
		Constant:        req.Constant,
		Order:           req.Order,
		Href:            req.Href,
		HideInMenu:      req.HideInMenu,
		ActiveMenu:      req.ActiveMenu,
		MultiTab:        req.MultiTab,
		FixedIndexInTab: req.FixedIndexInTab,
		Status:          pkg.StrPtr(req.Status),
	}
}

func saveMenuButtons(tx *gorm.DB, menuID uint, buttons []model.MenuButton) error {
	if err := tx.Where("menu_id = ?", menuID).Delete(&model.MenuButton{}).Error; err != nil {
		return err
	}
	for _, b := range buttons {
		if err := tx.Create(&model.MenuButton{MenuID: menuID, Code: b.Code, Desc: b.Desc}).Error; err != nil {
			return err
		}
	}
	return nil
}

// DeleteMenu 对应前端 fetchDeleteMenu，支持批量
func (h *SystemMenuHandler) DeleteMenu(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&model.Menu{}, req.IDs).Error; err != nil {
			return err
		}
		if err := tx.Where("menu_id IN ?", req.IDs).Delete(&model.MenuButton{}).Error; err != nil {
			return err
		}
		if err := tx.Where("menu_id IN ?", req.IDs).Delete(&model.RoleMenu{}).Error; err != nil {
			return err
		}
		return tx.Where("menu_id IN ?", req.IDs).Delete(&model.RoleButton{}).Error
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "删除菜单失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}
