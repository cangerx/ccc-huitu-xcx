package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-xcx-admin/internal/model"
)

var (
	ErrAssetNotFound    = errors.New("作品不存在")
	ErrFavoriteNotFound = errors.New("收藏不存在")
)

type AssetService struct {
	db *gorm.DB
}

func NewAssetService(db *gorm.DB) *AssetService {
	return &AssetService{db: db}
}

type AssetListFilter struct {
	UserID       uint
	AssetType    string
	SourceTaskID uint
}

type AdminAssetListFilter struct {
	UserID         uint
	AssetType      string
	SourceType     string
	Title          string
	AuditStatus    string
	IncludeDeleted bool
	DeletedOnly    bool
}

type AssetCleanupResult struct {
	Scanned         int       `json:"scanned"`
	Deleted         int       `json:"deleted"`
	PhysicalDeleted int       `json:"physicalDeleted"`
	PhysicalSkipped int       `json:"physicalSkipped"`
	PhysicalFailed  int       `json:"physicalFailed"`
	Cutoff          time.Time `json:"cutoff"`
	Errors          []string  `json:"errors"`
}

type CompleteUploadInput struct {
	UserID     uint
	AssetType  string
	URL        string
	Title      string
	MimeType   string
	SizeBytes  int64
	Width      int
	Height     int
	DurationMS int
}

func (s *AssetService) CompleteUpload(in CompleteUploadInput) (*model.UserAsset, error) {
	assetType := strings.TrimSpace(in.AssetType)
	switch assetType {
	case model.AssetTypeImage, model.AssetTypeVideo:
	default:
		return nil, errors.New("仅支持图片或视频")
	}
	url := strings.TrimSpace(in.URL)
	if url == "" {
		return nil, errors.New("文件地址不能为空")
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		if assetType == model.AssetTypeVideo {
			title = "上传视频"
		} else {
			title = "上传图片"
		}
	}
	metadata, _ := json.Marshal(map[string]any{
		"mimeType":   in.MimeType,
		"sizeBytes":  in.SizeBytes,
		"width":      in.Width,
		"height":     in.Height,
		"durationMs": in.DurationMS,
	})

	asset := model.UserAsset{
		UserID:      in.UserID,
		AssetType:   assetType,
		SourceType:  model.AssetSourceUpload,
		SourceID:    uploadSourceID(),
		Title:       title,
		URL:         url,
		ThumbURL:    thumbFromResult(assetType, url),
		Metadata:    string(metadata),
		Visibility:  model.AssetVisibilityPrivate,
		AuditStatus: model.AssetAuditPending,
	}
	applyAssetSafetyAudit(&asset, NewContentSafetyService(NewSettingService(s.db)).AuditAsset(asset))
	if err := s.db.Create(&asset).Error; err != nil {
		return nil, err
	}
	return &asset, nil
}

func uploadSourceID() uint {
	id := uint(time.Now().UnixNano() % 2147483647)
	if id == 0 {
		return 1
	}
	return id
}

func (s *AssetService) CreateFromAITask(task model.AITask) (*model.UserAsset, error) {
	if task.Status != model.TaskStatusSucceeded || task.ResultURL == "" {
		return nil, nil
	}

	assetType := assetTypeFromTask(task.TaskType)
	title := titleFromTask(task)
	var params map[string]any
	_ = json.Unmarshal([]byte(task.InputParams), &params)
	if task.TaskType == model.TaskTypeQualityRepair {
		if sourceType, ok := params["sourceType"].(string); ok && sourceType == model.AssetTypeVideo {
			assetType = model.AssetTypeVideo
		}
	}
	metadata, _ := json.Marshal(map[string]any{
		"taskType":   task.TaskType,
		"input":      task.InputParams,
		"providerId": task.ProviderID,
	})

	asset := model.UserAsset{
		UserID:      task.UserID,
		AssetType:   assetType,
		SourceType:  model.AssetSourceAITask,
		SourceID:    task.ID,
		Title:       title,
		URL:         task.ResultURL,
		ThumbURL:    thumbFromResult(assetType, task.ResultURL),
		Metadata:    string(metadata),
		Visibility:  model.AssetVisibilityPrivate,
		AuditStatus: model.AssetAuditPending,
	}
	applyAssetSafetyAudit(&asset, NewContentSafetyService(NewSettingService(s.db)).AuditAsset(asset))

	if err := s.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "source_type"}, {Name: "source_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"title":        asset.Title,
			"url":          asset.URL,
			"thumb_url":    asset.ThumbURL,
			"metadata":     asset.Metadata,
			"audit_status": asset.AuditStatus,
			"audit_remark": asset.AuditRemark,
			"audited_at":   nil,
			"audited_by":   0,
			"deleted_at":   nil,
			"updated_at":   time.Now(),
		}),
	}).Create(&asset).Error; err != nil {
		return nil, err
	}

	var saved model.UserAsset
	if err := s.db.Where("source_type = ? AND source_id = ?", model.AssetSourceAITask, task.ID).First(&saved).Error; err != nil {
		return nil, err
	}
	return &saved, nil
}

func applyAssetSafetyAudit(asset *model.UserAsset, result ContentSafetyResult) {
	if asset == nil {
		return
	}
	if result.Status == "" {
		result.Status = model.AssetAuditPending
	}
	asset.AuditStatus = result.Status
	asset.AuditRemark = strings.TrimSpace(result.Remark)
}

func (s *AssetService) ListAssets(filter AssetListFilter, current, size int) ([]model.UserAsset, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}

	query := s.db.Model(&model.UserAsset{}).Where("user_id = ? AND deleted_at IS NULL", filter.UserID)
	if filter.AssetType != "" {
		query = query.Where("asset_type = ?", filter.AssetType)
	}
	if filter.SourceTaskID > 0 {
		query = query.Where(
			"(source_type = ? AND source_id = ?) OR (source_type = ? AND source_id > ? AND source_id < ?)",
			model.AssetSourceAITask,
			filter.SourceTaskID,
			model.AssetSourceAITaskSuite,
			filter.SourceTaskID*1000,
			(filter.SourceTaskID+1)*1000,
		)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []model.UserAsset
	if err := query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error; err != nil {
		return nil, 0, err
	}
	if err := s.attachFavoriteIDs(filter.UserID, &records); err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (s *AssetService) AdminListAssets(filter AdminAssetListFilter, current, size int) ([]model.UserAsset, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}

	query := applyAdminAssetFilter(s.db.Model(&model.UserAsset{}), filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []model.UserAsset
	if err := query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error; err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (s *AssetService) ExportAdminAssets(filter AdminAssetListFilter, limit int) ([]model.UserAsset, error) {
	if limit < 1 {
		limit = 5000
	}
	var records []model.UserAsset
	err := applyAdminAssetFilter(s.db.Model(&model.UserAsset{}), filter).
		Order("id desc").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (s *AssetService) ListDeletedAssetsBefore(cutoff time.Time, limit int) ([]model.UserAsset, error) {
	if limit < 1 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	var records []model.UserAsset
	err := s.db.Where("deleted_at IS NOT NULL AND deleted_at < ?", cutoff).
		Order("deleted_at asc, id asc").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (s *AssetService) HardDeleteAssets(ids []uint) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	res := s.db.Where("id IN ?", ids).Delete(&model.UserAsset{})
	if res.Error != nil {
		return 0, res.Error
	}
	return res.RowsAffected, nil
}

func applyAdminAssetFilter(query *gorm.DB, filter AdminAssetListFilter) *gorm.DB {
	if filter.UserID > 0 {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if assetType := strings.TrimSpace(filter.AssetType); assetType != "" {
		query = query.Where("asset_type = ?", assetType)
	}
	if sourceType := strings.TrimSpace(filter.SourceType); sourceType != "" {
		query = query.Where("source_type = ?", sourceType)
	}
	if title := strings.TrimSpace(filter.Title); title != "" {
		query = query.Where("title LIKE ?", "%"+title+"%")
	}
	if auditStatus := strings.TrimSpace(filter.AuditStatus); auditStatus != "" {
		query = query.Where("audit_status = ?", auditStatus)
	}
	if filter.DeletedOnly {
		query = query.Where("deleted_at IS NOT NULL")
	} else if !filter.IncludeDeleted {
		query = query.Where("deleted_at IS NULL")
	}
	return query
}

func (s *AssetService) GetAsset(userID, assetID uint) (*model.UserAsset, error) {
	var asset model.UserAsset
	err := s.db.Where("id = ? AND user_id = ? AND deleted_at IS NULL", assetID, userID).First(&asset).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAssetNotFound
		}
		return nil, err
	}
	var fav model.UserFavorite
	err = s.db.Where("user_id = ? AND target_type = ? AND target_id = ?", userID, model.FavoriteTargetAsset, asset.ID).First(&fav).Error
	if err == nil {
		asset.FavoriteID = fav.ID
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &asset, nil
}

func (s *AssetService) AdminDeleteAssets(ids []uint) error {
	if len(ids) == 0 {
		return ErrAssetNotFound
	}
	now := time.Now()
	res := s.db.Model(&model.UserAsset{}).Where("id IN ? AND deleted_at IS NULL", ids).Update("deleted_at", &now)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrAssetNotFound
	}
	return s.db.Where("target_type = ? AND target_id IN ?", model.FavoriteTargetAsset, ids).Delete(&model.UserFavorite{}).Error
}

func (s *AssetService) AdminRestoreAssets(ids []uint) error {
	if len(ids) == 0 {
		return ErrAssetNotFound
	}
	res := s.db.Model(&model.UserAsset{}).Where("id IN ? AND deleted_at IS NOT NULL", ids).Update("deleted_at", nil)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrAssetNotFound
	}
	return nil
}

func (s *AssetService) AdminAuditAssets(ids []uint, status, remark string, auditedBy uint) error {
	if len(ids) == 0 {
		return ErrAssetNotFound
	}
	status = strings.TrimSpace(status)
	if status != model.AssetAuditApproved && status != model.AssetAuditRejected {
		return errors.New("无效的审核状态")
	}
	now := time.Now()
	res := s.db.Model(&model.UserAsset{}).Where("id IN ?", ids).Updates(map[string]any{
		"audit_status": status,
		"audit_remark": strings.TrimSpace(remark),
		"audited_at":   &now,
		"audited_by":   auditedBy,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrAssetNotFound
	}
	return nil
}

func (s *AssetService) DeleteAsset(userID, assetID uint) error {
	now := time.Now()
	res := s.db.Model(&model.UserAsset{}).
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", assetID, userID).
		Update("deleted_at", &now)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrAssetNotFound
	}
	return s.db.Where("user_id = ? AND target_type = ? AND target_id = ?", userID, model.FavoriteTargetAsset, assetID).
		Delete(&model.UserFavorite{}).Error
}

func (s *AssetService) CreateFavorite(userID uint, targetType string, targetID uint) (*model.UserFavorite, error) {
	if targetType == "" {
		targetType = model.FavoriteTargetAsset
	}
	if targetType != model.FavoriteTargetAsset {
		return nil, ErrAssetNotFound
	}
	if _, err := s.GetAsset(userID, targetID); err != nil {
		return nil, err
	}

	fav := model.UserFavorite{
		UserID:     userID,
		TargetType: targetType,
		TargetID:   targetID,
	}
	if err := s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "target_type"}, {Name: "target_id"}},
		DoNothing: true,
	}).Create(&fav).Error; err != nil {
		return nil, err
	}
	if fav.ID == 0 {
		if err := s.db.Where("user_id = ? AND target_type = ? AND target_id = ?", userID, targetType, targetID).First(&fav).Error; err != nil {
			return nil, err
		}
	}
	return &fav, nil
}

func (s *AssetService) DeleteFavorite(userID, favoriteID uint) error {
	res := s.db.Where("id = ? AND user_id = ?", favoriteID, userID).Delete(&model.UserFavorite{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrFavoriteNotFound
	}
	return nil
}

func (s *AssetService) ListFavorites(userID uint, current, size int) ([]model.UserFavorite, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}

	query := s.db.Model(&model.UserFavorite{}).Where("user_id = ?", userID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []model.UserFavorite
	if err := query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error; err != nil {
		return nil, 0, err
	}

	assetIDs := make([]uint, 0, len(records))
	for _, fav := range records {
		if fav.TargetType == model.FavoriteTargetAsset {
			assetIDs = append(assetIDs, fav.TargetID)
		}
	}
	if len(assetIDs) == 0 {
		return records, total, nil
	}

	var assets []model.UserAsset
	if err := s.db.Where("user_id = ? AND id IN ? AND deleted_at IS NULL", userID, assetIDs).Find(&assets).Error; err != nil {
		return nil, 0, err
	}
	assetMap := make(map[uint]model.UserAsset, len(assets))
	for _, asset := range assets {
		asset.FavoriteID = favoriteIDForAsset(records, asset.ID)
		assetMap[asset.ID] = asset
	}
	for i := range records {
		if asset, ok := assetMap[records[i].TargetID]; ok {
			records[i].Asset = &asset
		}
	}
	return records, total, nil
}

func (s *AssetService) CountAssets(userID uint) (int64, error) {
	var total int64
	err := s.db.Model(&model.UserAsset{}).Where("user_id = ? AND deleted_at IS NULL", userID).Count(&total).Error
	return total, err
}

func (s *AssetService) CountFavorites(userID uint) (int64, error) {
	var total int64
	err := s.db.Model(&model.UserFavorite{}).Where("user_id = ?", userID).Count(&total).Error
	return total, err
}

func (s *AssetService) attachFavoriteIDs(userID uint, records *[]model.UserAsset) error {
	if len(*records) == 0 {
		return nil
	}
	ids := make([]uint, 0, len(*records))
	index := make(map[uint]int, len(*records))
	for i := range *records {
		ids = append(ids, (*records)[i].ID)
		index[(*records)[i].ID] = i
	}
	var favorites []model.UserFavorite
	if err := s.db.Where("user_id = ? AND target_type = ? AND target_id IN ?", userID, model.FavoriteTargetAsset, ids).Find(&favorites).Error; err != nil {
		return err
	}
	for _, fav := range favorites {
		if i, ok := index[fav.TargetID]; ok {
			(*records)[i].FavoriteID = fav.ID
		}
	}
	return nil
}

func favoriteIDForAsset(records []model.UserFavorite, assetID uint) uint {
	for _, fav := range records {
		if fav.TargetType == model.FavoriteTargetAsset && fav.TargetID == assetID {
			return fav.ID
		}
	}
	return 0
}

func assetTypeFromTask(taskType string) string {
	switch taskType {
	case model.TaskTypeTextGen:
		return model.AssetTypeText
	case model.TaskTypeImageGen:
		return model.AssetTypeImage
	case model.TaskTypeQualityRepair:
		return model.AssetTypeImage
	case model.TaskTypeVideoGen:
		return model.AssetTypeVideo
	case model.TaskTypeTTS:
		return model.AssetTypeAudio
	default:
		return "file"
	}
}

func titleFromTask(task model.AITask) string {
	var params map[string]any
	_ = json.Unmarshal([]byte(task.InputParams), &params)
	if task.TaskType == model.TaskTypeQualityRepair {
		if sourceType, ok := params["sourceType"].(string); ok && sourceType == model.AssetTypeVideo {
			return "画质修复视频"
		}
		if modeLabel, ok := params["modeLabel"].(string); ok && strings.TrimSpace(modeLabel) != "" {
			return "画质修复-" + strings.TrimSpace(modeLabel)
		}
		return "画质修复图片"
	}
	if prompt, ok := params["prompt"].(string); ok && strings.TrimSpace(prompt) != "" {
		prompt = strings.TrimSpace(prompt)
		if len([]rune(prompt)) > 24 {
			return string([]rune(prompt)[:24]) + "..."
		}
		return prompt
	}
	return fmt.Sprintf("AI作品 #%d", task.ID)
}

func thumbFromResult(assetType, result string) string {
	if assetType == model.AssetTypeImage {
		return result
	}
	return ""
}
