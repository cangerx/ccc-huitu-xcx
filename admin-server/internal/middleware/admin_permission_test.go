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

func TestRequireAdminPermissionAllowsAuthorizedUser(t *testing.T) {
	db := adminPermissionTestDB(t)
	userID := seedAdminPermission(t, db, "1", true, true)
	r := adminPermissionTestRouter(db, userID, "manage_user", "query")

	resp := performAdminPermissionRequest(t, r)

	out := decodeAdminPermissionResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeSuccess {
		t.Fatalf("expected success, got %+v", out)
	}
}

func TestRequireAdminPermissionRejectsMissingButton(t *testing.T) {
	db := adminPermissionTestDB(t)
	userID := seedAdminPermission(t, db, "1", true, false)
	r := adminPermissionTestRouter(db, userID, "manage_user", "delete")

	resp := performAdminPermissionRequest(t, r)

	out := decodeAdminPermissionResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeFail || out.Msg != "无权限访问" {
		t.Fatalf("expected no permission response, got %+v", out)
	}
}

func TestRequireAdminPermissionRejectsDisabledRole(t *testing.T) {
	db := adminPermissionTestDB(t)
	userID := seedAdminPermission(t, db, "2", true, true)
	r := adminPermissionTestRouter(db, userID, "manage_user", "query")

	resp := performAdminPermissionRequest(t, r)

	out := decodeAdminPermissionResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeFail || out.Msg != "无权限访问" {
		t.Fatalf("expected no permission response, got %+v", out)
	}
}

func adminPermissionTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Role{}, &model.UserRole{}, &model.Menu{}, &model.RoleMenu{}, &model.RoleButton{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedAdminPermission(t *testing.T, db *gorm.DB, roleStatus string, grantMenu bool, grantButton bool) uint {
	t.Helper()
	user := model.User{Username: "operator"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	role := model.Role{RoleName: "operator", RoleCode: "R_OPERATOR", Status: pkg.StrPtr(roleStatus)}
	if err := db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	menu := model.Menu{RouteName: "manage_user", MenuName: "用户管理"}
	if err := db.Create(&menu).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserRole{UserID: user.ID, RoleID: role.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if grantMenu {
		if err := db.Create(&model.RoleMenu{RoleID: role.ID, MenuID: menu.ID}).Error; err != nil {
			t.Fatal(err)
		}
	}
	if grantButton {
		if err := db.Create(&model.RoleButton{RoleID: role.ID, MenuID: menu.ID, ButtonCode: "query"}).Error; err != nil {
			t.Fatal(err)
		}
	}
	return user.ID
}

func adminPermissionTestRouter(db *gorm.DB, userID uint, routeName string, buttonCode string) http.Handler {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", func(c *gin.Context) {
		c.Set(CtxUserIDKey, userID)
		c.Next()
	}, RequireAdminPermission(db, routeName, buttonCode), func(c *gin.Context) {
		c.JSON(http.StatusOK, model.Success(nil))
	})
	return r
}

func performAdminPermissionRequest(t *testing.T, r http.Handler) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)
	return resp
}

func decodeAdminPermissionResponse(t *testing.T, raw []byte) model.Response {
	t.Helper()
	var out model.Response
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode response failed: %v body=%s", err, string(raw))
	}
	return out
}
