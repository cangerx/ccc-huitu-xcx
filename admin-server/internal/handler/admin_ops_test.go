package handler

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

func TestDashboardPaymentStatsSubtractRefundedVIPOrders(t *testing.T) {
	db := adminOpsTestDB(t)
	now := time.Now()
	if err := db.Create(&[]model.VIPOrder{
		{
			OrderNo:     "VIPPAID001",
			UserID:      1001,
			PlanID:      1,
			PayChannel:  "wechat",
			AmountCents: 990,
			Status:      model.VIPOrderStatusPaid,
			PaidAt:      &now,
		},
		{
			OrderNo:      "VIPREFUNDED001",
			UserID:       1002,
			PlanID:       1,
			PayChannel:   "wechat",
			AmountCents:  1990,
			Status:       model.VIPOrderStatusPaid,
			RefundStatus: model.VIPRefundStatusRefunded,
			RefundAmount: 1990,
			PaidAt:       &now,
			RefundedAt:   &now,
		},
		{
			OrderNo:      "VIPFAILEDREFUND001",
			UserID:       1003,
			PlanID:       1,
			PayChannel:   "alipay",
			AmountCents:  2990,
			Status:       model.VIPOrderStatusPaid,
			RefundStatus: model.VIPRefundStatusFailed,
			RefundAmount: 2990,
			PaidAt:       &now,
		},
		{
			OrderNo:     "VIPPENDING001",
			UserID:      1004,
			PlanID:      1,
			PayChannel:  "wechat",
			AmountCents: 3990,
			Status:      model.VIPOrderStatusPending,
		},
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	handler := NewAdminOpsHandler(db)
	router.GET("/admin/dashboard/summary", handler.DashboardSummary)
	router.GET("/admin/dashboard/trends", handler.DashboardTrends)
	router.GET("/admin/dashboard/payment-stats", handler.PaymentStats)

	summary := getDashboardData(t, router, "/admin/dashboard/summary")
	assertDashboardRevenue(t, summary, 3, 5970, 1990, 3980)

	paymentStats := getDashboardData(t, router, "/admin/dashboard/payment-stats")
	assertDashboardRevenue(t, paymentStats, 3, 5970, 1990, 3980)

	trends := getDashboardRecords(t, router, "/admin/dashboard/trends?days=1")
	if len(trends) != 1 {
		t.Fatalf("trends len = %d, want 1", len(trends))
	}
	assertDashboardRevenue(t, trends[0], 3, 5970, 1990, 3980)
}

func TestDashboardTrendsCachesHistoricalDailyStats(t *testing.T) {
	db := adminOpsTestDB(t)
	now := time.Now()
	yesterday := time.Date(now.Year(), now.Month(), now.Day()-1, 10, 0, 0, 0, now.Location())
	if err := db.Create(&model.AppUser{
		OpenID:    "yesterday-openid",
		Status:    model.AppUserStatusEnabled,
		CreatedAt: yesterday,
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	handler := NewAdminOpsHandler(db)
	router.GET("/admin/dashboard/trends", handler.DashboardTrends)

	trends := getDashboardRecords(t, router, "/admin/dashboard/trends?days=2")
	if len(trends) != 2 {
		t.Fatalf("trends len = %d, want 2", len(trends))
	}
	if trends[0]["newUsers"].(float64) != 1 {
		t.Fatalf("expected first trend to include yesterday new user, got %#v", trends)
	}
	var cached int64
	if err := db.Model(&model.DashboardDailyStat{}).Count(&cached).Error; err != nil {
		t.Fatal(err)
	}
	if cached != 1 {
		t.Fatalf("expected one cached historical stat row, got %d", cached)
	}
}

func TestExportAuditLogsWritesFilteredCSV(t *testing.T) {
	db := adminOpsTestDB(t)
	seedAuditLog(t, db, "alice", "POST", "admin/ai/tasks", "/admin/ai/tasks/1/retry")
	seedAuditLog(t, db, "bob", "DELETE", "admin/assets", "/admin/assets")

	router := gin.New()
	router.POST("/admin/audit-logs/export", NewAdminOpsHandler(db).ExportAuditLogs)
	req := httptest.NewRequest(http.MethodPost, "/admin/audit-logs/export", bytes.NewBufferString(`{"adminUserName":"ali","action":"POST"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d", resp.Code)
	}
	if got := resp.Header().Get("Content-Type"); !strings.Contains(got, "text/csv") {
		t.Fatalf("content type = %s", got)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(resp.Body.String(), "\uFEFF"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %#v", rows)
	}
	if rows[0][0] != "日志ID" || rows[1][2] != "alice" || rows[1][3] != "POST" || rows[1][4] != "admin/ai/tasks" {
		t.Fatalf("unexpected csv rows: %#v", rows)
	}
	if strings.Contains(resp.Body.String(), "bob") {
		t.Fatalf("csv should not contain filtered out row: %s", resp.Body.String())
	}
}

func TestCleanupAuditLogsDeletesOnlyExpiredRecords(t *testing.T) {
	db := adminOpsTestDB(t)
	oldLog := seedAuditLogAt(t, db, "alice", "POST", "admin/old", "/admin/old", time.Now().AddDate(0, 0, -40))
	recentLog := seedAuditLogAt(t, db, "alice", "POST", "admin/recent", "/admin/recent", time.Now().AddDate(0, 0, -3))

	router := gin.New()
	router.POST("/admin/audit-logs/cleanup", NewAdminOpsHandler(db).CleanupAuditLogs)
	req := httptest.NewRequest(http.MethodPost, "/admin/audit-logs/cleanup", bytes.NewBufferString(`{"retentionDays":30}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess || out.Data["deleted"].(float64) != 1 {
		t.Fatalf("unexpected response: %+v", out)
	}
	var count int64
	if err := db.Model(&model.AdminAuditLog{}).Where("id = ?", oldLog.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("old log was not deleted")
	}
	if err := db.Model(&model.AdminAuditLog{}).Where("id = ?", recentLog.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("recent log should be kept")
	}
}

func TestCleanupAuditLogsRejectsTooShortRetention(t *testing.T) {
	db := adminOpsTestDB(t)

	router := gin.New()
	router.POST("/admin/audit-logs/cleanup", NewAdminOpsHandler(db).CleanupAuditLogs)
	req := httptest.NewRequest(http.MethodPost, "/admin/audit-logs/cleanup", bytes.NewBufferString(`{"retentionDays":3}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "至少保留7天") {
		t.Fatalf("unexpected response: %+v", out)
	}
}

func adminOpsTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.AdminAuditLog{},
		&model.AppUser{},
		&model.UserMembership{},
		&model.VIPOrder{},
		&model.AITask{},
		&model.ProviderCallLog{},
		&model.UserFeedback{},
		&model.DashboardDailyStat{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedAuditLog(t *testing.T, db *gorm.DB, adminUserName, action, resourceType, path string) {
	t.Helper()
	seedAuditLogAt(t, db, adminUserName, action, resourceType, path, time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC))
}

func seedAuditLogAt(t *testing.T, db *gorm.DB, adminUserName, action, resourceType, path string, createdAt time.Time) model.AdminAuditLog {
	t.Helper()
	log := model.AdminAuditLog{
		AdminUserID:   1,
		AdminUserName: adminUserName,
		Action:        action,
		ResourceType:  resourceType,
		RequestPath:   path,
		RequestMethod: action,
		RequestBody:   `{"remark":"test"}`,
		IP:            "127.0.0.1",
		UserAgent:     "test-agent",
		CreatedAt:     createdAt,
	}
	if err := db.Create(&log).Error; err != nil {
		t.Fatal(err)
	}
	return log
}

func getDashboardData(t *testing.T, router http.Handler, path string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("%s status = %d body=%s", path, resp.Code, resp.Body.String())
	}
	var out struct {
		Code string         `json:"code"`
		Msg  string         `json:"msg"`
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s failed: %v body=%s", path, err, resp.Body.String())
	}
	if out.Code != model.CodeSuccess {
		t.Fatalf("%s code = %s msg = %s", path, out.Code, out.Msg)
	}
	return out.Data
}

func getDashboardRecords(t *testing.T, router http.Handler, path string) []map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("%s status = %d body=%s", path, resp.Code, resp.Body.String())
	}
	var out struct {
		Code string           `json:"code"`
		Msg  string           `json:"msg"`
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s failed: %v body=%s", path, err, resp.Body.String())
	}
	if out.Code != model.CodeSuccess {
		t.Fatalf("%s code = %s msg = %s", path, out.Code, out.Msg)
	}
	return out.Data
}

func assertDashboardRevenue(t *testing.T, data map[string]any, paidOrders, grossRevenueCents, refundCents, revenueCents float64) {
	t.Helper()
	if data["paidOrders"].(float64) != paidOrders ||
		data["grossRevenueCents"].(float64) != grossRevenueCents ||
		data["refundCents"].(float64) != refundCents ||
		data["revenueCents"].(float64) != revenueCents {
		t.Fatalf("unexpected revenue data: %#v", data)
	}
}
