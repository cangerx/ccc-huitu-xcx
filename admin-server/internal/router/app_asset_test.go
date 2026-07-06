package router

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
)

func TestAppAssetUploadFlowRequiresAuth(t *testing.T) {
	r := appAssetTestRouter(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/assets/upload-token", bytes.NewBufferString(`{"assetType":"image"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	out := decodeRouterResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeLogout {
		t.Fatalf("expected logout code, got %+v", out)
	}
}

func TestAppAssetUploadTokenAndCompleteAfterMockLogin(t *testing.T) {
	r := appAssetTestRouter(t)
	token := appLoginForRouterTest(t, r)

	tokenReq := httptest.NewRequest(http.MethodPost, "/api/v1/assets/upload-token", bytes.NewBufferString(`{
		"assetType":"image",
		"fileName":"source.png",
		"mimeType":"image/png",
		"sizeBytes":64
	}`))
	tokenReq.Header.Set("Content-Type", "application/json")
	tokenReq.Header.Set("Authorization", "Bearer "+token)
	tokenResp := httptest.NewRecorder()
	r.ServeHTTP(tokenResp, tokenReq)

	tokenOut := decodeRouterResponse(t, tokenResp.Body.Bytes())
	if tokenOut.Code != model.CodeSuccess {
		t.Fatalf("upload-token failed: %+v", tokenOut)
	}
	tokenData, ok := tokenOut.Data.(map[string]any)
	if !ok {
		t.Fatalf("expected upload token data, got %#v", tokenOut.Data)
	}
	publicURL, _ := tokenData["url"].(string)
	if publicURL == "" {
		t.Fatalf("public url missing from upload token: %#v", tokenData)
	}

	completeReq := httptest.NewRequest(http.MethodPost, "/api/v1/assets/complete", bytes.NewBufferString(`{
		"assetType":"image",
		"url":"`+publicURL+`",
		"title":"source.png",
		"mimeType":"image/png",
		"sizeBytes":64,
		"width":1,
		"height":1
	}`))
	completeReq.Header.Set("Content-Type", "application/json")
	completeReq.Header.Set("Authorization", "Bearer "+token)
	completeResp := httptest.NewRecorder()
	r.ServeHTTP(completeResp, completeReq)

	completeOut := decodeRouterResponse(t, completeResp.Body.Bytes())
	if completeOut.Code != model.CodeSuccess {
		t.Fatalf("complete upload failed: %+v", completeOut)
	}
	asset, ok := completeOut.Data.(map[string]any)
	if !ok {
		t.Fatalf("expected asset data, got %#v", completeOut.Data)
	}
	if asset["sourceType"] != model.AssetSourceUpload || asset["url"] != publicURL {
		t.Fatalf("unexpected completed asset: %#v", asset)
	}
}

func appAssetTestRouter(t *testing.T) http.Handler {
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
		&model.RoleMenu{},
		&model.RoleButton{},
		&model.Menu{},
		&model.MenuButton{},
		&model.AdminAuditLog{},
		&model.AppUser{},
		&model.AppUserAuth{},
		&model.UserPointsAccount{},
		&model.UserPointsLedger{},
		&model.AIProvider{},
		&model.AITask{},
		&model.AITaskEvent{},
		&model.ProviderCallLog{},
		&model.AppTool{},
		&model.AppTemplate{},
		&model.AppTemplateUsage{},
		&model.VIPPlan{},
		&model.VIPOrder{},
		&model.UserMembership{},
		&model.UserAsset{},
		&model.UserFavorite{},
		&model.UserFeedback{},
		&model.InviteRelation{},
		&model.InviteRewardRule{},
	); err != nil {
		t.Fatal(err)
	}
	enforcer, err := casbin.NewEnforcer()
	if err != nil {
		t.Fatal(err)
	}
	jwt := pkg.NewJWTManager("app-router-test-secret-with-enough-length", 24)
	cfg := config.Config{
		Server: config.ServerConfig{Mode: "debug"},
		Redis:  config.RedisConfig{Addr: "127.0.0.1:6379"},
		Storage: config.StorageConfig{
			Driver:                "s3",
			Endpoint:              "https://s3.example.com",
			Bucket:                "media",
			Region:                "us-east-1",
			AccessKey:             "AKIDEXAMPLE",
			SecretKey:             "secret-key",
			PublicURL:             "https://cdn.example.com/media",
			PresignExpiresSeconds: 600,
			MaxImageSizeBytes:     1024,
			MaxVideoSizeBytes:     4096,
		},
		WechatMiniApp: config.WechatMiniAppConfig{AllowMockLogin: true},
	}
	return SetupWithConfig(db, jwt, jwt, enforcer, nil, cfg)
}

func appLoginForRouterTest(t *testing.T, r http.Handler) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/wechat-login", bytes.NewBufferString(`{
		"mock":true,
		"code":"router-asset-flow",
		"nickname":"Asset Tester"
	}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	out := decodeRouterResponse(t, resp.Body.Bytes())
	if out.Code != model.CodeSuccess {
		t.Fatalf("app login failed: %+v", out)
	}
	data, ok := out.Data.(map[string]any)
	if !ok {
		t.Fatalf("expected app login data, got %#v", out.Data)
	}
	token, _ := data["token"].(string)
	if token == "" {
		raw, _ := json.Marshal(data)
		t.Fatalf("token missing from app login response: %s", raw)
	}
	return token
}
