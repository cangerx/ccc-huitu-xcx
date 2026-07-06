package router

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/payment"
	"ai-xcx-admin/internal/pkg"
)

func TestAppVIPMockPayDisabledInProduction(t *testing.T) {
	r, token := appVIPProductionTestRouter(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vip/orders/VIPPRODMOCK/mock-pay", bytes.NewBufferString(`{}`))
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	out := decodeRouterResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeFail {
		t.Fatalf("expected failure response, got %+v", out)
	}
	if out.Msg != "生产环境禁止模拟支付" {
		t.Fatalf("expected mock pay disabled message, got %+v", out)
	}
}

func appVIPProductionTestRouter(t *testing.T) (http.Handler, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.AppUser{},
		&model.AppUserAuth{},
		&model.UserPointsAccount{},
		&model.UserPointsLedger{},
		&model.VIPPlan{},
		&model.VIPOrder{},
		&model.UserMembership{},
		&model.AIProvider{},
		&model.AITask{},
		&model.ProviderCallLog{},
	); err != nil {
		t.Fatal(err)
	}
	user := model.AppUser{ID: 1000001, OpenID: "openid-prod-vip", Status: model.AppUserStatusEnabled}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Points: 100, DurationDays: 31, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{
		OrderNo:     "VIPPRODMOCK",
		UserID:      user.ID,
		PlanID:      plan.ID,
		PayChannel:  payment.ChannelMock,
		AmountCents: plan.PriceCents,
		Status:      model.VIPOrderStatusPending,
	}).Error; err != nil {
		t.Fatal(err)
	}
	enforcer, err := casbin.NewEnforcer()
	if err != nil {
		t.Fatal(err)
	}
	jwt := pkg.NewJWTManagerWithIssuer("app-router-test-secret-with-enough-length", 24, "app")
	cfg := config.Config{Server: config.ServerConfig{Mode: "production"}}
	r := SetupWithConfig(db, jwt, jwt, enforcer, nil, cfg)
	token, err := jwt.GenerateAccessToken(user.ID, "openid-prod-vip")
	if err != nil {
		t.Fatal(err)
	}
	return r, token
}
