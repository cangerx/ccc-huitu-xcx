package router

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/handler"
	"ai-xcx-admin/internal/middleware"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
	"ai-xcx-admin/internal/provider"
	"ai-xcx-admin/internal/service"
)

func TestAdminAIProviderCreateReturnsValidationError(t *testing.T) {
	r := adminAITestRouter(t)
	token := loginAdminForRouterTest(t, r)
	body := `{"name":"Broken","capability":"text_gen","channelType":"official","baseURL":"","enabled":true}`
	req := httptest.NewRequest(http.MethodPost, "/admin/ai/providers", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	out := decodeRouterResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeFail {
		t.Fatalf("expected failure response, got %+v", out)
	}
	if !strings.Contains(out.Msg, "baseURL不能为空") {
		t.Fatalf("expected baseURL validation message, got %+v", out)
	}
}

func adminAITestRouter(t *testing.T) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.Role{},
		&model.UserRole{},
		&model.RoleButton{},
		&model.AIProvider{},
		&model.AITask{},
		&model.ProviderCallLog{},
	); err != nil {
		t.Fatal(err)
	}
	seedAdminAITestUser(t, db)
	enforcer, err := pkg.NewCasbinEnforcer(db)
	if err != nil {
		t.Fatal(err)
	}
	jwt := pkg.NewJWTManager("router-test-secret-with-enough-length", 24)
	authHandler := handler.NewAuthHandler(db, jwt, enforcer)
	providerSvc := service.NewAIProviderService(db, provider.NewFromConfig)
	adminAIHandler := handler.NewAdminAIHandler(db, providerSvc)
	r := gin.New()
	auth := r.Group("/auth")
	auth.POST("/login", authHandler.Login)
	adminAI := r.Group("/admin/ai", middleware.Auth(jwt), middleware.AdminAudit(db))
	adminAI.POST("/providers", adminAIHandler.AddProvider)
	return r
}

func seedAdminAITestUser(t *testing.T, db *gorm.DB) {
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
