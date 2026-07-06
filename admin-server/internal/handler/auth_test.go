package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
)

func TestAdminLoginLocksAfterRepeatedFailures(t *testing.T) {
	r := authHandlerTestRouter(t)
	for i := 0; i < defaultAdminLoginMaxFailures; i++ {
		out := performAdminLogin(t, r, "admin", "wrong-password")
		if out.Code != model.CodeFail || out.Msg != "用户名或密码错误" {
			t.Fatalf("expected credential failure on attempt %d, got %+v", i+1, out)
		}
	}

	out := performAdminLogin(t, r, "admin", "admin123")

	if out.Code != model.CodeFail || out.Msg != "登录失败次数过多，请稍后再试" {
		t.Fatalf("expected lockout response, got %+v", out)
	}
}

func TestAdminLoginSuccessResetsFailures(t *testing.T) {
	r := authHandlerTestRouter(t)
	for i := 0; i < defaultAdminLoginMaxFailures-1; i++ {
		out := performAdminLogin(t, r, "admin", "wrong-password")
		if out.Code != model.CodeFail {
			t.Fatalf("expected failure on attempt %d, got %+v", i+1, out)
		}
	}
	success := performAdminLogin(t, r, "admin", "admin123")
	if success.Code != model.CodeSuccess {
		t.Fatalf("expected successful login, got %+v", success)
	}

	failure := performAdminLogin(t, r, "admin", "wrong-password")

	if failure.Code != model.CodeFail || failure.Msg == "登录失败次数过多，请稍后再试" {
		t.Fatalf("expected failures reset after success, got %+v", failure)
	}
}

func authHandlerTestRouter(t *testing.T) http.Handler {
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
	jwt := pkg.NewJWTManager("handler-test-secret-with-enough-length", 24)
	authHandler := NewAuthHandler(db, jwt, nil)
	authHandler.loginLimiter = newLoginLimiter(defaultAdminLoginMaxFailures, time.Hour)
	r := gin.New()
	r.POST("/auth/login", authHandler.Login)
	return r
}

func performAdminLogin(t *testing.T, r http.Handler, username, password string) model.Response {
	t.Helper()
	body := `{"userName":"` + username + `","password":"` + password + `"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "203.0.113.10:12345"
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	var out model.Response
	if err := json.Unmarshal(resp.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response failed: %v body=%s", err, resp.Body.String())
	}
	return out
}
