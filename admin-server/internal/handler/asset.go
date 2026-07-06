package handler

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
)

type AssetHandler struct {
	assetSvc   *service.AssetService
	settingSvc *service.SettingService
	storage    config.StorageConfig
}

const assetExportLimit = 5000
const assetCleanupLimit = 1000

func NewAssetHandler(db *gorm.DB, storage ...config.StorageConfig) *AssetHandler {
	return newAssetHandler(db, nil, storage...)
}

func NewAssetHandlerWithSettings(db *gorm.DB, settingSvc *service.SettingService, storage ...config.StorageConfig) *AssetHandler {
	return newAssetHandler(db, settingSvc, storage...)
}

func newAssetHandler(db *gorm.DB, settingSvc *service.SettingService, storage ...config.StorageConfig) *AssetHandler {
	cfg := defaultStorageConfig()
	if len(storage) > 0 {
		cfg = mergeStorageConfig(cfg, storage[0])
	}
	return &AssetHandler{assetSvc: service.NewAssetService(db), settingSvc: settingSvc, storage: cfg}
}

type assetStorageSetting struct {
	StorageDriver                 *string `json:"storageDriver"`
	StoragePublicURL              *string `json:"storagePublicUrl"`
	StorageEndpoint               *string `json:"storageEndpoint"`
	StorageBucket                 *string `json:"storageBucket"`
	StorageRegion                 *string `json:"storageRegion"`
	StorageAccessKey              *string `json:"storageAccessKey,omitempty"`
	StorageSecretKey              *string `json:"storageSecretKey,omitempty"`
	StorageForcePathStyle         *bool   `json:"storageForcePathStyle"`
	StoragePresignExpiresSeconds  *int    `json:"storagePresignExpiresSeconds"`
	StorageLifecycleEnabled       *bool   `json:"storageLifecycleEnabled"`
	StorageLifecycleRetentionDays *int    `json:"storageLifecycleRetentionDays"`
	MaxImageSizeMB                *int64  `json:"maxImageSizeMb"`
	MaxVideoSizeMB                *int64  `json:"maxVideoSizeMb"`
}

type uploadTokenRequest struct {
	AssetType string `json:"assetType" binding:"required"`
	FileName  string `json:"fileName"`
	MimeType  string `json:"mimeType"`
	SizeBytes int64  `json:"sizeBytes"`
}

type adminContentMediaUploadTokenRequest struct {
	FileName  string `json:"fileName"`
	MimeType  string `json:"mimeType"`
	SizeBytes int64  `json:"sizeBytes"`
	Usage     string `json:"usage"`
}

func (h *AssetHandler) GetUploadToken(c *gin.Context) {
	var req uploadTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if req.AssetType != model.AssetTypeImage && req.AssetType != model.AssetTypeVideo {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "仅支持图片或视频"))
		return
	}
	storage := h.effectiveStorage()
	if err := validateUploadMetadata(req.AssetType, req.FileName, req.MimeType, req.SizeBytes, storage); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	objectKey := uploadObjectKey(c.GetUint(middlewareUserIDKey), req.FileName)
	if config.IsObjectStorageDriver(storage.Driver) {
		token, err := presignObjectUpload(storage, objectKey, req.MimeType, time.Now())
		if err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "生成上传凭证失败: "+err.Error()))
			return
		}
		c.JSON(http.StatusOK, model.Success(gin.H{
			"uploadUrl":        token.UploadURL,
			"method":           "PUT",
			"fieldName":        "",
			"objectKey":        objectKey,
			"url":              token.PublicURL,
			"expiresIn":        token.Expires,
			"maxSizeBytes":     maxUploadSize(req.AssetType, storage),
			"allowedMimeTypes": allowedMimeTypes(req.AssetType),
			"headers":          token.Headers,
		}))
		return
	}
	c.JSON(http.StatusOK, model.Success(gin.H{
		"uploadUrl":        baseURLFromRequest(c) + "/api/v1/assets/upload",
		"method":           "POST",
		"fieldName":        "file",
		"objectKey":        objectKey,
		"maxSizeBytes":     maxUploadSize(req.AssetType, storage),
		"allowedMimeTypes": allowedMimeTypes(req.AssetType),
		"headers": gin.H{
			"Authorization": c.GetHeader("Authorization"),
		},
	}))
}

func (h *AssetHandler) GetAdminContentMediaUploadToken(c *gin.Context) {
	var req adminContentMediaUploadTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	storage := h.effectiveStorage()
	if err := validateUploadMetadata(model.AssetTypeImage, req.FileName, req.MimeType, req.SizeBytes, storage); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	objectKey := adminContentMediaObjectKey(c.GetUint(middlewareUserIDKey), req.Usage, req.FileName)
	if config.IsObjectStorageDriver(storage.Driver) {
		token, err := presignObjectUpload(storage, objectKey, req.MimeType, time.Now())
		if err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "生成上传凭证失败: "+err.Error()))
			return
		}
		c.JSON(http.StatusOK, model.Success(gin.H{
			"uploadUrl":        token.UploadURL,
			"method":           "PUT",
			"fieldName":        "",
			"objectKey":        objectKey,
			"url":              token.PublicURL,
			"expiresIn":        token.Expires,
			"maxSizeBytes":     maxUploadSize(model.AssetTypeImage, storage),
			"allowedMimeTypes": allowedMimeTypes(model.AssetTypeImage),
			"headers":          token.Headers,
		}))
		return
	}
	c.JSON(http.StatusOK, model.Success(gin.H{
		"uploadUrl":        baseURLFromRequest(c) + "/admin/content/media/upload",
		"method":           "POST",
		"fieldName":        "file",
		"objectKey":        objectKey,
		"maxSizeBytes":     maxUploadSize(model.AssetTypeImage, storage),
		"allowedMimeTypes": allowedMimeTypes(model.AssetTypeImage),
		"headers": gin.H{
			"Authorization": c.GetHeader("Authorization"),
		},
	}))
}

func (h *AssetHandler) Upload(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	storage := h.effectiveStorage()
	assetType := c.PostForm("assetType")
	if assetType != model.AssetTypeImage && assetType != model.AssetTypeVideo {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "仅支持图片或视频"))
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "请选择上传文件"))
		return
	}
	if file.Size <= 0 || file.Size > maxUploadSize(assetType, storage) {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "文件大小超出限制"))
		return
	}
	if err := validateUploadMetadata(assetType, file.Filename, file.Header.Get("Content-Type"), file.Size, storage); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == "" {
		ext = extFromAssetType(assetType)
	}
	name := fmt.Sprintf("%d_%d%s", userID, time.Now().UnixNano(), ext)
	storageRoot := filepath.Clean(storage.LocalDir)
	absDir := filepath.Clean(filepath.Join(storageRoot, fmt.Sprintf("%d", userID)))
	if err := os.MkdirAll(absDir, 0755); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "创建上传目录失败"))
		return
	}
	absPath := filepath.Clean(filepath.Join(absDir, name))
	if !strings.HasPrefix(absPath, storageRoot+string(os.PathSeparator)) {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "非法上传路径"))
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取上传文件失败"))
		return
	}
	defer src.Close()
	detectedMime, err := detectAndValidateUploadContent(src, assetType)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}

	dst, err := os.Create(absPath)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "保存上传文件失败"))
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "写入上传文件失败"))
		return
	}

	urlPath := "/" + filepath.ToSlash(filepath.Join("uploads", fmt.Sprintf("%d", userID), name))
	fileURL := baseURLFromRequest(c) + urlPath
	if strings.TrimSpace(storage.PublicURL) != "" {
		fileURL = strings.TrimRight(storage.PublicURL, "/") + urlPath
	}
	c.JSON(http.StatusOK, model.Success(gin.H{
		"url":       fileURL,
		"path":      urlPath,
		"assetType": assetType,
		"mimeType":  detectedMime,
		"sizeBytes": file.Size,
	}))
}

func (h *AssetHandler) UploadAdminContentMedia(c *gin.Context) {
	adminID := c.GetUint(middlewareUserIDKey)
	storage := h.effectiveStorage()
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "请选择上传文件"))
		return
	}
	if file.Size <= 0 || file.Size > maxUploadSize(model.AssetTypeImage, storage) {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "文件大小超出限制"))
		return
	}
	if err := validateUploadMetadata(model.AssetTypeImage, file.Filename, file.Header.Get("Content-Type"), file.Size, storage); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	usage := c.PostForm("usage")
	objectKey := adminContentMediaObjectKey(adminID, usage, file.Filename)
	absPath, err := localObjectPath(storage.LocalDir, objectKey)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "非法上传路径"))
		return
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "创建上传目录失败"))
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取上传文件失败"))
		return
	}
	defer src.Close()
	detectedMime, err := detectAndValidateUploadContent(src, model.AssetTypeImage)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}

	dst, err := os.Create(absPath)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "保存上传文件失败"))
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "写入上传文件失败"))
		return
	}

	urlPath := "/" + filepath.ToSlash(objectKey)
	fileURL := baseURLFromRequest(c) + urlPath
	if strings.TrimSpace(storage.PublicURL) != "" {
		fileURL = strings.TrimRight(storage.PublicURL, "/") + urlPath
	}
	c.JSON(http.StatusOK, model.Success(gin.H{
		"url":       fileURL,
		"path":      urlPath,
		"assetType": model.AssetTypeImage,
		"mimeType":  detectedMime,
		"sizeBytes": file.Size,
	}))
}

type completeUploadRequest struct {
	AssetType  string `json:"assetType" binding:"required"`
	URL        string `json:"url" binding:"required"`
	Title      string `json:"title"`
	MimeType   string `json:"mimeType"`
	SizeBytes  int64  `json:"sizeBytes"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	DurationMS int    `json:"durationMs"`
}

func (h *AssetHandler) CompleteUpload(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	var req completeUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.validateUploadedAssetURL(c, req.URL, h.effectiveStorage()); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	asset, err := h.assetSvc.CompleteUpload(service.CompleteUploadInput{
		UserID:     userID,
		AssetType:  req.AssetType,
		URL:        req.URL,
		Title:      req.Title,
		MimeType:   req.MimeType,
		SizeBytes:  req.SizeBytes,
		Width:      req.Width,
		Height:     req.Height,
		DurationMS: req.DurationMS,
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "登记上传文件失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(asset))
}

func (h *AssetHandler) GetAssets(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	current, size := paginate(c)
	records, total, err := h.assetSvc.ListAssets(service.AssetListFilter{
		UserID:       userID,
		AssetType:    c.Query("assetType"),
		SourceTaskID: uintQuery(c, "sourceTaskId"),
	}, current, size)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取作品列表失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func uintQuery(c *gin.Context, key string) uint {
	value, _ := strconv.ParseUint(c.Query(key), 10, 64)
	return uint(value)
}

func (h *AssetHandler) GetAdminAssets(c *gin.Context) {
	current, size := paginate(c)
	records, total, err := h.assetSvc.AdminListAssets(adminAssetFilterFromQuery(c), current, size)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取作品列表失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

type adminAssetExportRequest struct {
	UserID         uint   `json:"userId"`
	AssetType      string `json:"assetType"`
	SourceType     string `json:"sourceType"`
	Title          string `json:"title"`
	AuditStatus    string `json:"auditStatus"`
	IncludeDeleted bool   `json:"includeDeleted"`
	DeletedOnly    bool   `json:"deletedOnly"`
}

func (h *AssetHandler) ExportAdminAssets(c *gin.Context) {
	var req adminAssetExportRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	records, err := h.assetSvc.ExportAdminAssets(service.AdminAssetListFilter{
		UserID:         req.UserID,
		AssetType:      req.AssetType,
		SourceType:     req.SourceType,
		Title:          req.Title,
		AuditStatus:    req.AuditStatus,
		IncludeDeleted: req.IncludeDeleted,
		DeletedOnly:    req.DeletedOnly,
	}, assetExportLimit)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "作品资产导出失败: "+err.Error()))
		return
	}

	filename := fmt.Sprintf("assets-%s.csv", time.Now().Format("20060102150405"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Header("X-Export-Limit", strconv.Itoa(assetExportLimit))
	c.Status(http.StatusOK)
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"作品ID", "用户ID", "类型", "来源", "来源ID", "标题", "文件地址", "缩略图", "审核状态", "审核备注", "审核人ID", "审核时间", "删除时间", "创建时间", "更新时间"})
	for _, item := range records {
		_ = writer.Write([]string{
			strconv.FormatUint(uint64(item.ID), 10),
			strconv.FormatUint(uint64(item.UserID), 10),
			item.AssetType,
			item.SourceType,
			strconv.FormatUint(uint64(item.SourceID), 10),
			item.Title,
			item.URL,
			item.ThumbURL,
			item.AuditStatus,
			item.AuditRemark,
			strconv.FormatUint(uint64(item.AuditedBy), 10),
			formatOptionalTime(item.AuditedAt),
			formatOptionalTime(item.DeletedAt),
			item.CreatedAt.Format(time.RFC3339),
			item.UpdatedAt.Format(time.RFC3339),
		})
	}
	writer.Flush()
}

type cleanupDeletedAssetsRequest struct {
	RetentionDays  int  `json:"retentionDays"`
	Limit          int  `json:"limit"`
	PhysicalDelete bool `json:"physicalDelete"`
}

func (h *AssetHandler) CleanupDeletedAssets(c *gin.Context) {
	var req cleanupDeletedAssetsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if req.RetentionDays < 1 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "资产至少保留1天"))
		return
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > assetCleanupLimit {
		limit = assetCleanupLimit
	}
	cutoff := time.Now().AddDate(0, 0, -req.RetentionDays)
	records, err := h.assetSvc.ListDeletedAssetsBefore(cutoff, limit)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取待清理作品失败: "+err.Error()))
		return
	}

	result := service.AssetCleanupResult{
		Scanned: len(records),
		Cutoff:  cutoff,
		Errors:  make([]string, 0),
	}
	storage := h.effectiveStorage()
	ids := make([]uint, 0, len(records))
	for _, item := range records {
		if req.PhysicalDelete {
			ok, failed, message := h.deleteAssetFiles(c, item, storage)
			if failed {
				result.PhysicalFailed++
				if message != "" {
					result.Errors = append(result.Errors, fmt.Sprintf("asset %d: %s", item.ID, message))
				}
				continue
			}
			if ok {
				result.PhysicalDeleted++
			} else {
				result.PhysicalSkipped++
			}
		} else {
			result.PhysicalSkipped++
		}
		ids = append(ids, item.ID)
	}
	deleted, err := h.assetSvc.HardDeleteAssets(ids)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "清理作品记录失败: "+err.Error()))
		return
	}
	result.Deleted = int(deleted)
	c.JSON(http.StatusOK, model.Success(result))
}

func adminAssetFilterFromQuery(c *gin.Context) service.AdminAssetListFilter {
	userID, _ := strconv.ParseUint(c.Query("userId"), 10, 64)
	includeDeleted, _ := boolQuery(c.Query("includeDeleted"))
	deletedOnly, _ := boolQuery(c.Query("deletedOnly"))
	return service.AdminAssetListFilter{
		UserID:         uint(userID),
		AssetType:      c.Query("assetType"),
		SourceType:     c.Query("sourceType"),
		Title:          c.Query("title"),
		AuditStatus:    c.Query("auditStatus"),
		IncludeDeleted: includeDeleted,
		DeletedOnly:    deletedOnly,
	}
}

func (h *AssetHandler) deleteAssetFiles(c *gin.Context, asset model.UserAsset, storage config.StorageConfig) (bool, bool, string) {
	paths := make([]string, 0, 2)
	for _, raw := range []string{asset.URL, asset.ThumbURL} {
		path, ok := h.localAssetPath(c, raw, storage)
		if ok {
			paths = append(paths, path)
		}
	}
	seen := make(map[string]struct{}, len(paths))
	deleted := false
	for _, path := range paths {
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		if err := os.Remove(path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return deleted, true, err.Error()
		}
		deleted = true
	}
	return deleted, false, ""
}

func (h *AssetHandler) localAssetPath(c *gin.Context, raw string, storage config.StorageConfig) (string, bool) {
	if !config.IsLocalStorageDriver(storage.Driver) {
		return "", false
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	path := parsed.Path
	if parsed.Scheme != "" || parsed.Host != "" {
		path, err = h.localAssetURLPath(c, parsed, storage)
		if err != nil {
			return "", false
		}
	} else {
		path = raw
	}
	path = strings.TrimPrefix(path, "/")
	if !strings.HasPrefix(path, "uploads/") {
		return "", false
	}
	rel := strings.TrimPrefix(path, "uploads/")
	if rel == "" || strings.Contains(rel, "..") {
		return "", false
	}
	root, err := filepath.Abs(filepath.Clean(storage.LocalDir))
	if err != nil {
		return "", false
	}
	abs, err := filepath.Abs(filepath.Clean(filepath.Join(root, filepath.FromSlash(rel))))
	if err != nil {
		return "", false
	}
	if abs != root && !strings.HasPrefix(abs, root+string(os.PathSeparator)) {
		return "", false
	}
	return abs, true
}

func (h *AssetHandler) localAssetURLPath(c *gin.Context, assetURL *url.URL, storage config.StorageConfig) (string, error) {
	publicRaw := strings.TrimSpace(storage.PublicURL)
	if publicRaw == "" {
		publicRaw = baseURLFromRequest(c)
	}
	publicURL, err := url.Parse(publicRaw)
	if err != nil || publicURL.Scheme == "" || publicURL.Host == "" {
		return "", errors.New("storage public url invalid")
	}
	return storageScopedPath(assetURL, publicURL)
}

func formatOptionalTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format(time.RFC3339)
}

func (h *AssetHandler) GetAsset(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	assetID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的作品ID"))
		return
	}
	asset, err := h.assetSvc.GetAsset(userID, uint(assetID))
	if err != nil {
		h.writeAssetError(c, err, "读取作品失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(asset))
}

func (h *AssetHandler) AdminDeleteAssets(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.assetSvc.AdminDeleteAssets(req.IDs); err != nil {
		h.writeAssetError(c, err, "删除作品失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AssetHandler) AdminRestoreAssets(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.assetSvc.AdminRestoreAssets(req.IDs); err != nil {
		h.writeAssetError(c, err, "恢复作品失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

type auditAssetsRequest struct {
	IDs    []uint `json:"ids" binding:"required"`
	Status string `json:"status" binding:"required"`
	Remark string `json:"remark"`
}

func (h *AssetHandler) AdminAuditAssets(c *gin.Context) {
	var req auditAssetsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if len([]rune(req.Remark)) > 120 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "审核备注不能超过120个字符"))
		return
	}
	if err := h.assetSvc.AdminAuditAssets(req.IDs, req.Status, req.Remark, c.GetUint(middlewareUserIDKey)); err != nil {
		h.writeAssetError(c, err, "审核作品失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AssetHandler) DeleteAsset(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	assetID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的作品ID"))
		return
	}
	if err := h.assetSvc.DeleteAsset(userID, uint(assetID)); err != nil {
		h.writeAssetError(c, err, "删除作品失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

type favoriteRequest struct {
	TargetType string `json:"targetType"`
	TargetID   uint   `json:"targetId" binding:"required"`
}

func (h *AssetHandler) AddFavorite(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	var req favoriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	fav, err := h.assetSvc.CreateFavorite(userID, req.TargetType, req.TargetID)
	if err != nil {
		h.writeAssetError(c, err, "收藏失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(fav))
}

func (h *AssetHandler) DeleteFavorite(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	favoriteID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的收藏ID"))
		return
	}
	if err := h.assetSvc.DeleteFavorite(userID, uint(favoriteID)); err != nil {
		h.writeAssetError(c, err, "取消收藏失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AssetHandler) GetFavorites(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	current, size := paginate(c)
	records, total, err := h.assetSvc.ListFavorites(userID, current, size)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取收藏列表失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *AssetHandler) writeAssetError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrAssetNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "作品不存在"))
	case errors.Is(err, service.ErrFavoriteNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "收藏不存在"))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, fallback+": "+err.Error()))
	}
}

func baseURLFromRequest(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if c.Request.URL != nil && c.Request.URL.Scheme != "" {
		parsedScheme := strings.ToLower(strings.TrimSpace(c.Request.URL.Scheme))
		if parsedScheme == "http" || parsedScheme == "https" {
			scheme = parsedScheme
		}
	}
	return scheme + "://" + c.Request.Host
}

func sanitizeFileName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "." || name == "/" || name == "" {
		return "file"
	}
	return strings.NewReplacer(" ", "_", "/", "_", "\\", "_").Replace(name)
}

func uploadObjectKey(userID uint, fileName string) string {
	return fmt.Sprintf("uploads/%d/%d_%s", userID, time.Now().UnixNano(), sanitizeFileName(fileName))
}

func adminContentMediaObjectKey(adminID uint, usage, fileName string) string {
	usage = normalizeAdminContentMediaUsage(usage)
	return fmt.Sprintf("uploads/admin-content/%s/%d/%d_%s", usage, adminID, time.Now().UnixNano(), sanitizeFileName(fileName))
}

func normalizeAdminContentMediaUsage(usage string) string {
	usage = strings.ToLower(strings.TrimSpace(usage))
	switch usage {
	case "tool-cover", "template-cover", "template-preview":
		return usage
	default:
		return "content-media"
	}
}

func extFromAssetType(assetType string) string {
	if assetType == model.AssetTypeVideo {
		return ".mp4"
	}
	return ".jpg"
}

func defaultStorageConfig() config.StorageConfig {
	return config.StorageConfig{
		Driver:            "local",
		LocalDir:          "uploads",
		MaxImageSizeBytes: 10 * 1024 * 1024,
		MaxVideoSizeBytes: 100 * 1024 * 1024,
	}
}

func mergeStorageConfig(base, override config.StorageConfig) config.StorageConfig {
	if strings.TrimSpace(override.Driver) != "" {
		base.Driver = override.Driver
	}
	if strings.TrimSpace(override.LocalDir) != "" {
		base.LocalDir = override.LocalDir
	}
	if strings.TrimSpace(override.PublicURL) != "" {
		base.PublicURL = override.PublicURL
	}
	if strings.TrimSpace(override.Endpoint) != "" {
		base.Endpoint = override.Endpoint
	}
	if strings.TrimSpace(override.Bucket) != "" {
		base.Bucket = override.Bucket
	}
	if strings.TrimSpace(override.Region) != "" {
		base.Region = override.Region
	}
	if strings.TrimSpace(override.AccessKey) != "" {
		base.AccessKey = override.AccessKey
	}
	if strings.TrimSpace(override.SecretKey) != "" {
		base.SecretKey = override.SecretKey
	}
	if override.ForcePathStyle {
		base.ForcePathStyle = true
	}
	if override.PresignExpiresSeconds > 0 {
		base.PresignExpiresSeconds = override.PresignExpiresSeconds
	}
	if override.MaxImageSizeBytes > 0 {
		base.MaxImageSizeBytes = override.MaxImageSizeBytes
	}
	if override.MaxVideoSizeBytes > 0 {
		base.MaxVideoSizeBytes = override.MaxVideoSizeBytes
	}
	return base
}

func localObjectPath(localDir, objectKey string) (string, error) {
	root, err := filepath.Abs(filepath.Clean(firstNonEmptyString(localDir, "uploads")))
	if err != nil {
		return "", err
	}
	key := cleanObjectKey(objectKey)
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

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func (h *AssetHandler) effectiveStorage() config.StorageConfig {
	storage := normalizeAssetStorage(h.storage)
	if h.settingSvc == nil {
		return storage
	}
	var setting assetStorageSetting
	found, err := h.settingSvc.Get(service.SettingGroupSystem, &setting)
	if err != nil || !found {
		return storage
	}
	return normalizeAssetStorage(mergeAssetStorageSetting(storage, setting))
}

func mergeAssetStorageSetting(base config.StorageConfig, setting assetStorageSetting) config.StorageConfig {
	if setting.StorageDriver != nil {
		base.Driver = strings.TrimSpace(*setting.StorageDriver)
	}
	if setting.StoragePublicURL != nil {
		base.PublicURL = strings.TrimSpace(*setting.StoragePublicURL)
	}
	if setting.StorageEndpoint != nil {
		base.Endpoint = strings.TrimSpace(*setting.StorageEndpoint)
	}
	if setting.StorageBucket != nil {
		base.Bucket = strings.TrimSpace(*setting.StorageBucket)
	}
	if setting.StorageRegion != nil {
		base.Region = strings.TrimSpace(*setting.StorageRegion)
	}
	if setting.StorageAccessKey != nil {
		if value := strings.TrimSpace(*setting.StorageAccessKey); value != "" {
			base.AccessKey = value
		}
	}
	if setting.StorageSecretKey != nil {
		if value := strings.TrimSpace(*setting.StorageSecretKey); value != "" {
			base.SecretKey = value
		}
	}
	if setting.StorageForcePathStyle != nil {
		base.ForcePathStyle = *setting.StorageForcePathStyle
	}
	if setting.StoragePresignExpiresSeconds != nil && *setting.StoragePresignExpiresSeconds > 0 {
		base.PresignExpiresSeconds = *setting.StoragePresignExpiresSeconds
	}
	if setting.StorageLifecycleEnabled != nil {
		base.LifecycleEnabled = *setting.StorageLifecycleEnabled
	}
	if setting.StorageLifecycleRetentionDays != nil && *setting.StorageLifecycleRetentionDays > 0 {
		base.LifecycleRetentionDays = *setting.StorageLifecycleRetentionDays
	}
	if setting.MaxImageSizeMB != nil && *setting.MaxImageSizeMB > 0 {
		base.MaxImageSizeBytes = *setting.MaxImageSizeMB * 1024 * 1024
	}
	if setting.MaxVideoSizeMB != nil && *setting.MaxVideoSizeMB > 0 {
		base.MaxVideoSizeBytes = *setting.MaxVideoSizeMB * 1024 * 1024
	}
	return base
}

func normalizeAssetStorage(storage config.StorageConfig) config.StorageConfig {
	storage.Driver = config.NormalizeStorageDriver(storage.Driver)
	if strings.TrimSpace(storage.LocalDir) == "" {
		storage.LocalDir = "uploads"
	}
	if storage.PresignExpiresSeconds <= 0 {
		storage.PresignExpiresSeconds = config.DefaultStoragePresignExpiresSeconds
	}
	if storage.MaxImageSizeBytes <= 0 {
		storage.MaxImageSizeBytes = 10 * 1024 * 1024
	}
	if storage.MaxVideoSizeBytes <= 0 {
		storage.MaxVideoSizeBytes = 100 * 1024 * 1024
	}
	return storage
}

func validateUploadMetadata(assetType, fileName, mimeType string, sizeBytes int64, storage config.StorageConfig) error {
	if sizeBytes < 0 {
		return errors.New("文件大小无效")
	}
	if sizeBytes > 0 && sizeBytes > maxUploadSize(assetType, storage) {
		return errors.New("文件大小超出限制")
	}
	if fileName != "" && !isAllowedExt(assetType, strings.ToLower(filepath.Ext(fileName))) {
		return errors.New("文件扩展名不支持")
	}
	if strings.TrimSpace(mimeType) != "" && !isAllowedMime(assetType, mimeType) {
		return errors.New("文件类型不支持")
	}
	return nil
}

func detectAndValidateUploadContent(src io.ReadSeeker, assetType string) (string, error) {
	head := make([]byte, 512)
	n, readErr := src.Read(head)
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		return "", errors.New("读取上传文件失败")
	}
	detectedMime := http.DetectContentType(head[:n])
	if !isAllowedMime(assetType, detectedMime) {
		return "", errors.New("文件内容类型不匹配")
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return "", errors.New("读取上传文件失败")
	}
	return detectedMime, nil
}

func maxUploadSize(assetType string, storage config.StorageConfig) int64 {
	if assetType == model.AssetTypeVideo {
		if storage.MaxVideoSizeBytes > 0 {
			return storage.MaxVideoSizeBytes
		}
		return 100 * 1024 * 1024
	}
	if storage.MaxImageSizeBytes > 0 {
		return storage.MaxImageSizeBytes
	}
	return 10 * 1024 * 1024
}

func allowedMimeTypes(assetType string) []string {
	if assetType == model.AssetTypeVideo {
		return []string{"video/mp4", "video/quicktime", "video/x-msvideo", "video/webm"}
	}
	return []string{"image/jpeg", "image/png", "image/webp", "image/gif"}
}

func allowedExts(assetType string) []string {
	if assetType == model.AssetTypeVideo {
		return []string{".mp4", ".mov", ".avi", ".webm"}
	}
	return []string{".jpg", ".jpeg", ".png", ".webp", ".gif"}
}

func isAllowedMime(assetType, mimeType string) bool {
	mimeType = strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0]))
	for _, allowed := range allowedMimeTypes(assetType) {
		if mimeType == allowed {
			return true
		}
	}
	return false
}

func isAllowedExt(assetType, ext string) bool {
	if ext == "" {
		return true
	}
	for _, allowed := range allowedExts(assetType) {
		if ext == allowed {
			return true
		}
	}
	return false
}

func (h *AssetHandler) validateUploadedAssetURL(c *gin.Context, raw string, storage config.StorageConfig) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return errors.New("文件地址不能为空")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return errors.New("文件地址格式错误")
	}
	publicURL := strings.TrimSpace(storage.PublicURL)
	if publicURL == "" && config.IsLocalStorageDriver(storage.Driver) {
		publicURL = baseURLFromRequest(c)
	}
	public, err := url.Parse(publicURL)
	if err != nil || public.Scheme == "" || public.Host == "" {
		return errors.New("存储公开地址配置错误")
	}
	path, err := storageScopedPath(parsed, public)
	if err != nil || !isUploadsPath(path) {
		return errors.New("文件地址不属于当前存储空间")
	}
	return nil
}

func storageScopedPath(assetURL, publicURL *url.URL) (string, error) {
	if !strings.EqualFold(assetURL.Scheme, publicURL.Scheme) || !strings.EqualFold(assetURL.Host, publicURL.Host) {
		return "", errors.New("asset url host mismatch")
	}
	path := assetURL.Path
	basePath := strings.TrimRight(publicURL.Path, "/")
	if basePath != "" {
		if !strings.HasPrefix(path, basePath+"/") {
			return "", errors.New("asset url path mismatch")
		}
		path = strings.TrimPrefix(path, basePath)
	}
	return path, nil
}

func isUploadsPath(path string) bool {
	return strings.HasPrefix(strings.TrimPrefix(path, "/"), "uploads/")
}
