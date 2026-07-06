package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
)

func TestAuthActiveAdminRejectsDisabledUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := authTestDB(t, &model.User{})
	status := "2"
	if err := db.Create(&model.User{ID: 1, Username: "admin", Status: &status}).Error; err != nil {
		t.Fatal(err)
	}
	jwt := pkg.NewJWTManagerWithIssuer("middleware-test-secret-with-enough-length", 24, "admin")
	token, err := jwt.GenerateAccessToken(1, "admin")
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.GET("/protected", AuthActiveAdmin(jwt, db), func(c *gin.Context) {
		c.JSON(http.StatusOK, model.Success(nil))
	})

	resp := performAuthRequest(t, r, token)

	out := decodeAuthResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeLogout {
		t.Fatalf("expected logout code, got %+v", out)
	}
	if out.Msg != "账号已被禁用" {
		t.Fatalf("expected disabled user message, got %+v", out)
	}
}

func TestAuthActiveAppRejectsDisabledUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := authTestDB(t, &model.AppUser{})
	if err := db.Create(&model.AppUser{ID: 1000001, OpenID: "openid", Status: model.AppUserStatusDisabled}).Error; err != nil {
		t.Fatal(err)
	}
	jwt := pkg.NewJWTManagerWithIssuer("middleware-test-secret-with-enough-length", 24, "app")
	token, err := jwt.GenerateAccessToken(1000001, "app-user")
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.GET("/protected", AuthActiveApp(jwt, db), func(c *gin.Context) {
		c.JSON(http.StatusOK, model.Success(nil))
	})

	resp := performAuthRequest(t, r, token)

	out := decodeAuthResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeLogout {
		t.Fatalf("expected logout code, got %+v", out)
	}
	if out.Msg != "账号已被禁用" {
		t.Fatalf("expected disabled user message, got %+v", out)
	}
}

func authTestDB(t *testing.T, models ...any) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(models...); err != nil {
		t.Fatal(err)
	}
	return db
}

func performAuthRequest(t *testing.T, r http.Handler, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)
	return resp
}

func decodeAuthResponse(t *testing.T, raw []byte) model.Response {
	t.Helper()
	var out model.Response
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode response failed: %v body=%s", err, string(raw))
	}
	return out
}
