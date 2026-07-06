package service

import (
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
)

func TestDefaultManageMenusIncludeConfigPages(t *testing.T) {
	expected := map[string]struct {
		menuName  string
		parent    string
		path      string
		component string
		i18nKey   string
		buttons   []string
	}{
		"manage_miniapp-config": {
			menuName:  "小程序配置",
			parent:    "manage_config",
			path:      "/manage/miniapp-config",
			component: "view.manage_miniapp-config",
			i18nKey:   "route.manage_miniapp-config",
			buttons:   []string{"query", "edit", "test"},
		},
		"manage_payment-config": {
			menuName:  "支付配置",
			parent:    "manage_commerce",
			path:      "/manage/payment-config",
			component: "view.manage_payment-config",
			i18nKey:   "route.manage_payment-config",
			buttons:   []string{"query", "edit", "test"},
		},
		"manage_storage-config": {
			menuName:  "存储配置",
			parent:    "manage_config",
			path:      "/manage/storage-config",
			component: "view.manage_storage-config",
			i18nKey:   "route.manage_storage-config",
			buttons:   []string{"query", "edit", "test"},
		},
		"manage_system-setting": {
			menuName:  "系统设置",
			parent:    "manage_config",
			path:      "/manage/system-setting",
			component: "view.manage_system-setting",
			i18nKey:   "route.manage_system-setting",
			buttons:   []string{"query", "edit", "test"},
		},
		"manage_user-detail": {
			menuName:  "用户详情",
			parent:    "manage_user_ops",
			path:      "/manage/user-detail/:id",
			component: "view.manage_user-detail",
			i18nKey:   "route.manage_user-detail",
			buttons:   []string{"query", "pointsAdjust", "export"},
		},
		"manage_membership": {
			menuName:  "用户会员",
			parent:    "manage_user_ops",
			path:      "/manage/membership",
			component: "view.manage_membership",
			i18nKey:   "route.manage_membership",
			buttons:   []string{"query", "syncExpired"},
		},
		"manage_points-ledger": {
			menuName:  "算力流水",
			parent:    "manage_user_ops",
			path:      "/manage/points-ledger",
			component: "view.manage_points-ledger",
			i18nKey:   "route.manage_points-ledger",
			buttons:   []string{"query", "export", "reconcile"},
		},
		"manage_ai-task": {
			menuName:  "AI任务",
			parent:    "manage_ai_ops",
			path:      "/manage/ai-task",
			component: "view.manage_ai-task",
			i18nKey:   "route.manage_ai-task",
			buttons:   []string{"query", "refund", "retry"},
		},
		"manage_ai-provider": {
			menuName:  "AI渠道",
			parent:    "manage_ai_ops",
			path:      "/manage/ai-provider",
			component: "view.manage_ai-provider",
			i18nKey:   "route.manage_ai-provider",
			buttons:   []string{"query", "add", "edit", "delete", "test", "healthCheck", "models"},
		},
		"manage_vip-order": {
			menuName:  "VIP订单",
			parent:    "manage_commerce",
			path:      "/manage/vip-order",
			component: "view.manage_vip-order",
			i18nKey:   "route.manage_vip-order",
			buttons:   []string{"query", "export", "closeExpired", "syncPayment", "reconcilePayment", "refund", "syncRefund"},
		},
		"manage_invite": {
			menuName:  "邀请关系",
			parent:    "manage_growth",
			path:      "/manage/invite",
			component: "view.manage_invite",
			i18nKey:   "route.manage_invite",
			buttons:   []string{"query", "export"},
		},
		"manage_feedback": {
			menuName:  "用户反馈",
			parent:    "manage_growth",
			path:      "/manage/feedback",
			component: "view.manage_feedback",
			i18nKey:   "route.manage_feedback",
			buttons:   []string{"query", "handle", "retrySubscribe"},
		},
		"manage_audit-log": {
			menuName:  "审计日志",
			parent:    "manage_ops",
			path:      "/manage/audit-log",
			component: "view.manage_audit-log",
			i18nKey:   "route.manage_audit-log",
			buttons:   []string{"query", "export", "cleanup"},
		},
		"manage_asset": {
			menuName:  "作品资产",
			parent:    "manage_user_ops",
			path:      "/manage/asset",
			component: "view.manage_asset",
			i18nKey:   "route.manage_asset",
			buttons:   []string{"query", "export", "cleanup", "delete", "restore", "audit"},
		},
	}

	found := map[string]seedMenu{}
	for _, item := range defaultManageMenus() {
		if _, ok := expected[item.RouteName]; ok {
			found[item.RouteName] = item
		}
	}

	for routeName, want := range expected {
		item, ok := found[routeName]
		if !ok {
			t.Fatalf("missing config page menu %s", routeName)
		}
		if item.MenuName != want.menuName {
			t.Fatalf("%s menu name = %s, want %s", routeName, item.MenuName, want.menuName)
		}
		if item.ParentName != want.parent {
			t.Fatalf("%s parent = %s, want %s", routeName, item.ParentName, want.parent)
		}
		if item.RoutePath != want.path {
			t.Fatalf("%s path = %s, want %s", routeName, item.RoutePath, want.path)
		}
		if item.Component != want.component {
			t.Fatalf("%s component = %s, want %s", routeName, item.Component, want.component)
		}
		if item.I18nKey != want.i18nKey {
			t.Fatalf("%s i18n key = %s, want %s", routeName, item.I18nKey, want.i18nKey)
		}
		assertButtonCodes(t, routeName, item, want.buttons)
	}
}

func TestDefaultManageMenusIncludeUsableGroups(t *testing.T) {
	expected := map[string]string{
		"manage_system":   "账号权限",
		"manage_user_ops": "用户资产",
		"manage_content":  "内容运营",
		"manage_commerce": "商业支付",
		"manage_ai_ops":   "AI任务",
		"manage_growth":   "增长反馈",
		"manage_config":   "系统配置",
		"manage_ops":      "运维审计",
	}
	found := map[string]seedMenu{}
	for _, item := range defaultManageGroups() {
		found[item.RouteName] = item
	}
	for routeName, menuName := range expected {
		item, ok := found[routeName]
		if !ok {
			t.Fatalf("missing manage group %s", routeName)
		}
		if item.MenuType != "1" {
			t.Fatalf("%s menu type = %s, want group menu type 1", routeName, item.MenuType)
		}
		if item.MenuName != menuName {
			t.Fatalf("%s menu name = %s, want %s", routeName, item.MenuName, menuName)
		}
		if item.Component != "" {
			t.Fatalf("%s component = %s, want empty group component", routeName, item.Component)
		}
	}
}

func TestSeedSystemMenusGroupsManagePages(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Role{}, &model.Menu{}, &model.MenuButton{}, &model.RoleMenu{}, &model.RoleButton{}); err != nil {
		t.Fatal(err)
	}

	role := model.Role{RoleName: "超级管理员", RoleCode: "R_SUPER", Status: pkg.StrPtr("1")}
	if err := db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	staleContent := model.Menu{
		MenuType:  "1",
		MenuName:  "旧内容配置",
		RouteName: "manage_content",
		RoutePath: "/manage/content",
		Status:    pkg.StrPtr("1"),
	}
	if err := db.Create(&staleContent).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.MenuButton{MenuID: staleContent.ID, Code: "query", Desc: "查询"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.RoleMenu{RoleID: role.ID, MenuID: staleContent.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.RoleButton{RoleID: role.ID, MenuID: staleContent.ID, ButtonCode: "query"}).Error; err != nil {
		t.Fatal(err)
	}

	if err := SeedSystemMenus(db); err != nil {
		t.Fatal(err)
	}

	var manage model.Menu
	if err := db.Where("route_name = ?", "manage").First(&manage).Error; err != nil {
		t.Fatal(err)
	}
	if !manage.HideInMenu {
		t.Fatal("manage root should stay hidden in sidebar")
	}

	groupNames := ManageRouteGroupNames()
	var groups []model.Menu
	if err := db.Where("route_name IN ?", groupNames).Find(&groups).Error; err != nil {
		t.Fatal(err)
	}
	if len(groups) != len(groupNames) {
		t.Fatalf("seeded manage group count = %d, want %d", len(groups), len(groupNames))
	}
	groupIDByRoute := make(map[string]uint, len(groups))
	for _, group := range groups {
		groupIDByRoute[group.RouteName] = group.ID
		if group.ParentID != manage.ID {
			t.Fatalf("%s parent id = %d, want manage root %d", group.RouteName, group.ParentID, manage.ID)
		}
		if group.MenuType != "1" {
			t.Fatalf("%s menu type = %s, want group menu type 1", group.RouteName, group.MenuType)
		}
	}

	routeNames := ManageRoutePageNames()
	var menus []model.Menu
	if err := db.Where("route_name IN ?", routeNames).Find(&menus).Error; err != nil {
		t.Fatal(err)
	}
	if len(menus) != len(routeNames) {
		t.Fatalf("seeded manage page count = %d, want %d", len(menus), len(routeNames))
	}
	parentByRoute := map[string]string{}
	for _, item := range defaultManagePages() {
		parentByRoute[item.RouteName] = item.ParentName
	}
	for _, menu := range menus {
		parentRoute := parentByRoute[menu.RouteName]
		if menu.ParentID != groupIDByRoute[parentRoute] {
			t.Fatalf("%s parent id = %d, want group %s id %d", menu.RouteName, menu.ParentID, parentRoute, groupIDByRoute[parentRoute])
		}
		if menu.MenuType != "2" {
			t.Fatalf("%s menu type = %s, want page menu type 2", menu.RouteName, menu.MenuType)
		}
	}

	for _, table := range []any{&model.MenuButton{}, &model.RoleMenu{}, &model.RoleButton{}} {
		var count int64
		if err := db.Model(table).Where("menu_id = ?", staleContent.ID).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			t.Fatalf("seeded group references should remain in %T", table)
		}
	}
}

func assertButtonCodes(t *testing.T, routeName string, item seedMenu, want []string) {
	t.Helper()
	got := make(map[string]bool, len(item.Buttons))
	for _, button := range item.Buttons {
		got[button.Code] = true
	}
	for _, code := range want {
		if !got[code] {
			t.Fatalf("%s missing button auth %s", routeName, code)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("%s button auth count = %d, want %d", routeName, len(got), len(want))
	}
}
