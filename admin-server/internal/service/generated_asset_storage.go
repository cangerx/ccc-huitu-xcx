package service

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ai-xcx-admin/internal/config"
)

type GeneratedAssetStorage struct {
	base       config.StorageConfig
	settingSvc *SettingService
}

func NewGeneratedAssetStorage(base config.StorageConfig, settingSvc *SettingService) *GeneratedAssetStorage {
	return &GeneratedAssetStorage{base: base, settingSvc: settingSvc}
}

func (s *GeneratedAssetStorage) StoreDataURL(userID uint, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "data:") {
		return raw, nil
	}
	mimeType, payload, err := splitDataURL(raw)
	if err != nil {
		return "", err
	}
	decoded, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", fmt.Errorf("解析AI图片base64失败: %w", err)
	}
	storage := normalizeGeneratedStorage(s.effectiveStorage())
	if int64(len(decoded)) > storage.MaxImageSizeBytes {
		return "", errors.New("AI生成图片超过存储大小限制")
	}
	detected := http.DetectContentType(decoded)
	if !allowedGeneratedImageMime(detected) {
		return "", errors.New("AI生成图片类型不支持")
	}
	if mimeType != "" && !allowedGeneratedImageMime(mimeType) {
		return "", errors.New("AI生成图片声明类型不支持")
	}
	driver := config.NormalizeStorageDriver(storage.Driver)
	if !config.IsLocalStorageDriver(driver) {
		return "", errors.New("AI生成base64结果需要服务端对象存储上传能力，当前仅支持local存储自动转存")
	}
	ext := extFromGeneratedMime(detected)
	objectKey := fmt.Sprintf("uploads/%d/ai/%d%s", userID, time.Now().UnixNano(), ext)
	absPath, err := generatedLocalObjectPath(storage.LocalDir, objectKey)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		return "", err
	}
	if err := os.WriteFile(absPath, decoded, 0644); err != nil {
		return "", err
	}
	if publicURL := strings.TrimSpace(storage.PublicURL); publicURL != "" {
		return strings.TrimRight(publicURL, "/") + "/" + objectKey, nil
	}
	return "/" + filepath.ToSlash(objectKey), nil
}

func (s *GeneratedAssetStorage) effectiveStorage() config.StorageConfig {
	storage := s.base
	if s.settingSvc == nil {
		return storage
	}
	var setting generatedStorageSetting
	found, err := s.settingSvc.Get(SettingGroupSystem, &setting)
	if err != nil || !found {
		return storage
	}
	if setting.StorageDriver != nil {
		storage.Driver = strings.TrimSpace(*setting.StorageDriver)
	}
	if setting.StoragePublicURL != nil {
		storage.PublicURL = strings.TrimSpace(*setting.StoragePublicURL)
	}
	if setting.MaxImageSizeMB != nil && *setting.MaxImageSizeMB > 0 {
		storage.MaxImageSizeBytes = *setting.MaxImageSizeMB * 1024 * 1024
	}
	return storage
}

type generatedStorageSetting struct {
	StorageDriver    *string `json:"storageDriver"`
	StoragePublicURL *string `json:"storagePublicUrl"`
	MaxImageSizeMB   *int64  `json:"maxImageSizeMb"`
}

func splitDataURL(raw string) (string, string, error) {
	comma := strings.Index(raw, ",")
	if comma < 0 {
		return "", "", errors.New("AI图片data URL格式错误")
	}
	header := strings.TrimPrefix(raw[:comma], "data:")
	payload := strings.TrimSpace(raw[comma+1:])
	if payload == "" {
		return "", "", errors.New("AI图片base64为空")
	}
	parts := strings.Split(header, ";")
	mimeType := strings.TrimSpace(parts[0])
	hasBase64 := false
	for _, part := range parts[1:] {
		if strings.EqualFold(strings.TrimSpace(part), "base64") {
			hasBase64 = true
			break
		}
	}
	if !hasBase64 {
		return "", "", errors.New("AI图片data URL不是base64格式")
	}
	return mimeType, payload, nil
}

func normalizeGeneratedStorage(storage config.StorageConfig) config.StorageConfig {
	storage.Driver = config.NormalizeStorageDriver(storage.Driver)
	if strings.TrimSpace(storage.LocalDir) == "" {
		storage.LocalDir = "uploads"
	}
	if storage.MaxImageSizeBytes <= 0 {
		storage.MaxImageSizeBytes = 10 * 1024 * 1024
	}
	return storage
}

func generatedLocalObjectPath(localDir, objectKey string) (string, error) {
	root, err := filepath.Abs(filepath.Clean(firstNonEmptyGenerated(localDir, "uploads")))
	if err != nil {
		return "", err
	}
	key := strings.TrimSpace(strings.ReplaceAll(objectKey, "\\", "/"))
	key = strings.TrimPrefix(filepath.ToSlash(filepath.Clean("/"+key)), "/")
	if !strings.HasPrefix(key, "uploads/") || strings.Contains(key, "..") {
		return "", errors.New("invalid object key")
	}
	rel := strings.TrimPrefix(key, "uploads/")
	abs, err := filepath.Abs(filepath.Clean(filepath.Join(root, filepath.FromSlash(rel))))
	if err != nil {
		return "", err
	}
	if abs != root && !strings.HasPrefix(abs, root+string(os.PathSeparator)) {
		return "", errors.New("invalid object key")
	}
	return abs, nil
}

func allowedGeneratedImageMime(mimeType string) bool {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0])) {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		return true
	default:
		return false
	}
}

func extFromGeneratedMime(mimeType string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0])) {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	default:
		return ".jpg"
	}
}

func firstNonEmptyGenerated(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
