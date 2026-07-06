package handler

import (
	"net/http"
	"sort"
	"strconv"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

type RouteHandler struct {
	db       *gorm.DB
	enforcer *casbin.Enforcer
}

func NewRouteHandler(db *gorm.DB, enforcer *casbin.Enforcer) *RouteHandler {
	return &RouteHandler{db: db, enforcer: enforcer}
}

// GetConstantRoutes 对应前端 fetchGetConstantRoutes，返回登录页等所有人可见的常量路由，无需鉴权
func (h *RouteHandler) GetConstantRoutes(c *gin.Context) {
	var menus []model.Menu
	h.db.Where("constant = ?", true).Order("`order` asc").Find(&menus)
	c.JSON(http.StatusOK, model.Success(buildRouteTree(menus, 0)))
}

// GetUserRoutes 对应前端 fetchGetUserRoutes，按当前用户角色的 sys_role_menu 授权过滤菜单，返回 { routes, home }
// 仅在 VITE_AUTH_ROUTE_MODE=dynamic 时前端才会调用；static 模式下前端本地维护路由树，此接口不影响菜单展示。
func (h *RouteHandler) GetUserRoutes(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	roles, _ := h.enforcer.GetRolesForUser(fmtUint(userID))

	visible := visibleMenusForRoles(h.db, roles)

	c.JSON(http.StatusOK, model.Success(gin.H{
		"routes": buildRouteTree(visible, 0),
		"home":   "home",
	}))
}

// IsRouteExist 对应前端 fetchIsRouteExist
func (h *RouteHandler) IsRouteExist(c *gin.Context) {
	routeName := c.Query("routeName")
	var count int64
	h.db.Model(&model.Menu{}).Where("route_name = ?", routeName).Count(&count)
	c.JSON(http.StatusOK, model.Success(count > 0))
}

// visibleMenusForRoles 查出角色对应的 sys_role_menu 授权菜单ID集合，取并集后过滤菜单
func visibleMenusForRoles(db *gorm.DB, roleCodes []string) []model.Menu {
	if len(roleCodes) == 0 {
		return nil
	}

	var roleIDs []uint
	db.Model(&model.Role{}).Where("role_code IN ?", roleCodes).Pluck("id", &roleIDs)
	if len(roleIDs) == 0 {
		return nil
	}

	var menuIDs []uint
	db.Model(&model.RoleMenu{}).Where("role_id IN ?", roleIDs).Distinct("menu_id").Pluck("menu_id", &menuIDs)
	if len(menuIDs) == 0 {
		return nil
	}

	var menus []model.Menu
	db.Where("id IN ?", menuIDs).Order("`order` asc").Find(&menus)
	return includeParentMenus(db, menus)
}

func includeParentMenus(db *gorm.DB, menus []model.Menu) []model.Menu {
	if len(menus) == 0 {
		return menus
	}
	byID := make(map[uint]model.Menu, len(menus))
	parentIDs := make([]uint, 0)
	for _, menu := range menus {
		byID[menu.ID] = menu
		if menu.ParentID > 0 {
			if _, ok := byID[menu.ParentID]; !ok {
				parentIDs = append(parentIDs, menu.ParentID)
			}
		}
	}
	for len(parentIDs) > 0 {
		var parents []model.Menu
		db.Where("id IN ?", parentIDs).Find(&parents)
		parentIDs = parentIDs[:0]
		for _, parent := range parents {
			if _, ok := byID[parent.ID]; ok {
				continue
			}
			byID[parent.ID] = parent
			if parent.ParentID > 0 {
				if _, ok := byID[parent.ParentID]; !ok {
					parentIDs = append(parentIDs, parent.ParentID)
				}
			}
		}
	}
	result := make([]model.Menu, 0, len(byID))
	for _, menu := range byID {
		result = append(result, menu)
	}
	sortMenus(result)
	return result
}

func buildRouteTree(menus []model.Menu, parentID uint) []model.MenuRoute {
	var result []model.MenuRoute
	for _, m := range menus {
		if m.ParentID != parentID {
			continue
		}
		route := model.MenuRoute{
			ID:        strconv.FormatUint(uint64(m.ID), 10),
			Name:      m.RouteName,
			Path:      m.RoutePath,
			Component: m.Component,
			Meta: model.RouteMeta{
				Title:           m.MenuName,
				I18nKey:         m.I18nKey,
				Icon:            m.Icon,
				Order:           m.Order,
				KeepAlive:       m.KeepAlive,
				Constant:        m.Constant,
				Href:            m.Href,
				HideInMenu:      m.HideInMenu,
				ActiveMenu:      m.ActiveMenu,
				MultiTab:        m.MultiTab,
				FixedIndexInTab: m.FixedIndexInTab,
			},
		}
		route.Children = buildRouteTree(menus, m.ID)
		result = append(result, route)
	}
	return result
}

func sortMenus(menus []model.Menu) {
	sort.SliceStable(menus, func(i, j int) bool {
		if menus[i].ParentID != menus[j].ParentID {
			return menus[i].ParentID < menus[j].ParentID
		}
		if menus[i].Order != menus[j].Order {
			return menus[i].Order < menus[j].Order
		}
		return menus[i].ID < menus[j].ID
	})
}
