package service

import (
	"encoding/json"
	"errors"
	"strings"

	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

var (
	ErrInvalidQualityMode  = errors.New("无效的修复模式")
	ErrInvalidQualityScene = errors.New("无效的修复场景")
	ErrInvalidSourceAsset  = errors.New("源文件不存在或无权访问")
)

const QualityTaskCost int64 = 8

var qualityModeLabels = map[string]string{
	"hd":       "高清",
	"uhd":      "超清",
	"ai_uhd":   "AI超清",
	"portrait": "人像增强",
	"product":  "商品超清",
	"text":     "文字增强",
}

type QualityService struct {
	db       *gorm.DB
	taskSvc  *AITaskService
	assetSvc *AssetService
}

func NewQualityService(db *gorm.DB) *QualityService {
	return &QualityService{
		db:       db,
		taskSvc:  NewAITaskService(db),
		assetSvc: NewAssetService(db),
	}
}

type QualitySubmitInput struct {
	UserID        uint
	SourceAssetID uint
	Mode          string
	Scene         string
}

func (s *QualityService) SubmitTask(in QualitySubmitInput) (*model.AITask, error) {
	mode := strings.TrimSpace(in.Mode)
	if _, ok := qualityModeLabels[mode]; !ok {
		return nil, ErrInvalidQualityMode
	}

	scene := strings.TrimSpace(in.Scene)
	if scene == "" {
		scene = inferQualityScene(mode)
	}
	if scene != "general" && scene != "portrait" && scene != "product" && scene != "text" {
		return nil, ErrInvalidQualityScene
	}

	source, err := s.assetSvc.GetAsset(in.UserID, in.SourceAssetID)
	if err != nil {
		if errors.Is(err, ErrAssetNotFound) {
			return nil, ErrInvalidSourceAsset
		}
		return nil, err
	}
	if source.AssetType != model.AssetTypeImage && source.AssetType != model.AssetTypeVideo {
		return nil, ErrInvalidSourceAsset
	}

	prompt := qualityPrompt(mode, source.AssetType)
	return s.taskSvc.Submit(SubmitInput{
		UserID:      in.UserID,
		TaskType:    model.TaskTypeQualityRepair,
		ToolCode:    "quality_repair",
		Prompt:      prompt,
		AssetIDs:    []uint{source.ID},
		InputAssets: []uint{source.ID},
		Extra: map[string]any{
			"mode":          mode,
			"modeLabel":     qualityModeLabels[mode],
			"scene":         scene,
			"sourceAssetId": source.ID,
			"sourceUrl":     source.URL,
			"sourceType":    source.AssetType,
			"sourceTitle":   source.Title,
		},
		Cost: QualityTaskCost,
	})
}

func (s *QualityService) ListTasks(userID uint, current, size int) ([]model.AITask, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}

	query := s.db.Model(&model.AITask{}).Where("user_id = ? AND task_type = ?", userID, model.TaskTypeQualityRepair)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []model.AITask
	err := query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error
	return records, total, err
}

func (s *QualityService) GetTask(userID, taskID uint) (*model.AITask, error) {
	var task model.AITask
	err := s.db.Where("id = ? AND user_id = ? AND task_type = ?", taskID, userID, model.TaskTypeQualityRepair).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func inferQualityScene(mode string) string {
	switch mode {
	case "portrait", "product", "text":
		return mode
	default:
		return "general"
	}
}

func qualityPrompt(mode, assetType string) string {
	label := qualityModeLabels[mode]
	if label == "" {
		label = "画质修复"
	}
	if assetType == model.AssetTypeVideo {
		return "视频画质修复：" + label
	}
	return "图片画质修复：" + label
}

func QualityTaskInput(task model.AITask) map[string]any {
	var params map[string]any
	_ = json.Unmarshal([]byte(task.InputParams), &params)
	if params == nil {
		return map[string]any{}
	}
	return params
}
