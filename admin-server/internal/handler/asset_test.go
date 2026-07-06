package handler

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/middleware"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
)

type responseBody struct {
	Code string         `json:"code"`
	Msg  string         `json:"msg"`
	Data map[string]any `json:"data"`
}

var onePixelPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

func TestGetUploadTokenReturnsLimits(t *testing.T) {
	router := assetTestRouter(t)
	body := bytes.NewBufferString(`{"assetType":"image","fileName":"a.png","mimeType":"image/png","sizeBytes":64}`)
	req := httptest.NewRequest(http.MethodPost, "/upload-token", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["maxSizeBytes"].(float64) != 1024 {
		t.Fatalf("unexpected maxSizeBytes: %#v", out.Data["maxSizeBytes"])
	}
	if _, ok := out.Data["allowedMimeTypes"].([]any); !ok {
		t.Fatalf("allowedMimeTypes missing: %#v", out.Data)
	}
	if out.Data["method"] != "POST" {
		t.Fatalf("method = %#v", out.Data["method"])
	}
	if out.Data["fieldName"] != "file" {
		t.Fatalf("fieldName = %#v", out.Data["fieldName"])
	}
}

func TestGetUploadTokenIgnoresUntrustedForwardedProto(t *testing.T) {
	router := assetTestRouter(t)
	body := bytes.NewBufferString(`{"assetType":"image","fileName":"a.png","mimeType":"image/png","sizeBytes":64}`)
	req := httptest.NewRequest(http.MethodPost, "http://api.local/upload-token", body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-Proto", "javascript")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	uploadURL, _ := out.Data["uploadUrl"].(string)
	if uploadURL != "http://api.local/api/v1/assets/upload" {
		t.Fatalf("unexpected uploadUrl: %q", uploadURL)
	}
	if strings.Contains(uploadURL, "javascript") {
		t.Fatalf("uploadUrl should not trust forwarded proto: %q", uploadURL)
	}
}

func TestBaseURLFromTLSRequestUsesHTTPS(t *testing.T) {
	router := assetTestRouter(t)
	body := bytes.NewBufferString(`{"assetType":"image","fileName":"a.png","mimeType":"image/png","sizeBytes":64}`)
	req := httptest.NewRequest(http.MethodPost, "https://api.local/upload-token", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["uploadUrl"] != "https://api.local/api/v1/assets/upload" {
		t.Fatalf("unexpected uploadUrl: %#v", out.Data["uploadUrl"])
	}
}

func TestGetUploadTokenReturnsS3PresignedPut(t *testing.T) {
	router := assetTestRouterWithStorage(t, config.StorageConfig{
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
	})
	body := bytes.NewBufferString(`{"assetType":"image","fileName":"a.png","mimeType":"image/png","sizeBytes":64}`)
	req := httptest.NewRequest(http.MethodPost, "/upload-token", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["method"] != "PUT" {
		t.Fatalf("method = %#v", out.Data["method"])
	}
	if out.Data["url"] == "" || !strings.HasPrefix(out.Data["url"].(string), "https://cdn.example.com/media/uploads/1/") {
		t.Fatalf("unexpected public url: %#v", out.Data["url"])
	}
	uploadURL, err := url.Parse(out.Data["uploadUrl"].(string))
	if err != nil {
		t.Fatal(err)
	}
	query := uploadURL.Query()
	for _, key := range []string{"X-Amz-Algorithm", "X-Amz-Credential", "X-Amz-Date", "X-Amz-Expires", "X-Amz-SignedHeaders", "X-Amz-Signature"} {
		if query.Get(key) == "" {
			t.Fatalf("%s missing from uploadUrl: %s", key, uploadURL.String())
		}
	}
	if query.Get("X-Amz-Expires") != "600" {
		t.Fatalf("unexpected expires: %s", query.Get("X-Amz-Expires"))
	}
	headers, ok := out.Data["headers"].(map[string]any)
	if !ok {
		t.Fatalf("headers missing: %#v", out.Data["headers"])
	}
	if headers["Content-Type"] != "image/png" {
		t.Fatalf("unexpected Content-Type header: %#v", headers)
	}
}

func TestGetUploadTokenUsesDynamicStorageSetting(t *testing.T) {
	router, db := assetTestRouterWithSettings(t, config.StorageConfig{
		Driver:            "local",
		LocalDir:          filepath.Join(t.TempDir(), "uploads"),
		MaxImageSizeBytes: 1024,
		MaxVideoSizeBytes: 4096,
	})
	accessKey := "DYNAMICAK"
	secretKey := "dynamic-secret"
	if err := service.NewSettingService(db).Save(service.SettingGroupSystem, assetStorageSetting{
		StorageDriver:                stringPtr("oss"),
		StoragePublicURL:             stringPtr("https://cdn.dynamic.example.com/media"),
		StorageEndpoint:              stringPtr("https://oss-cn-hangzhou.aliyuncs.com"),
		StorageBucket:                stringPtr("dynamic-media"),
		StorageRegion:                stringPtr("oss-cn-hangzhou"),
		StorageAccessKey:             &accessKey,
		StorageSecretKey:             &secretKey,
		StoragePresignExpiresSeconds: intPtr(300),
		MaxImageSizeMB:               int64Ptr(2),
		MaxVideoSizeMB:               int64Ptr(8),
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}
	body := bytes.NewBufferString(`{"assetType":"image","fileName":"a.png","mimeType":"image/png","sizeBytes":64}`)
	req := httptest.NewRequest(http.MethodPost, "/upload-token", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["method"] != "PUT" {
		t.Fatalf("method = %#v", out.Data["method"])
	}
	if out.Data["maxSizeBytes"].(float64) != 2*1024*1024 {
		t.Fatalf("unexpected maxSizeBytes: %#v", out.Data["maxSizeBytes"])
	}
	if out.Data["url"] == "" || !strings.HasPrefix(out.Data["url"].(string), "https://cdn.dynamic.example.com/media/uploads/1/") {
		t.Fatalf("unexpected public url: %#v", out.Data["url"])
	}
	uploadURL, err := url.Parse(out.Data["uploadUrl"].(string))
	if err != nil {
		t.Fatal(err)
	}
	if uploadURL.Host != "dynamic-media.oss-cn-hangzhou.aliyuncs.com" {
		t.Fatalf("unexpected upload host: %s", uploadURL.Host)
	}
	if uploadURL.Query().Get("X-Amz-Expires") != "300" {
		t.Fatalf("unexpected expires: %s", uploadURL.Query().Get("X-Amz-Expires"))
	}
	if !strings.Contains(uploadURL.Query().Get("X-Amz-Credential"), accessKey+"/") {
		t.Fatalf("unexpected credential: %s", uploadURL.Query().Get("X-Amz-Credential"))
	}
}

func TestCompleteUploadUsesDynamicStoragePublicURL(t *testing.T) {
	router, db := assetTestRouterWithSettings(t, config.StorageConfig{
		Driver:            "s3",
		PublicURL:         "https://old-cdn.example.com/media",
		MaxImageSizeBytes: 1024,
		MaxVideoSizeBytes: 4096,
	})
	if err := service.NewSettingService(db).Save(service.SettingGroupSystem, assetStorageSetting{
		StorageDriver:    stringPtr("s3"),
		StoragePublicURL: stringPtr("https://new-cdn.example.com/media"),
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}
	body := bytes.NewBufferString(`{
		"assetType":"image",
		"url":"https://new-cdn.example.com/media/uploads/1/source.png",
		"title":"source.png",
		"mimeType":"image/png",
		"sizeBytes":64,
		"width":1,
		"height":1
	}`)
	req := httptest.NewRequest(http.MethodPost, "/complete", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["url"] != "https://new-cdn.example.com/media/uploads/1/source.png" {
		t.Fatalf("unexpected asset url: %#v", out.Data["url"])
	}
}

func TestCompleteUploadAcceptsCurrentStoragePublicURL(t *testing.T) {
	router := assetTestRouterWithStorage(t, config.StorageConfig{
		Driver:            "s3",
		PublicURL:         "https://cdn.example.com/media",
		MaxImageSizeBytes: 1024,
		MaxVideoSizeBytes: 4096,
	})
	body := bytes.NewBufferString(`{
		"assetType":"image",
		"url":"https://cdn.example.com/media/uploads/1/source.png",
		"title":"source.png",
		"mimeType":"image/png",
		"sizeBytes":64,
		"width":1,
		"height":1
	}`)
	req := httptest.NewRequest(http.MethodPost, "/complete", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["url"] != "https://cdn.example.com/media/uploads/1/source.png" {
		t.Fatalf("unexpected asset url: %#v", out.Data["url"])
	}
	if out.Data["sourceType"] != model.AssetSourceUpload {
		t.Fatalf("unexpected source type: %#v", out.Data["sourceType"])
	}
}

func TestCompleteUploadRejectsForeignObjectURL(t *testing.T) {
	router := assetTestRouterWithStorage(t, config.StorageConfig{
		Driver:            "s3",
		PublicURL:         "https://cdn.example.com/media",
		MaxImageSizeBytes: 1024,
		MaxVideoSizeBytes: 4096,
	})
	body := bytes.NewBufferString(`{"assetType":"image","url":"https://evil.example.com/media/uploads/1/source.png"}`)
	req := httptest.NewRequest(http.MethodPost, "/complete", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code == model.CodeSuccess {
		t.Fatalf("expected foreign url to be rejected, got %+v", out)
	}
	if !strings.Contains(out.Msg, "不属于当前存储空间") {
		t.Fatalf("unexpected message: %s", out.Msg)
	}
}

func TestCompleteUploadRejectsForeignLocalURL(t *testing.T) {
	router := assetTestRouter(t)
	body := bytes.NewBufferString(`{"assetType":"image","url":"https://cdn.example.com/uploads/1/source.png"}`)
	req := httptest.NewRequest(http.MethodPost, "http://api.local/complete", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code == model.CodeSuccess {
		t.Fatalf("expected foreign local url to be rejected, got %+v", out)
	}
	if !strings.Contains(out.Msg, "不属于当前存储空间") {
		t.Fatalf("unexpected message: %s", out.Msg)
	}
}

func TestUploadAcceptsValidImage(t *testing.T) {
	router := assetTestRouter(t)
	req := multipartUploadRequest(t, "image", "ok.png", "image/png", onePixelPNG)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["mimeType"] != "image/png" {
		t.Fatalf("unexpected mimeType: %#v", out.Data["mimeType"])
	}
}

func TestUploadRejectsMismatchedContent(t *testing.T) {
	router := assetTestRouter(t)
	req := multipartUploadRequest(t, "image", "bad.png", "image/png", []byte("not an image"))
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code == model.CodeSuccess {
		t.Fatal("expected upload to be rejected")
	}
}

func TestUploadRejectsOversizedFile(t *testing.T) {
	router := assetTestRouter(t)
	req := multipartUploadRequest(t, "image", "large.png", "image/png", bytes.Repeat([]byte{0xff}, 2048))
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code == model.CodeSuccess {
		t.Fatal("expected oversized upload to be rejected")
	}
}

func TestAdminContentMediaUploadStoresLocalFile(t *testing.T) {
	storageRoot := filepath.Join(t.TempDir(), "uploads")
	router := assetTestRouterWithStorage(t, config.StorageConfig{
		LocalDir:          storageRoot,
		PublicURL:         "https://cdn.example.com/media",
		MaxImageSizeBytes: 1024,
		MaxVideoSizeBytes: 4096,
	})
	req := multipartAdminContentMediaUploadRequest(t, "tool-cover", "cover.png", "image/png", onePixelPNG)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	urlValue, _ := out.Data["url"].(string)
	if !strings.HasPrefix(urlValue, "https://cdn.example.com/media/uploads/admin-content/tool-cover/1/") {
		t.Fatalf("unexpected media url: %#v", out.Data["url"])
	}
	pathValue, _ := out.Data["path"].(string)
	if !strings.HasPrefix(pathValue, "/uploads/admin-content/tool-cover/1/") {
		t.Fatalf("unexpected media path: %#v", out.Data["path"])
	}
	absPath := filepath.Join(storageRoot, strings.TrimPrefix(pathValue, "/uploads/"))
	if _, err := os.Stat(absPath); err != nil {
		t.Fatalf("uploaded media file should exist: %v", err)
	}
}

func TestAdminContentMediaUploadRejectsMismatchedContent(t *testing.T) {
	router := assetTestRouter(t)
	req := multipartAdminContentMediaUploadRequest(t, "tool-cover", "bad.png", "image/png", []byte("not an image"))
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code == model.CodeSuccess {
		t.Fatal("expected media upload to be rejected")
	}
}

func TestAdminContentMediaUploadTokenUsesDynamicObjectStorage(t *testing.T) {
	router, db := assetTestRouterWithSettings(t, config.StorageConfig{
		Driver:            "local",
		LocalDir:          filepath.Join(t.TempDir(), "uploads"),
		MaxImageSizeBytes: 1024,
		MaxVideoSizeBytes: 4096,
	})
	accessKey := "ADMINAK"
	secretKey := "admin-secret"
	if err := service.NewSettingService(db).Save(service.SettingGroupSystem, assetStorageSetting{
		StorageDriver:                stringPtr("s3"),
		StoragePublicURL:             stringPtr("https://cdn.example.com/media"),
		StorageEndpoint:              stringPtr("https://s3.example.com"),
		StorageBucket:                stringPtr("media"),
		StorageRegion:                stringPtr("us-east-1"),
		StorageAccessKey:             &accessKey,
		StorageSecretKey:             &secretKey,
		StoragePresignExpiresSeconds: intPtr(180),
		MaxImageSizeMB:               int64Ptr(3),
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}
	body := bytes.NewBufferString(`{"fileName":"cover.png","mimeType":"image/png","sizeBytes":64,"usage":"template-preview"}`)
	req := httptest.NewRequest(http.MethodPost, "/admin-content/media/upload-token", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["method"] != "PUT" {
		t.Fatalf("method = %#v", out.Data["method"])
	}
	if out.Data["maxSizeBytes"].(float64) != 3*1024*1024 {
		t.Fatalf("unexpected maxSizeBytes: %#v", out.Data["maxSizeBytes"])
	}
	if !strings.HasPrefix(out.Data["objectKey"].(string), "uploads/admin-content/template-preview/1/") {
		t.Fatalf("unexpected object key: %#v", out.Data["objectKey"])
	}
	if !strings.HasPrefix(out.Data["url"].(string), "https://cdn.example.com/media/uploads/admin-content/template-preview/1/") {
		t.Fatalf("unexpected public url: %#v", out.Data["url"])
	}
	uploadURL, err := url.Parse(out.Data["uploadUrl"].(string))
	if err != nil {
		t.Fatal(err)
	}
	if uploadURL.Query().Get("X-Amz-Expires") != "180" {
		t.Fatalf("unexpected expires: %s", uploadURL.Query().Get("X-Amz-Expires"))
	}
	if !strings.Contains(uploadURL.Query().Get("X-Amz-Credential"), accessKey+"/") {
		t.Fatalf("unexpected credential: %s", uploadURL.Query().Get("X-Amz-Credential"))
	}
}

func TestGetAssetsFiltersCommerceSuiteBySourceTaskID(t *testing.T) {
	router, db := assetTestRouterDB(t)
	assets := []model.UserAsset{
		{
			UserID:      1,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceAITask,
			SourceID:    42,
			Title:       "首图",
			URL:         "https://cdn.example.com/42-1.png",
			Visibility:  model.AssetVisibilityPrivate,
			AuditStatus: model.AssetAuditApproved,
		},
		{
			UserID:      1,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceAITaskSuite,
			SourceID:    42002,
			Title:       "套图2",
			URL:         "https://cdn.example.com/42-2.png",
			Visibility:  model.AssetVisibilityPrivate,
			AuditStatus: model.AssetAuditApproved,
		},
		{
			UserID:      1,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceAITaskSuite,
			SourceID:    43002,
			Title:       "其他任务",
			URL:         "https://cdn.example.com/43-2.png",
			Visibility:  model.AssetVisibilityPrivate,
			AuditStatus: model.AssetAuditApproved,
		},
		{
			UserID:      2,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceAITaskSuite,
			SourceID:    42003,
			Title:       "其他用户",
			URL:         "https://cdn.example.com/42-3.png",
			Visibility:  model.AssetVisibilityPrivate,
			AuditStatus: model.AssetAuditApproved,
		},
	}
	for i := range assets {
		if err := db.Create(&assets[i]).Error; err != nil {
			t.Fatal(err)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/assets?sourceTaskId=42&assetType=image", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["total"].(float64) != 2 {
		t.Fatalf("expected 2 suite assets, got %+v", out.Data)
	}
	records, ok := out.Data["records"].([]any)
	if !ok || len(records) != 2 {
		t.Fatalf("unexpected records: %#v", out.Data["records"])
	}
	for _, raw := range records {
		record := raw.(map[string]any)
		title := record["title"].(string)
		if title != "首图" && title != "套图2" {
			t.Fatalf("unexpected record leaked into suite filter: %#v", record)
		}
	}
}

func TestAdminAuditAssetsUpdatesStatus(t *testing.T) {
	router, db := adminAssetTestRouter(t)
	asset := model.UserAsset{
		UserID:      8,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceUpload,
		SourceID:    1001,
		Title:       "待审核作品",
		URL:         "https://cdn.example.com/a.png",
		Visibility:  model.AssetVisibilityPrivate,
		AuditStatus: model.AssetAuditPending,
	}
	if err := db.Create(&asset).Error; err != nil {
		t.Fatal(err)
	}
	body := bytes.NewBufferString(`{"ids":[` + strconv.FormatUint(uint64(asset.ID), 10) + `],"status":"rejected","remark":"违规内容"}`)
	req := httptest.NewRequest(http.MethodPut, "/admin/assets/audit", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	var saved model.UserAsset
	if err := db.First(&saved, asset.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.AuditStatus != model.AssetAuditRejected {
		t.Fatalf("audit status = %s", saved.AuditStatus)
	}
	if saved.AuditRemark != "违规内容" {
		t.Fatalf("audit remark = %q", saved.AuditRemark)
	}
	if saved.AuditedBy != 99 {
		t.Fatalf("audited by = %d", saved.AuditedBy)
	}
	if saved.AuditedAt == nil {
		t.Fatal("audited at should be set")
	}
}

func TestAdminAuditAssetsRejectsInvalidStatus(t *testing.T) {
	router, db := adminAssetTestRouter(t)
	asset := model.UserAsset{
		UserID:      8,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceUpload,
		SourceID:    1002,
		Title:       "待审核作品",
		URL:         "https://cdn.example.com/a.png",
		Visibility:  model.AssetVisibilityPrivate,
		AuditStatus: model.AssetAuditPending,
	}
	if err := db.Create(&asset).Error; err != nil {
		t.Fatal(err)
	}
	body := bytes.NewBufferString(`{"ids":[` + strconv.FormatUint(uint64(asset.ID), 10) + `],"status":"pending"}`)
	req := httptest.NewRequest(http.MethodPut, "/admin/assets/audit", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code == model.CodeSuccess {
		t.Fatal("expected invalid status to be rejected")
	}
	var saved model.UserAsset
	if err := db.First(&saved, asset.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.AuditStatus != model.AssetAuditPending {
		t.Fatalf("audit status changed to %s", saved.AuditStatus)
	}
}

func TestExportAdminAssetsWritesFilteredCSV(t *testing.T) {
	router, db := adminAssetTestRouter(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	deletedAt := now.Add(time.Hour)
	assets := []model.UserAsset{
		{
			UserID:      8,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    1001,
			Title:       "导出图片",
			URL:         "https://cdn.example.com/a.png",
			ThumbURL:    "https://cdn.example.com/a.thumb.png",
			Visibility:  model.AssetVisibilityPrivate,
			AuditStatus: model.AssetAuditApproved,
			AuditRemark: "ok",
			AuditedAt:   &now,
			AuditedBy:   99,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			UserID:      8,
			AssetType:   model.AssetTypeVideo,
			SourceType:  model.AssetSourceAITask,
			SourceID:    1002,
			Title:       "已删视频",
			URL:         "https://cdn.example.com/b.mp4",
			Visibility:  model.AssetVisibilityPrivate,
			AuditStatus: model.AssetAuditApproved,
			DeletedAt:   &deletedAt,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			UserID:      9,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    1003,
			Title:       "其他用户图片",
			URL:         "https://cdn.example.com/c.png",
			Visibility:  model.AssetVisibilityPrivate,
			AuditStatus: model.AssetAuditRejected,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}
	for i := range assets {
		if err := db.Create(&assets[i]).Error; err != nil {
			t.Fatal(err)
		}
	}

	body := bytes.NewBufferString(`{"userId":8,"auditStatus":"approved","includeDeleted":true}`)
	req := httptest.NewRequest(http.MethodPost, "/admin/assets/export", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d", resp.Code)
	}
	if got := resp.Header().Get("Content-Type"); !strings.Contains(got, "text/csv") {
		t.Fatalf("content type = %s", got)
	}
	if resp.Header().Get("X-Export-Limit") != "5000" {
		t.Fatalf("export limit = %s", resp.Header().Get("X-Export-Limit"))
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(resp.Body.String(), "\uFEFF"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("rows = %#v", rows)
	}
	if rows[0][0] != "作品ID" || rows[0][6] != "文件地址" {
		t.Fatalf("unexpected header: %#v", rows[0])
	}
	if rows[1][5] != "已删视频" || rows[1][12] == "" {
		t.Fatalf("deleted approved asset should be first with deleted time: %#v", rows[1])
	}
	if rows[2][5] != "导出图片" || rows[2][8] != model.AssetAuditApproved || rows[2][10] != "99" {
		t.Fatalf("unexpected active asset row: %#v", rows[2])
	}
	if strings.Contains(resp.Body.String(), "其他用户图片") {
		t.Fatalf("csv should not contain filtered out asset: %s", resp.Body.String())
	}
}

func TestCleanupDeletedAssetsHardDeletesExpiredLocalFiles(t *testing.T) {
	storageRoot := filepath.Join(t.TempDir(), "uploads")
	router, db := adminAssetTestRouterWithStorage(t, config.StorageConfig{LocalDir: storageRoot})
	oldDeletedAt := time.Now().AddDate(0, 0, -10)
	recentDeletedAt := time.Now().AddDate(0, 0, -1)
	oldPath := filepath.Join(storageRoot, "8", "old.png")
	recentPath := filepath.Join(storageRoot, "8", "recent.png")
	if err := os.MkdirAll(filepath.Dir(oldPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldPath, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(recentPath, []byte("recent"), 0644); err != nil {
		t.Fatal(err)
	}
	assets := []model.UserAsset{
		{
			UserID:      8,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    2001,
			Title:       "超期删除",
			URL:         "http://api.local/uploads/8/old.png",
			ThumbURL:    "http://api.local/uploads/8/old.png",
			Visibility:  model.AssetVisibilityPrivate,
			AuditStatus: model.AssetAuditApproved,
			DeletedAt:   &oldDeletedAt,
		},
		{
			UserID:      8,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    2002,
			Title:       "近期删除",
			URL:         "http://api.local/uploads/8/recent.png",
			Visibility:  model.AssetVisibilityPrivate,
			AuditStatus: model.AssetAuditApproved,
			DeletedAt:   &recentDeletedAt,
		},
		{
			UserID:      8,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    2003,
			Title:       "正常作品",
			URL:         "http://api.local/uploads/8/active.png",
			Visibility:  model.AssetVisibilityPrivate,
			AuditStatus: model.AssetAuditApproved,
		},
	}
	for i := range assets {
		if err := db.Create(&assets[i]).Error; err != nil {
			t.Fatal(err)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "http://api.local/admin/assets/cleanup", bytes.NewBufferString(`{"retentionDays":7,"limit":100,"physicalDelete":true}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["scanned"].(float64) != 1 || out.Data["deleted"].(float64) != 1 || out.Data["physicalDeleted"].(float64) != 1 {
		t.Fatalf("unexpected cleanup result: %+v", out.Data)
	}
	if _, err := os.Stat(oldPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old file should be removed, stat err=%v", err)
	}
	if _, err := os.Stat(recentPath); err != nil {
		t.Fatalf("recent file should be kept: %v", err)
	}
	var count int64
	if err := db.Model(&model.UserAsset{}).Where("id = ?", assets[0].ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("old asset record should be deleted")
	}
	if err := db.Model(&model.UserAsset{}).Where("id = ?", assets[1].ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("recent deleted asset should be kept")
	}
}

func TestCleanupDeletedAssetsSkipsExternalFiles(t *testing.T) {
	storageRoot := filepath.Join(t.TempDir(), "uploads")
	router, db := adminAssetTestRouterWithStorage(t, config.StorageConfig{LocalDir: storageRoot})
	oldDeletedAt := time.Now().AddDate(0, 0, -10)
	externalPath := filepath.Join(storageRoot, "8", "external.png")
	if err := os.MkdirAll(filepath.Dir(externalPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(externalPath, []byte("external"), 0644); err != nil {
		t.Fatal(err)
	}
	asset := model.UserAsset{
		UserID:      8,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceUpload,
		SourceID:    3001,
		Title:       "外部文件",
		URL:         "https://cdn.example.com/uploads/8/external.png",
		Visibility:  model.AssetVisibilityPrivate,
		AuditStatus: model.AssetAuditApproved,
		DeletedAt:   &oldDeletedAt,
	}
	if err := db.Create(&asset).Error; err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "http://api.local/admin/assets/cleanup", bytes.NewBufferString(`{"retentionDays":7,"physicalDelete":true}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["deleted"].(float64) != 1 || out.Data["physicalSkipped"].(float64) != 1 || out.Data["physicalDeleted"].(float64) != 0 {
		t.Fatalf("unexpected cleanup result: %+v", out.Data)
	}
	if _, err := os.Stat(externalPath); err != nil {
		t.Fatalf("external file path should not be removed by foreign url: %v", err)
	}
}

func assetTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	return assetTestRouterWithStorage(t, config.StorageConfig{
		LocalDir:          filepath.Join(t.TempDir(), "uploads"),
		MaxImageSizeBytes: 1024,
		MaxVideoSizeBytes: 4096,
	})
}

func assetTestRouterWithStorage(t *testing.T, storage config.StorageConfig) *gin.Engine {
	t.Helper()
	router, _ := newAssetTestRouter(t, storage, false)
	return router
}

func assetTestRouterWithSettings(t *testing.T, storage config.StorageConfig) (*gin.Engine, *gorm.DB) {
	t.Helper()
	return newAssetTestRouter(t, storage, true)
}

func assetTestRouterDB(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	return newAssetTestRouter(t, config.StorageConfig{
		LocalDir:          filepath.Join(t.TempDir(), "uploads"),
		MaxImageSizeBytes: 1024,
		MaxVideoSizeBytes: 4096,
	}, false)
}

func newAssetTestRouter(t *testing.T, storage config.StorageConfig, withSettings bool) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.UserAsset{}, &model.UserFavorite{}, &model.SystemSetting{}, &model.SystemSettingAudit{}); err != nil {
		t.Fatal(err)
	}
	var handler *AssetHandler
	if withSettings {
		handler = NewAssetHandlerWithSettings(db, service.NewSettingService(db), storage)
	} else {
		handler = NewAssetHandler(db, storage)
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.CtxUserIDKey, uint(1))
		c.Next()
	})
	router.POST("/upload-token", handler.GetUploadToken)
	router.POST("/upload", handler.Upload)
	router.POST("/complete", handler.CompleteUpload)
	router.GET("/assets", handler.GetAssets)
	router.POST("/admin-content/media/upload-token", handler.GetAdminContentMediaUploadToken)
	router.POST("/admin-content/media/upload", handler.UploadAdminContentMedia)
	return router, db
}

func adminAssetTestRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	return adminAssetTestRouterWithStorage(t, config.StorageConfig{LocalDir: filepath.Join(t.TempDir(), "uploads")})
}

func adminAssetTestRouterWithStorage(t *testing.T, storage config.StorageConfig) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.UserAsset{}, &model.UserFavorite{}); err != nil {
		t.Fatal(err)
	}
	handler := NewAssetHandler(db, storage)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.CtxUserIDKey, uint(99))
		c.Next()
	})
	router.PUT("/admin/assets/audit", handler.AdminAuditAssets)
	router.POST("/admin/assets/export", handler.ExportAdminAssets)
	router.POST("/admin/assets/cleanup", handler.CleanupDeletedAssets)
	return router, db
}

func multipartUploadRequest(t *testing.T, assetType, fileName, contentType string, payload []byte) *http.Request {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	if err := writer.WriteField("assetType", assetType); err != nil {
		t.Fatal(err)
	}
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", `form-data; name="file"; filename="`+fileName+`"`)
	partHeader.Set("Content-Type", contentType)
	part, err := writer.CreatePart(partHeader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func multipartAdminContentMediaUploadRequest(t *testing.T, usage, fileName, contentType string, payload []byte) *http.Request {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	if err := writer.WriteField("usage", usage); err != nil {
		t.Fatal(err)
	}
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", `form-data; name="file"; filename="`+fileName+`"`)
	partHeader.Set("Content-Type", contentType)
	part, err := writer.CreatePart(partHeader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/admin-content/media/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func stringPtr(value string) *string {
	return &value
}

func intPtr(value int) *int {
	return &value
}

func int64Ptr(value int64) *int64 {
	return &value
}

func decodeResponse(t *testing.T, reader io.Reader) responseBody {
	t.Helper()
	var out responseBody
	if err := json.NewDecoder(reader).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}
