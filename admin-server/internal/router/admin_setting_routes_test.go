package router

import (
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/pkg"
)

func TestSystemManageConfigRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	jwt := pkg.NewJWTManager("router-test-secret-with-enough-length", 24)
	r := SetupWithConfig(db, jwt, jwt, nil, nil, config.Config{})

	routes := make(map[string]bool)
	for _, item := range r.Routes() {
		routes[item.Method+" "+item.Path] = true
	}

	for _, want := range []string{
		"GET /systemManage/miniappConfig",
		"PUT /systemManage/miniappConfig",
		"POST /systemManage/miniappConfig/test",
		"GET /systemManage/paymentConfig",
		"PUT /systemManage/paymentConfig",
		"POST /systemManage/paymentConfig/test",
		"GET /systemManage/storageConfig",
		"PUT /systemManage/storageConfig",
		"POST /systemManage/storageConfig/check",
		"GET /systemManage/systemSetting",
		"PUT /systemManage/systemSetting",
		"POST /systemManage/systemSetting/check",
		"POST /systemManage/systemSetting/content-safety/test",
	} {
		if !routes[want] {
			t.Fatalf("missing route %s", want)
		}
	}
}

func TestAdminExportRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	jwt := pkg.NewJWTManager("router-test-secret-with-enough-length", 24)
	r := SetupWithConfig(db, jwt, jwt, nil, nil, config.Config{})

	routes := make(map[string]bool)
	for _, item := range r.Routes() {
		routes[item.Method+" "+item.Path] = true
	}

	for _, want := range []string{
		"POST /systemManage/auditLogs/export",
		"POST /systemManage/auditLogs/cleanup",
		"POST /admin/audit-logs/export",
		"POST /admin/audit-logs/cleanup",
		"POST /admin/vip/orders/export",
		"POST /admin/vip/orders/close-expired",
		"POST /admin/vip/orders/:orderNo/sync-payment",
		"POST /admin/vip/orders/:orderNo/refund",
		"POST /admin/vip/orders/:orderNo/sync-refund",
		"POST /admin/memberships/sync-expired",
		"POST /admin/app-users/:id/points-ledgers/export",
		"GET /admin/points-ledgers/balance-drifts",
		"POST /admin/points-ledgers/balance-drifts/:userId/reconcile",
		"POST /admin/invites/export",
		"POST /admin/assets/export",
		"POST /admin/assets/cleanup",
		"PUT /admin/assets/audit",
	} {
		if !routes[want] {
			t.Fatalf("missing route %s", want)
		}
	}
}

func TestSystemManageConfigRoutesUseExpectedPermissions(t *testing.T) {
	source, err := os.ReadFile("router.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)

	for _, want := range []string{
		`sys.GET("/miniappConfig", adminPerm(db, "manage_miniapp-config", "query"), adminSettingHandler.GetMiniappConfig)`,
		`sys.PUT("/miniappConfig", adminPerm(db, "manage_miniapp-config", "edit"), adminSettingHandler.SaveMiniappConfig)`,
		`sys.POST("/miniappConfig/test", adminPerm(db, "manage_miniapp-config", "test"), adminSettingHandler.TestMiniappConfig)`,
		`sys.GET("/paymentConfig", adminPerm(db, "manage_payment-config", "query"), adminSettingHandler.GetPaymentConfig)`,
		`sys.PUT("/paymentConfig", adminPerm(db, "manage_payment-config", "edit"), adminSettingHandler.SavePaymentConfig)`,
		`sys.POST("/paymentConfig/test", adminPerm(db, "manage_payment-config", "test"), adminSettingHandler.TestPaymentConfig)`,
		`sys.GET("/storageConfig", adminPerm(db, "manage_storage-config", "query"), adminSettingHandler.GetStorageConfig)`,
		`sys.PUT("/storageConfig", adminPerm(db, "manage_storage-config", "edit"), adminSettingHandler.SaveStorageConfig)`,
		`sys.POST("/storageConfig/check", adminPerm(db, "manage_storage-config", "test"), adminSettingHandler.CheckStorageConfig)`,
		`sys.GET("/systemSetting", adminPerm(db, "manage_system-setting", "query"), adminSettingHandler.GetSystemSetting)`,
		`sys.PUT("/systemSetting", adminPerm(db, "manage_system-setting", "edit"), adminSettingHandler.SaveSystemSetting)`,
		`sys.POST("/systemSetting/check", adminPerm(db, "manage_system-setting", "test"), adminSettingHandler.CheckSystemSetting)`,
		`sys.POST("/systemSetting/content-safety/test", adminPerm(db, "manage_system-setting", "test"), adminSettingHandler.TestContentSafetyGateway)`,
		`sys.POST("/auditLogs/export", adminPerm(db, "manage_audit-log", "export"), adminOpsHandler.ExportAuditLogs)`,
		`sys.POST("/auditLogs/cleanup", adminPerm(db, "manage_audit-log", "cleanup"), adminOpsHandler.CleanupAuditLogs)`,
		`adminAudit.POST("/export", adminPerm(db, "manage_audit-log", "export"), adminOpsHandler.ExportAuditLogs)`,
		`adminAudit.POST("/cleanup", adminPerm(db, "manage_audit-log", "cleanup"), adminOpsHandler.CleanupAuditLogs)`,
		`adminVIP.POST("/orders/export", adminPerm(db, "manage_vip-order", "export"), vipHandler.ExportAdminOrders)`,
		`adminVIP.POST("/orders/close-expired", adminPerm(db, "manage_vip-order", "closeExpired"), vipHandler.CloseExpiredAdminOrders)`,
		`adminVIP.POST("/orders/reconcile-payments", adminPerm(db, "manage_vip-order", "reconcilePayment"), vipHandler.ReconcileAdminOrderPayments)`,
		`adminVIP.POST("/orders/:orderNo/sync-payment", adminPerm(db, "manage_vip-order", "syncPayment"), vipHandler.SyncAdminOrderPayment)`,
		`adminVIP.POST("/orders/:orderNo/refund", adminPerm(db, "manage_vip-order", "refund"), vipHandler.RefundAdminOrderPayment)`,
		`adminVIP.POST("/orders/:orderNo/sync-refund", adminPerm(db, "manage_vip-order", "syncRefund"), vipHandler.SyncAdminOrderRefund)`,
		`adminMembership.POST("/sync-expired", adminPerm(db, "manage_membership", "syncExpired"), vipHandler.SyncExpiredAdminMemberships)`,
		`adminAppUsers.POST("/:id/points-ledgers/export", adminPerm(db, "manage_user-detail", "export"), appUserAdminHandler.ExportPointsLedgers)`,
		`adminPointsLedgers.GET("/balance-drifts", adminPerm(db, "manage_points-ledger", "query"), appUserAdminHandler.PointsBalanceDrifts)`,
		`adminPointsLedgers.POST("/balance-drifts/:userId/reconcile", adminPerm(db, "manage_points-ledger", "reconcile"), appUserAdminHandler.ReconcilePointsBalance)`,
		`adminInvite.POST("/invites/export", adminPerm(db, "manage_invite", "export"), engagementHandler.ExportAdminInvites)`,
		`adminContent.POST("/media/upload-token", adminAnyPerm(db, adminRule("manage_tool", "add"), adminRule("manage_tool", "edit"), adminRule("manage_template", "add"), adminRule("manage_template", "edit")), assetHandler.GetAdminContentMediaUploadToken)`,
		`adminContent.POST("/media/upload", adminAnyPerm(db, adminRule("manage_tool", "add"), adminRule("manage_tool", "edit"), adminRule("manage_template", "add"), adminRule("manage_template", "edit")), assetHandler.UploadAdminContentMedia)`,
		`adminAssets.POST("/export", adminPerm(db, "manage_asset", "export"), assetHandler.ExportAdminAssets)`,
		`adminAssets.POST("/cleanup", adminPerm(db, "manage_asset", "cleanup"), assetHandler.CleanupDeletedAssets)`,
		`adminAssets.PUT("/audit", adminPerm(db, "manage_asset", "audit"), assetHandler.AdminAuditAssets)`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("router.go missing permission binding:\n%s", want)
		}
	}
}
