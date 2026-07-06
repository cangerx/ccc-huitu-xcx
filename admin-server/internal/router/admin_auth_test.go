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
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
)

func TestAdminRefreshTokenRejectsDisabledUser(t *testing.T) {
	r, db := adminAuthTestRouter(t)
	_, refreshToken := loginAdminTokensForRouterTest(t, r)
	disabled := "2"
	if err := db.Model(&model.User{}).Where("username = ?", "admin").Update("status", &disabled).Error; err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/refreshToken", bytes.NewBufferString(`{"refreshToken":"`+refreshToken+`"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	out := decodeRouterResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeLogout {
		t.Fatalf("expected logout code, got %+v", out)
	}
	if out.Msg != "账号已被禁用" {
		t.Fatalf("expected disabled user message, got %+v", out)
	}
}

func TestAdminRefreshTokenRejectsDeletedUser(t *testing.T) {
	r, db := adminAuthTestRouter(t)
	_, refreshToken := loginAdminTokensForRouterTest(t, r)
	if err := db.Where("username = ?", "admin").Delete(&model.User{}).Error; err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/refreshToken", bytes.NewBufferString(`{"refreshToken":"`+refreshToken+`"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	out := decodeRouterResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeLogout {
		t.Fatalf("expected logout code, got %+v", out)
	}
	if out.Msg != "用户不存在" {
		t.Fatalf("expected missing user message, got %+v", out)
	}
}

func TestAdminChangePassword(t *testing.T) {
	r, _ := adminAuthTestRouter(t)
	token, _ := loginAdminTokensForRouterTest(t, r)

	req := httptest.NewRequest(http.MethodPut, "/auth/changePassword", bytes.NewBufferString(`{"oldPassword":"admin123","newPassword":"Admin2026Secure"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	out := decodeRouterResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeSuccess {
		t.Fatalf("expected password change success, got %+v", out)
	}

	oldLogin := performRouterAdminLogin(t, r, "admin", "admin123")
	if oldLogin.Code == model.CodeSuccess {
		t.Fatalf("expected old password to stop working")
	}
	newLogin := performRouterAdminLogin(t, r, "admin", "Admin2026Secure")
	if newLogin.Code != model.CodeSuccess {
		t.Fatalf("expected new password login success, got %+v", newLogin)
	}
}

func TestAdminChangePasswordRejectsInvalidInput(t *testing.T) {
	r, _ := adminAuthTestRouter(t)
	token, _ := loginAdminTokensForRouterTest(t, r)

	cases := []struct {
		name string
		body string
		msg  string
	}{
		{name: "wrong old password", body: `{"oldPassword":"wrong-password","newPassword":"Admin2026Secure"}`, msg: "当前密码错误"},
		{name: "weak new password", body: `{"oldPassword":"admin123","newPassword":"123456"}`, msg: "密码强度不足，需8-64位且同时包含字母和数字"},
		{name: "same password", body: `{"oldPassword":"admin123","newPassword":"admin123"}`, msg: "密码强度不足，需8-64位且同时包含字母和数字"},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "/auth/changePassword", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			resp := httptest.NewRecorder()
			r.ServeHTTP(resp, req)

			out := decodeRouterResponse(t, resp.Body.Bytes())
			if out.Code != model.CodeFail || out.Msg != tt.msg {
				t.Fatalf("expected %q failure, got %+v", tt.msg, out)
			}
		})
	}
}

func adminAuthTestRouter(t *testing.T) (http.Handler, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		t.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	status := "1"
	if err := db.Create(&model.User{Username: "admin", Password: string(hash), Status: &status}).Error; err != nil {
		t.Fatal(err)
	}

	jwt := pkg.NewJWTManager("router-test-secret-with-enough-length", 24)
	authHandler := handler.NewAuthHandler(db, jwt, nil)
	r := gin.New()
	auth := r.Group("/auth")
	auth.POST("/login", authHandler.Login)
	auth.POST("/refreshToken", authHandler.RefreshToken)
	auth.PUT("/changePassword", func(c *gin.Context) {
		claims, err := jwt.Parse(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
		if err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "无效的登录状态"))
			return
		}
		c.Set("userId", claims.UserID)
		c.Next()
	}, authHandler.ChangePassword)
	return r, db
}

func loginAdminTokensForRouterTest(t *testing.T, r http.Handler) (string, string) {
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
	refreshToken, _ := data["refreshToken"].(string)
	if token == "" || refreshToken == "" {
		t.Fatalf("token missing from login response: %#v", data)
	}
	return token, refreshToken
}

func performRouterAdminLogin(t *testing.T, r http.Handler, username, password string) routerResponse {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"userName":"`+username+`","password":"`+password+`"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)
	return decodeRouterResponse(t, resp.Body.Bytes())
}
