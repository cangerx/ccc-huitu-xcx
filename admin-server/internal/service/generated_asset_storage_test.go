package service

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
)

func TestGeneratedAssetStorageStoreDataURLWritesLocalFile(t *testing.T) {
	tmp := t.TempDir()
	store := NewGeneratedAssetStorage(config.StorageConfig{
		Driver:            "local",
		LocalDir:          tmp,
		PublicURL:         "https://cdn.example.com/media/",
		MaxImageSizeBytes: 1024,
	}, nil)

	url, err := store.StoreDataURL(42, pngDataURL())
	if err != nil {
		t.Fatalf("StoreDataURL() error = %v", err)
	}
	if !strings.HasPrefix(url, "https://cdn.example.com/media/uploads/42/ai/") || !strings.HasSuffix(url, ".png") {
		t.Fatalf("StoreDataURL() url = %q", url)
	}
	objectKey := strings.TrimPrefix(url, "https://cdn.example.com/media/uploads/")
	path := filepath.Join(tmp, filepath.FromSlash(objectKey))
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("stored file missing at %s: %v", path, err)
	}
}

func TestGeneratedAssetStorageStoreDataURLReturnsLocalURLWhenPublicURLMissing(t *testing.T) {
	store := NewGeneratedAssetStorage(config.StorageConfig{
		Driver:            "local",
		LocalDir:          t.TempDir(),
		MaxImageSizeBytes: 1024,
	}, nil)

	url, err := store.StoreDataURL(7, pngDataURL())
	if err != nil {
		t.Fatalf("StoreDataURL() error = %v", err)
	}
	if !strings.HasPrefix(url, "/uploads/7/ai/") || !strings.HasSuffix(url, ".png") {
		t.Fatalf("StoreDataURL() url = %q", url)
	}
}

func TestGeneratedAssetStorageStoreDataURLRejectsObjectStorage(t *testing.T) {
	store := NewGeneratedAssetStorage(config.StorageConfig{
		Driver:            "oss",
		LocalDir:          t.TempDir(),
		MaxImageSizeBytes: 1024,
	}, nil)

	_, err := store.StoreDataURL(1, pngDataURL())
	if err == nil || !strings.Contains(err.Error(), "当前仅支持local存储自动转存") {
		t.Fatalf("StoreDataURL() error = %v", err)
	}
}

func TestGeneratedAssetStorageStoreDataURLRejectsInvalidAndOversizedImages(t *testing.T) {
	store := NewGeneratedAssetStorage(config.StorageConfig{
		Driver:            "local",
		LocalDir:          t.TempDir(),
		MaxImageSizeBytes: 4,
	}, nil)

	if _, err := store.StoreDataURL(1, "data:text/plain;base64,"+base64.StdEncoding.EncodeToString([]byte("hello"))); err == nil {
		t.Fatal("StoreDataURL() expected invalid mime error")
	}
	if _, err := store.StoreDataURL(1, pngDataURL()); err == nil || !strings.Contains(err.Error(), "超过存储大小限制") {
		t.Fatalf("StoreDataURL() oversized error = %v", err)
	}
}

func TestGeneratedAssetStorageUsesSystemSettingOverride(t *testing.T) {
	db := generatedAssetStorageTestDB(t)
	tmp := t.TempDir()
	driver := "local"
	publicURL := "https://settings.example.com"
	maxImageSizeMB := int64(1)
	if err := NewSettingService(db).Save(SettingGroupSystem, struct {
		StorageDriver    *string `json:"storageDriver"`
		StoragePublicURL *string `json:"storagePublicUrl"`
		MaxImageSizeMB   *int64  `json:"maxImageSizeMb"`
	}{
		StorageDriver:    &driver,
		StoragePublicURL: &publicURL,
		MaxImageSizeMB:   &maxImageSizeMB,
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}
	store := NewGeneratedAssetStorage(config.StorageConfig{
		Driver:            "oss",
		LocalDir:          tmp,
		MaxImageSizeBytes: 1,
	}, NewSettingService(db))

	url, err := store.StoreDataURL(3, pngDataURL())
	if err != nil {
		t.Fatalf("StoreDataURL() error = %v", err)
	}
	if !strings.HasPrefix(url, "https://settings.example.com/uploads/3/ai/") {
		t.Fatalf("StoreDataURL() url = %q", url)
	}
}

func generatedAssetStorageTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.SystemSetting{}, &model.SystemSettingAudit{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func pngDataURL() string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(onePixelPNG())
}

func onePixelPNG() []byte {
	return []byte{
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
}
