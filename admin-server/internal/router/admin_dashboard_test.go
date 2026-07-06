package router

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/handler"
	"ai-xcx-admin/internal/middleware"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
	"ai-xcx-admin/internal/service"
)

func TestAdminProductionCheckRequiresAuth(t *testing.T) {
	r := adminDashboardTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/admin/dashboard/production-check", nil)
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	out := decodeRouterResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeLogout {
		t.Fatalf("expected logout code, got %+v", out)
	}
}

func TestAdminProductionCheckAfterLogin(t *testing.T) {
	r := adminDashboardTestRouter(t)
	token := loginAdminForRouterTest(t, r)
	req := httptest.NewRequest(http.MethodGet, "/admin/dashboard/production-check", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	out := decodeRouterResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeSuccess {
		t.Fatalf("expected success code, got %+v", out)
	}
	data, ok := out.Data.(map[string]any)
	if !ok {
		t.Fatalf("expected report object, got %#v", out.Data)
	}
	if data["status"] != "warn" {
		t.Fatalf("expected local report warn status, got %#v", data["status"])
	}
	items, ok := data["items"].([]any)
	if !ok || len(items) == 0 {
		t.Fatalf("expected non-empty production check items, got %#v", data["items"])
	}
	if !routerReportHasItem(items, "runtime_config", "ok") || !routerReportHasItem(items, "ai_providers", "warn") {
		t.Fatalf("expected runtime and ai provider check items, got %#v", items)
	}
}

func adminDashboardTestRouter(t *testing.T) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Role{}, &model.UserRole{}, &model.RoleButton{}); err != nil {
		t.Fatal(err)
	}
	seedAdminDashboardTestUser(t, db)
	enforcer, err := pkg.NewCasbinEnforcer(db)
	if err != nil {
		t.Fatal(err)
	}
	jwt := pkg.NewJWTManager("router-test-secret-with-enough-length", 24)
	authHandler := handler.NewAuthHandler(db, jwt, enforcer)
	adminOpsHandler := handler.NewAdminOpsHandlerWithProductionCheckRunner(db, config.Config{}, func(context.Context) service.ProductionCheckReport {
		return service.ProductionCheckReport{
			Status:    service.CheckStatusWarn,
			Mode:      "debug",
			CheckedAt: time.Now(),
			Items: []service.ProductionCheckItem{
				{Key: "runtime_config", Label: "运行配置", Status: service.CheckStatusOK, Message: "配置校验通过"},
				{Key: "ai_providers", Label: "AI渠道", Status: service.CheckStatusWarn, Message: "当前仅启用mock AI渠道"},
			},
		}
	})
	r := gin.New()
	auth := r.Group("/auth")
	auth.POST("/login", authHandler.Login)
	adminDashboard := r.Group("/admin/dashboard", middleware.Auth(jwt))
	adminDashboard.GET("/production-check", adminOpsHandler.ProductionCheck)
	return r
}

func seedAdminDashboardTestUser(t *testing.T, db *gorm.DB) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	status := "1"
	if err := db.Create(&model.User{Username: "admin", Password: string(hash), Status: &status}).Error; err != nil {
		t.Fatal(err)
	}
}

func loginAdminForRouterTest(t *testing.T, r http.Handler) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"userName":"admin","password":"admin123"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	out := decodeRouterResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeSuccess {
		t.Fatalf("login failed: %+v", out)
	}
	data, ok := out.Data.(map[string]any)
	if !ok {
		t.Fatalf("expected login token data, got %#v", out.Data)
	}
	token, _ := data["token"].(string)
	if token == "" {
		t.Fatalf("token missing from login response: %#v", data)
	}
	return token
}

type routerResponse struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func decodeRouterResponse(t *testing.T, raw []byte) routerResponse {
	t.Helper()
	var out routerResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode response failed: %v body=%s", err, string(raw))
	}
	return out
}

func routerReportHasItem(items []any, key string, status string) bool {
	for _, item := range items {
		record, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if record["key"] == key && record["status"] == status {
			return true
		}
	}
	return false
}
