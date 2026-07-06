package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

type AdminPermissionRule struct {
	RouteName  string
	ButtonCode string
}

func AdminPermission(routeName, buttonCode string) AdminPermissionRule {
	return AdminPermissionRule{RouteName: routeName, ButtonCode: buttonCode}
}

func RequireAdminPermission(db *gorm.DB, routeName, buttonCode string) gin.HandlerFunc {
	return RequireAnyAdminPermission(db, AdminPermission(routeName, buttonCode))
}

func RequireAnyAdminPermission(db *gorm.DB, rules ...AdminPermissionRule) gin.HandlerFunc {
	normalized := normalizeAdminPermissionRules(rules)
	return func(c *gin.Context) {
		if db == nil || len(normalized) == 0 {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "未配置后台权限规则"))
			c.Abort()
			return
		}
		userID := c.GetUint(CtxUserIDKey)
		if userID == 0 {
			c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "未登录或登录已过期"))
			c.Abort()
			return
		}
		allowed, err := adminUserHasAnyPermission(db, userID, normalized)
		if err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "权限校验失败: "+err.Error()))
			c.Abort()
			return
		}
		if !allowed {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无权限访问"))
			c.Abort()
			return
		}
		c.Next()
	}
}

func normalizeAdminPermissionRules(rules []AdminPermissionRule) []AdminPermissionRule {
	normalized := make([]AdminPermissionRule, 0, len(rules))
	seen := make(map[string]bool, len(rules))
	for _, rule := range rules {
		routeName := strings.TrimSpace(rule.RouteName)
		buttonCode := strings.TrimSpace(rule.ButtonCode)
		if routeName == "" || buttonCode == "" {
			continue
		}
		key := routeName + ":" + buttonCode
		if seen[key] {
			continue
		}
		seen[key] = true
		normalized = append(normalized, AdminPermissionRule{RouteName: routeName, ButtonCode: buttonCode})
	}
	return normalized
}

func adminUserHasAnyPermission(db *gorm.DB, userID uint, rules []AdminPermissionRule) (bool, error) {
	for _, rule := range rules {
		var count int64
		err := db.Table("sys_role_button").
			Joins("JOIN sys_role ON sys_role.id = sys_role_button.role_id").
			Joins("JOIN sys_user_role ON sys_user_role.role_id = sys_role.id AND sys_user_role.user_id = ?", userID).
			Joins("JOIN sys_role_menu ON sys_role_menu.role_id = sys_role_button.role_id AND sys_role_menu.menu_id = sys_role_button.menu_id").
			Joins("JOIN sys_menu ON sys_menu.id = sys_role_button.menu_id").
			Where("sys_menu.route_name = ? AND sys_role_button.button_code = ?", rule.RouteName, rule.ButtonCode).
			Where("sys_role.status IS NULL OR sys_role.status <> ?", "2").
			Count(&count).Error
		if err != nil {
			return false, err
		}
		if count > 0 {
			return true, nil
		}
	}
	return false, nil
}
