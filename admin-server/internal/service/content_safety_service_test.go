package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

func TestAuditAssetContentRejectsSensitiveTitle(t *testing.T) {
	result := AuditAssetContent(model.UserAsset{Title: "包含 forbidden 内容"}, ContentSafetyConfig{
		Enabled:        true,
		SensitiveWords: []string{"forbidden"},
	})
	if result.Status != model.AssetAuditRejected || !strings.Contains(result.Remark, "forbidden") {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestAuditAssetContentNormalizesPunctuationAndCase(t *testing.T) {
	result := AuditAssetContent(model.UserAsset{Title: "F o-r_b.i,d den"}, ContentSafetyConfig{
		Enabled:        true,
		SensitiveWords: []string{"forbidden"},
	})
	if result.Status != model.AssetAuditRejected {
		t.Fatalf("status = %s, want rejected", result.Status)
	}
}

func TestAuditAssetContentAllowsWhenDisabled(t *testing.T) {
	result := AuditAssetContent(model.UserAsset{Title: "forbidden"}, ContentSafetyConfig{
		Enabled:        false,
		SensitiveWords: []string{"forbidden"},
	})
	if result.Status != model.AssetAuditPending {
		t.Fatalf("status = %s, want pending", result.Status)
	}
}

func TestAuditAssetWithConfigUsesRemoteHTTPModeration(t *testing.T) {
	var got contentSafetyRemoteRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer safety-token" {
			t.Fatalf("authorization = %q", r.Header.Get("Authorization"))
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(contentSafetyRemoteResponse{
			Code:    model.CodeSuccess,
			Status:  "rejected",
			Keyword: "remote-hit",
		})
	}))
	defer server.Close()

	result := NewContentSafetyService(nil).AuditAssetWithConfig(context.Background(), model.UserAsset{
		UserID:    1001,
		AssetType: model.AssetTypeImage,
		Title:     "remote title",
		URL:       "https://cdn.example.com/a.png",
		Metadata:  `{"prompt":"remote prompt"}`,
	}, ContentSafetyConfig{
		Enabled:  true,
		Provider: "http",
		Endpoint: server.URL,
		Secret:   "safety-token",
	})

	if result.Status != model.AssetAuditRejected || !strings.Contains(result.Remark, "remote-hit") {
		t.Fatalf("unexpected remote result: %+v", result)
	}
	if got.UserID != 1001 || got.Title != "remote title" || !strings.Contains(got.Text, "remote prompt") {
		t.Fatalf("unexpected remote request: %+v", got)
	}
}

func TestProbeRemoteGatewayUsesHTTPModerationContract(t *testing.T) {
	var got contentSafetyRemoteRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer safety-token" {
			t.Fatalf("authorization = %q", r.Header.Get("Authorization"))
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(contentSafetyRemoteResponse{
			Code:   "success",
			Status: "approved",
			Remark: "probe ok",
		})
	}))
	defer server.Close()

	result, err := NewContentSafetyService(nil).ProbeRemoteGateway(context.Background(), ContentSafetyConfig{
		Enabled:   true,
		Provider:  "http",
		Endpoint:  server.URL,
		Secret:    "safety-token",
		TimeoutMS: DefaultContentSafetyTimeoutMS,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != model.AssetAuditApproved || result.Remark != "probe ok" {
		t.Fatalf("unexpected probe result: %+v", result)
	}
	if !strings.Contains(got.Text, "content safety connectivity probe") {
		t.Fatalf("unexpected probe request: %+v", got)
	}
}

func TestAuditAssetWithConfigKeepsPendingWhenRemoteFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusBadGateway)
	}))
	defer server.Close()

	result := NewContentSafetyService(nil).AuditAssetWithConfig(context.Background(), model.UserAsset{
		Title: "clean title",
	}, ContentSafetyConfig{
		Enabled:  true,
		Provider: "http",
		Endpoint: server.URL,
	})

	if result.Status != model.AssetAuditPending || !strings.Contains(result.Remark, "待人工复核") {
		t.Fatalf("unexpected failed remote result: %+v", result)
	}
}

func TestAuditAssetWithConfigSkipsRemoteAfterLocalReject(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))
	defer server.Close()

	result := NewContentSafetyService(nil).AuditAssetWithConfig(context.Background(), model.UserAsset{
		Title: "forbidden",
	}, ContentSafetyConfig{
		Enabled:        true,
		Provider:       "http",
		Endpoint:       server.URL,
		SensitiveWords: []string{"forbidden"},
	})

	if result.Status != model.AssetAuditRejected || called {
		t.Fatalf("local reject should skip remote, result=%+v called=%v", result, called)
	}
}

func TestCompleteUploadAppliesContentSafetySetting(t *testing.T) {
	db := assetServiceTestDB(t)
	if err := NewSettingService(db).Save(SettingGroupSystem, ContentSafetyConfig{
		Enabled:        true,
		SensitiveWords: []string{"forbidden"},
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}

	asset, err := NewAssetService(db).CompleteUpload(CompleteUploadInput{
		UserID:    1001,
		AssetType: model.AssetTypeImage,
		URL:       "https://cdn.example.com/a.png",
		Title:     "forbidden upload",
	})
	if err != nil {
		t.Fatal(err)
	}
	if asset.AuditStatus != model.AssetAuditRejected || !strings.Contains(asset.AuditRemark, "forbidden") {
		t.Fatalf("unexpected asset audit: %+v", asset)
	}
}

func TestCreateFromAITaskAppliesContentSafetySetting(t *testing.T) {
	db := assetServiceTestDB(t)
	if err := NewSettingService(db).Save(SettingGroupSystem, ContentSafetyConfig{
		Enabled:        true,
		SensitiveWords: []string{"forbidden"},
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}
	task := model.AITask{
		ID:          1,
		UserID:      1001,
		TaskType:    model.TaskTypeImageGen,
		Status:      model.TaskStatusSucceeded,
		ResultURL:   "https://cdn.example.com/result.png",
		InputParams: `{"prompt":"make forbidden image"}`,
		CreatedAt:   time.Now(),
	}

	asset, err := NewAssetService(db).CreateFromAITask(task)
	if err != nil {
		t.Fatal(err)
	}
	if asset == nil {
		t.Fatal("asset should be created")
	}
	if asset.AuditStatus != model.AssetAuditRejected || !strings.Contains(asset.AuditRemark, "forbidden") {
		t.Fatalf("unexpected asset audit: %+v", asset)
	}
}

func assetServiceTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.UserAsset{}, &model.UserFavorite{}, &model.SystemSetting{}, &model.SystemSettingAudit{}); err != nil {
		t.Fatal(err)
	}
	return db
}
