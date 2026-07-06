package handler

import (
	"fmt"

	"github.com/casbin/casbin/v3"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/middleware"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
)

const middlewareUserIDKey = middleware.CtxUserIDKey

func fmtUint(v uint) string {
	return pkg.FmtUint(v)
}

func loadUserPermissions(db *gorm.DB, enforcer *casbin.Enforcer, userID uint) (roles []string, buttons []string) {
	roles, _ = enforcer.GetRolesForUser(fmtUint(userID))
	if roles == nil {
		roles = []string{}
	}
	if len(roles) == 0 {
		return roles, []string{}
	}

	var roleIDs []uint
	if err := db.Model(&model.Role{}).Where("role_code IN ?", roles).Pluck("id", &roleIDs).Error; err != nil || len(roleIDs) == 0 {
		return roles, []string{}
	}

	var records []model.RoleButton
	if err := db.Where("role_id IN ?", roleIDs).Find(&records).Error; err != nil || len(records) == 0 {
		return roles, []string{}
	}

	menuIDs := make([]uint, 0, len(records))
	for _, record := range records {
		menuIDs = append(menuIDs, record.MenuID)
	}
	var menus []model.Menu
	_ = db.Select("id", "route_name").Where("id IN ?", menuIDs).Find(&menus).Error
	routeByMenuID := make(map[uint]string, len(menus))
	for _, menu := range menus {
		routeByMenuID[menu.ID] = menu.RouteName
	}

	seen := make(map[string]bool, len(records)*2)
	buttons = make([]string, 0, len(records)*2)
	add := func(code string) {
		if code == "" || seen[code] {
			return
		}
		seen[code] = true
		buttons = append(buttons, code)
	}
	for _, record := range records {
		add(record.ButtonCode)
		if routeName := routeByMenuID[record.MenuID]; routeName != "" {
			add(fmt.Sprintf("%s:%s", routeName, record.ButtonCode))
		}
	}
	return roles, buttons
}
