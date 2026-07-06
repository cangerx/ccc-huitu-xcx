package service

import (
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
)

type seedMenu struct {
	MenuType   string
	MenuName   string
	ParentName string
	RouteName  string
	RoutePath  string
	Component  string
	Icon       string
	I18nKey    string
	Order      int
	KeepAlive  bool
	HideInMenu bool
	ActiveMenu string
	Buttons    []model.MenuButton
}

func ManageRoutePageNames() []string {
	pages := make([]string, 0, len(defaultManagePages()))
	for _, item := range defaultManagePages() {
		pages = append(pages, item.RouteName)
	}
	return pages
}

func ManageRouteGroupNames() []string {
	pages := make([]string, 0, len(defaultManageGroups()))
	for _, item := range defaultManageGroups() {
		pages = append(pages, item.RouteName)
	}
	return pages
}

func defaultManageMenus() []seedMenu {
	menus := make([]seedMenu, 0, len(defaultManageGroups())+len(defaultManagePages()))
	menus = append(menus, defaultManageGroups()...)
	menus = append(menus, defaultManagePages()...)
	return menus
}

func requiredManagePages() []seedMenu {
	pages := make([]seedMenu, 0)
	for _, item := range defaultManageMenus() {
		if len(item.Buttons) == 0 {
			continue
		}
		pages = append(pages, item)
	}
	return pages
}

func requiredManageRouteNames() []string {
	pages := make([]string, 0, len(requiredManagePages()))
	for _, item := range requiredManagePages() {
		pages = append(pages, item.RouteName)
	}
	return pages
}

func SeedSystemMenus(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		manage, err := upsertManageRoot(tx)
		if err != nil {
			return err
		}
		groups := make(map[string]*model.Menu)
		for _, item := range defaultManageGroups() {
			group, err := upsertManageMenu(tx, manage.ID, item)
			if err != nil {
				return err
			}
			groups[item.RouteName] = group
		}
		for _, item := range defaultManagePages() {
			parentID := manage.ID
			if strings.TrimSpace(item.ParentName) != "" {
				group, ok := groups[item.ParentName]
				if ok {
					parentID = group.ID
				}
			}
			menu, err := upsertManageMenu(tx, parentID, item)
			if err != nil {
				return err
			}
			if err := replaceSeedButtons(tx, menu.ID, item.Buttons); err != nil {
				return err
			}
		}
		return grantSuperRoleMenus(tx)
	})
}

func upsertManageRoot(tx *gorm.DB) (*model.Menu, error) {
	root := model.Menu{
		MenuType:   "1",
		MenuName:   "系统管理",
		RouteName:  "manage",
		RoutePath:  "/manage",
		Component:  "layout.base",
		Icon:       "carbon:cloud-service-management",
		IconType:   "1",
		I18nKey:    "route.manage",
		Order:      9,
		HideInMenu: true,
		Status:     pkg.StrPtr("1"),
	}
	var saved model.Menu
	err := tx.Where("route_name = ?", root.RouteName).First(&saved).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := tx.Create(&root).Error; err != nil {
			return nil, err
		}
		return &root, nil
	}
	if err != nil {
		return nil, err
	}
	updates := map[string]any{
		"menu_type":    root.MenuType,
		"menu_name":    root.MenuName,
		"route_path":   root.RoutePath,
		"component":    root.Component,
		"icon":         root.Icon,
		"icon_type":    root.IconType,
		"i18n_key":     root.I18nKey,
		"order":        root.Order,
		"hide_in_menu": root.HideInMenu,
		"status":       root.Status,
	}
	if err := tx.Model(&model.Menu{}).Where("id = ?", saved.ID).Updates(updates).Error; err != nil {
		return nil, err
	}
	if err := tx.First(&saved, saved.ID).Error; err != nil {
		return nil, err
	}
	return &saved, nil
}

func upsertManageMenu(tx *gorm.DB, parentID uint, item seedMenu) (*model.Menu, error) {
	menu := model.Menu{
		ParentID:   parentID,
		MenuType:   defaultMenuType(item.MenuType),
		MenuName:   item.MenuName,
		RouteName:  item.RouteName,
		RoutePath:  item.RoutePath,
		Component:  item.Component,
		Icon:       item.Icon,
		IconType:   "1",
		I18nKey:    item.I18nKey,
		Order:      item.Order,
		KeepAlive:  item.KeepAlive,
		HideInMenu: item.HideInMenu,
		ActiveMenu: item.ActiveMenu,
		Status:     pkg.StrPtr("1"),
	}
	var saved model.Menu
	err := tx.Where("route_name = ?", item.RouteName).First(&saved).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := tx.Create(&menu).Error; err != nil {
			return nil, err
		}
		return &menu, nil
	}
	if err != nil {
		return nil, err
	}
	updates := map[string]any{
		"parent_id":          parentID,
		"menu_type":          menu.MenuType,
		"menu_name":          menu.MenuName,
		"route_path":         menu.RoutePath,
		"component":          menu.Component,
		"icon":               menu.Icon,
		"icon_type":          menu.IconType,
		"i18n_key":           menu.I18nKey,
		"order":              menu.Order,
		"keep_alive":         menu.KeepAlive,
		"hide_in_menu":       menu.HideInMenu,
		"active_menu":        menu.ActiveMenu,
		"status":             menu.Status,
		"fixed_index_in_tab": menu.FixedIndexInTab,
	}
	if err := tx.Model(&model.Menu{}).Where("id = ?", saved.ID).Updates(updates).Error; err != nil {
		return nil, err
	}
	if err := tx.First(&saved, saved.ID).Error; err != nil {
		return nil, err
	}
	return &saved, nil
}

func defaultMenuType(menuType string) string {
	if strings.TrimSpace(menuType) != "" {
		return strings.TrimSpace(menuType)
	}
	return "2"
}

func replaceSeedButtons(tx *gorm.DB, menuID uint, buttons []model.MenuButton) error {
	if err := tx.Where("menu_id = ?", menuID).Delete(&model.MenuButton{}).Error; err != nil {
		return err
	}
	for _, button := range buttons {
		if err := tx.Create(&model.MenuButton{MenuID: menuID, Code: button.Code, Desc: button.Desc}).Error; err != nil {
			return err
		}
	}
	return nil
}

func grantSuperRoleMenus(tx *gorm.DB) error {
	var role model.Role
	err := tx.Where("role_code = ?", "R_SUPER").First(&role).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	var menus []model.Menu
	if err := tx.Find(&menus).Error; err != nil {
		return err
	}
	for _, menu := range menus {
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.RoleMenu{RoleID: role.ID, MenuID: menu.ID}).Error; err != nil {
			return err
		}
	}
	var buttons []model.MenuButton
	if err := tx.Find(&buttons).Error; err != nil {
		return err
	}
	for _, button := range buttons {
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.RoleButton{
			RoleID:     role.ID,
			MenuID:     button.MenuID,
			ButtonCode: button.Code,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func defaultManageGroups() []seedMenu {
	return []seedMenu{
		{MenuType: "1", MenuName: "账号权限", RouteName: "manage_system", RoutePath: "/manage/system", Icon: "carbon:user-admin", I18nKey: "route.manage_system", Order: 1},
		{MenuType: "1", MenuName: "用户资产", RouteName: "manage_user_ops", RoutePath: "/manage/user-ops", Icon: "carbon:user-profile", I18nKey: "route.manage_user_ops", Order: 2},
		{MenuType: "1", MenuName: "内容运营", RouteName: "manage_content", RoutePath: "/manage/content", Icon: "carbon:inventory-management", I18nKey: "route.manage_content", Order: 3},
		{MenuType: "1", MenuName: "商业支付", RouteName: "manage_commerce", RoutePath: "/manage/commerce", Icon: "carbon:shopping-cart", I18nKey: "route.manage_commerce", Order: 4},
		{MenuType: "1", MenuName: "AI任务", RouteName: "manage_ai_ops", RoutePath: "/manage/ai-ops", Icon: "carbon:machine-learning-model", I18nKey: "route.manage_ai_ops", Order: 5},
		{MenuType: "1", MenuName: "增长反馈", RouteName: "manage_growth", RoutePath: "/manage/growth", Icon: "carbon:chart-relationship", I18nKey: "route.manage_growth", Order: 6},
		{MenuType: "1", MenuName: "系统配置", RouteName: "manage_config", RoutePath: "/manage/config", Icon: "carbon:settings-adjust", I18nKey: "route.manage_config", Order: 7},
		{MenuType: "1", MenuName: "运维审计", RouteName: "manage_ops", RoutePath: "/manage/ops", Icon: "carbon:operations-record", I18nKey: "route.manage_ops", Order: 8},
	}
}

func defaultManagePages() []seedMenu {
	return []seedMenu{
		{ParentName: "manage_system", MenuName: "用户管理", RouteName: "manage_user", RoutePath: "/manage/user", Component: "view.manage_user", Icon: "ic:round-manage-accounts", I18nKey: "route.manage_user", Order: 1, Buttons: crudButtons()},
		{ParentName: "manage_system", MenuName: "角色管理", RouteName: "manage_role", RoutePath: "/manage/role", Component: "view.manage_role", Icon: "carbon:user-role", I18nKey: "route.manage_role", Order: 2, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "add", Desc: "新增"}, {Code: "edit", Desc: "编辑"}, {Code: "delete", Desc: "删除"}, {Code: "menuAuth", Desc: "菜单授权"}, {Code: "buttonAuth", Desc: "按钮授权"}}},
		{ParentName: "manage_system", MenuName: "菜单管理", RouteName: "manage_menu", RoutePath: "/manage/menu", Component: "view.manage_menu", Icon: "material-symbols:route", I18nKey: "route.manage_menu", Order: 3, KeepAlive: true, Buttons: crudButtons()},
		{ParentName: "manage_user_ops", MenuName: "C端用户", RouteName: "manage_app-user", RoutePath: "/manage/app-user", Component: "view.manage_app-user", Icon: "carbon:user-profile", I18nKey: "route.manage_app-user", Order: 1, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "status", Desc: "启停"}}},
		{ParentName: "manage_user_ops", MenuName: "用户详情", RouteName: "manage_user-detail", RoutePath: "/manage/user-detail/:id", Component: "view.manage_user-detail", I18nKey: "route.manage_user-detail", Order: 2, HideInMenu: true, ActiveMenu: "manage_app-user", Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "pointsAdjust", Desc: "算力调整"}, {Code: "export", Desc: "导出"}}},
		{ParentName: "manage_user_ops", MenuName: "算力流水", RouteName: "manage_points-ledger", RoutePath: "/manage/points-ledger", Component: "view.manage_points-ledger", Icon: "carbon:data-vis-4", I18nKey: "route.manage_points-ledger", Order: 3, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "export", Desc: "导出"}, {Code: "reconcile", Desc: "余额校准"}}},
		{ParentName: "manage_user_ops", MenuName: "用户会员", RouteName: "manage_membership", RoutePath: "/manage/membership", Component: "view.manage_membership", Icon: "carbon:user-certification", I18nKey: "route.manage_membership", Order: 4, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "syncExpired", Desc: "同步过期"}}},
		{ParentName: "manage_user_ops", MenuName: "作品资产", RouteName: "manage_asset", RoutePath: "/manage/asset", Component: "view.manage_asset", Icon: "carbon:media-library", I18nKey: "route.manage_asset", Order: 5, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "export", Desc: "导出"}, {Code: "cleanup", Desc: "清理"}, {Code: "delete", Desc: "删除"}, {Code: "restore", Desc: "恢复"}, {Code: "audit", Desc: "审核"}}},
		{ParentName: "manage_content", MenuName: "工具配置", RouteName: "manage_tool", RoutePath: "/manage/tool", Component: "view.manage_tool", Icon: "carbon:tools", I18nKey: "route.manage_tool", Order: 1, Buttons: crudButtons()},
		{ParentName: "manage_content", MenuName: "模板配置", RouteName: "manage_template", RoutePath: "/manage/template", Component: "view.manage_template", Icon: "material-symbols:dashboard-customize-outline", I18nKey: "route.manage_template", Order: 2, Buttons: crudButtons()},
		{ParentName: "manage_commerce", MenuName: "VIP套餐", RouteName: "manage_vip-plan", RoutePath: "/manage/vip-plan", Component: "view.manage_vip-plan", Icon: "mdi:crown-outline", I18nKey: "route.manage_vip-plan", Order: 1, Buttons: crudButtons()},
		{ParentName: "manage_commerce", MenuName: "VIP订单", RouteName: "manage_vip-order", RoutePath: "/manage/vip-order", Component: "view.manage_vip-order", Icon: "material-symbols:receipt-long-outline", I18nKey: "route.manage_vip-order", Order: 2, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "export", Desc: "导出"}, {Code: "closeExpired", Desc: "关闭超时订单"}, {Code: "syncPayment", Desc: "同步支付状态"}, {Code: "reconcilePayment", Desc: "批量支付对账"}, {Code: "refund", Desc: "订单退款"}, {Code: "syncRefund", Desc: "同步退款状态"}}},
		{ParentName: "manage_commerce", MenuName: "支付配置", RouteName: "manage_payment-config", RoutePath: "/manage/payment-config", Component: "view.manage_payment-config", Icon: "carbon:wallet", I18nKey: "route.manage_payment-config", Order: 3, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "edit", Desc: "编辑"}, {Code: "test", Desc: "测试"}}},
		{ParentName: "manage_ai_ops", MenuName: "AI渠道", RouteName: "manage_ai-provider", RoutePath: "/manage/ai-provider", Component: "view.manage_ai-provider", Icon: "carbon:cloud-service-management", I18nKey: "route.manage_ai-provider", Order: 1, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "add", Desc: "新增"}, {Code: "edit", Desc: "编辑"}, {Code: "delete", Desc: "删除"}, {Code: "test", Desc: "测试调用"}, {Code: "healthCheck", Desc: "健康检查"}, {Code: "models", Desc: "获取模型"}}},
		{ParentName: "manage_ai_ops", MenuName: "AI任务", RouteName: "manage_ai-task", RoutePath: "/manage/ai-task", Component: "view.manage_ai-task", Icon: "material-symbols:task-alt", I18nKey: "route.manage_ai-task", Order: 2, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "refund", Desc: "人工退款"}, {Code: "retry", Desc: "人工重试"}}},
		{ParentName: "manage_ai_ops", MenuName: "调用日志", RouteName: "manage_provider-call-log", RoutePath: "/manage/provider-call-log", Component: "view.manage_provider-call-log", Icon: "carbon:activity", I18nKey: "route.manage_provider-call-log", Order: 3, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}}},
		{ParentName: "manage_growth", MenuName: "用户反馈", RouteName: "manage_feedback", RoutePath: "/manage/feedback", Component: "view.manage_feedback", Icon: "material-symbols:feedback-outline", I18nKey: "route.manage_feedback", Order: 1, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "handle", Desc: "处理"}, {Code: "retrySubscribe", Desc: "订阅补偿"}}},
		{ParentName: "manage_growth", MenuName: "邀请关系", RouteName: "manage_invite", RoutePath: "/manage/invite", Component: "view.manage_invite", Icon: "carbon:connect", I18nKey: "route.manage_invite", Order: 2, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "export", Desc: "导出"}}},
		{ParentName: "manage_growth", MenuName: "邀请奖励", RouteName: "manage_invite-reward-rule", RoutePath: "/manage/invite-reward-rule", Component: "view.manage_invite-reward-rule", Icon: "carbon:rule", I18nKey: "route.manage_invite-reward-rule", Order: 3, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "edit", Desc: "编辑"}}},
		{ParentName: "manage_config", MenuName: "小程序配置", RouteName: "manage_miniapp-config", RoutePath: "/manage/miniapp-config", Component: "view.manage_miniapp-config", Icon: "carbon:application-mobile", I18nKey: "route.manage_miniapp-config", Order: 1, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "edit", Desc: "编辑"}, {Code: "test", Desc: "测试"}}},
		{ParentName: "manage_config", MenuName: "存储配置", RouteName: "manage_storage-config", RoutePath: "/manage/storage-config", Component: "view.manage_storage-config", Icon: "carbon:cloud-upload", I18nKey: "route.manage_storage-config", Order: 2, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "edit", Desc: "编辑"}, {Code: "test", Desc: "检查"}}},
		{ParentName: "manage_config", MenuName: "系统设置", RouteName: "manage_system-setting", RoutePath: "/manage/system-setting", Component: "view.manage_system-setting", Icon: "carbon:settings-adjust", I18nKey: "route.manage_system-setting", Order: 3, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "edit", Desc: "编辑"}, {Code: "test", Desc: "检查"}}},
		{ParentName: "manage_ops", MenuName: "审计日志", RouteName: "manage_audit-log", RoutePath: "/manage/audit-log", Component: "view.manage_audit-log", Icon: "carbon:document-audit", I18nKey: "route.manage_audit-log", Order: 1, Buttons: []model.MenuButton{{Code: "query", Desc: "查询"}, {Code: "export", Desc: "导出"}, {Code: "cleanup", Desc: "清理"}}},
	}
}

func crudButtons() []model.MenuButton {
	return []model.MenuButton{
		{Code: "query", Desc: "查询"},
		{Code: "add", Desc: "新增"},
		{Code: "edit", Desc: "编辑"},
		{Code: "delete", Desc: "删除"},
	}
}
