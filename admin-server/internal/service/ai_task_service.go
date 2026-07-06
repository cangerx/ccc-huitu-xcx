package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-xcx-admin/internal/model"
)

var (
	ErrInsufficientPoints  = errors.New("算力余额不足")
	ErrUserNotFound        = errors.New("用户不存在")
	ErrAITaskNotFound      = errors.New("AI任务不存在")
	ErrAITaskForbidden     = errors.New("无权访问该任务")
	ErrAITaskNotCancelable = errors.New("AI任务不可取消")
	ErrAITaskNotRefundable = errors.New("AI任务不可退款")
	ErrAITaskNotRetryable  = errors.New("AI任务不可重试")
	ErrInvalidTaskType     = errors.New("无效的AI任务类型")
	ErrInvalidSuiteRetry   = errors.New("无效的套图单张重试")
)

// AITaskService 负责 AI 任务的创建（含扣算力事务）与查询。
// 实际的第三方调用在 worker 里完成，本 service 只管任务生命周期的 DB 侧。
type AITaskService struct {
	db        *gorm.DB
	pointsSvc *PointsService
}

func NewAITaskService(db *gorm.DB) *AITaskService {
	return &AITaskService{db: db, pointsSvc: NewPointsService(db)}
}

type SubmitInput struct {
	UserID      uint
	ToolCode    string
	TaskType    string
	Prompt      string
	Extra       map[string]any
	AssetIDs    []uint
	InputAssets []uint
	Cost        int64 // 本次消耗的算力
}

// Submit 在一个事务里：创建 pending 任务 → 原子扣减算力账户。
// 扣费使用 UPDATE ... WHERE balance >= cost，避免并发超扣。
func (s *AITaskService) Submit(in SubmitInput) (*model.AITask, error) {
	in.TaskType = strings.TrimSpace(in.TaskType)
	if !validAITaskType(in.TaskType) {
		return nil, ErrInvalidTaskType
	}
	if in.Cost < 0 {
		in.Cost = 0
	}
	params := map[string]any{"prompt": in.Prompt}
	for k, v := range in.Extra {
		params[k] = v
	}
	if in.ToolCode != "" {
		params["toolCode"] = in.ToolCode
	}
	if len(in.AssetIDs) > 0 {
		params["assetIds"] = in.AssetIDs
	}
	inputAssets := in.InputAssets
	if len(inputAssets) == 0 {
		inputAssets = in.AssetIDs
	}
	paramsJSON, _ := json.Marshal(params)
	inputAssetsJSON, _ := json.Marshal(inputAssets)

	task := &model.AITask{
		UserID:       in.UserID,
		TaskType:     in.TaskType,
		ToolCode:     strings.TrimSpace(in.ToolCode),
		Status:       model.TaskStatusPending,
		InputParams:  string(paramsJSON),
		InputAssets:  string(inputAssetsJSON),
		RefundStatus: model.TaskRefundNone,
		CostPoints:   in.Cost,
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(task).Error; err != nil {
			return err
		}
		if err := s.createEvent(tx, task.ID, "submitted", "任务已提交", map[string]any{
			"taskType": task.TaskType,
			"toolCode": task.ToolCode,
			"cost":     task.CostPoints,
		}); err != nil {
			return err
		}
		if _, err := s.pointsSvc.Debit(
			tx,
			in.UserID,
			in.Cost,
			PointsBizAIConsume,
			strconv.FormatUint(uint64(task.ID), 10),
			"AI生成任务扣减",
		); err != nil {
			return err
		}
		if in.Cost > 0 {
			if err := s.createEvent(tx, task.ID, "charged", "算力已扣减", map[string]any{"cost": in.Cost}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (s *AITaskService) Get(taskID uint) (*model.AITask, error) {
	var task model.AITask
	if err := s.db.First(&task, taskID).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *AITaskService) GetUserTask(userID, taskID uint) (*model.AITask, error) {
	task, err := s.Get(taskID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAITaskNotFound
		}
		return nil, err
	}
	if task.UserID != userID {
		return nil, ErrAITaskForbidden
	}
	return task, nil
}

type TaskListFilter struct {
	UserID   uint
	TaskType string
	Status   string
	ToolCode string
}

type SuiteItemRetryInput struct {
	TaskID     uint
	SuiteIndex int
	Remark     string
}

func (s *AITaskService) ListUserTasks(filter TaskListFilter, current, size int) ([]model.AITask, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}
	query := s.db.Model(&model.AITask{}).Where("user_id = ?", filter.UserID)
	if strings.TrimSpace(filter.TaskType) != "" {
		query = query.Where("task_type = ?", strings.TrimSpace(filter.TaskType))
	}
	if strings.TrimSpace(filter.Status) != "" {
		query = query.Where("status = ?", strings.TrimSpace(filter.Status))
	}
	if strings.TrimSpace(filter.ToolCode) != "" {
		query = query.Where("tool_code = ?", strings.TrimSpace(filter.ToolCode))
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var records []model.AITask
	err := query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error
	return records, total, err
}

func (s *AITaskService) Cancel(userID, taskID uint) (*model.AITask, error) {
	var task model.AITask
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, taskID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrAITaskNotFound
			}
			return err
		}
		if task.UserID != userID {
			return ErrAITaskForbidden
		}
		if task.Status != model.TaskStatusPending && task.Status != model.TaskStatusProcessing {
			return ErrAITaskNotCancelable
		}
		if err := s.refundLocked(tx, &task, "AI任务取消退款"); err != nil {
			return err
		}
		now := time.Now()
		if err := tx.Model(&model.AITask{}).Where("id = ?", task.ID).Updates(map[string]any{
			"status":        model.TaskStatusCanceled,
			"error_msg":     "用户取消任务",
			"progress":      100,
			"finished_at":   &now,
			"cost_points":   0,
			"refund_status": model.TaskRefundRefunded,
		}).Error; err != nil {
			return err
		}
		task.Status = model.TaskStatusCanceled
		task.ErrorMsg = "用户取消任务"
		task.Progress = 100
		task.FinishedAt = &now
		task.CostPoints = 0
		task.RefundStatus = model.TaskRefundRefunded
		return s.createEvent(tx, task.ID, "canceled", "用户取消任务，算力已退还", nil)
	})
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// RefundIfNeeded 任务失败时退还算力（幂等：只对尚未标记退款的失败任务退一次）。
// 通过给失败任务的 cost_points 置 0 来标记"已退"，避免重复退款。
func (s *AITaskService) MarkFailedAndRefund(taskID uint, errMsg string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var task model.AITask
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, taskID).Error; err != nil {
			return err
		}
		if task.Status == model.TaskStatusCanceled || task.Status == model.TaskStatusSucceeded {
			return nil
		}
		if err := s.refundLocked(tx, &task, "AI生成任务失败退款"); err != nil {
			return err
		}
		now := time.Now()
		if err := tx.Model(&model.AITask{}).Where("id = ?", taskID).Updates(map[string]any{
			"status":        model.TaskStatusFailed,
			"error_msg":     errMsg,
			"progress":      100,
			"finished_at":   &now,
			"cost_points":   0, // 标记已退款
			"refund_status": model.TaskRefundRefunded,
		}).Error; err != nil {
			return err
		}
		return s.createEvent(tx, task.ID, "failed", errMsg, map[string]any{"refunded": task.CostPoints > 0})
	})
}

func (s *AITaskService) MarkProcessing(taskID, providerID uint) error {
	now := time.Now()
	return s.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.AITask{}).Where("id = ? AND status IN ?", taskID, []string{model.TaskStatusPending, model.TaskStatusProcessing}).Updates(map[string]any{
			"status":      model.TaskStatusProcessing,
			"provider_id": providerID,
			"progress":    10,
			"started_at":  &now,
		})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrAITaskNotCancelable
		}
		if err := s.createEvent(tx, taskID, "processing", "任务开始处理", map[string]any{"providerId": providerID}); err != nil {
			return err
		}
		return nil
	})
}

func (s *AITaskService) MarkProviderTask(taskID uint, providerTaskID string) error {
	return s.db.Model(&model.AITask{}).Where("id = ? AND status = ?", taskID, model.TaskStatusProcessing).Updates(map[string]any{
		"provider_task_id": providerTaskID,
		"progress":         20,
	}).Error
}

func (s *AITaskService) MarkSucceeded(taskID uint, resultURL string, outputAssets []uint) error {
	outputAssetsJSON, _ := json.Marshal(outputAssets)
	now := time.Now()
	return s.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.AITask{}).Where("id = ? AND status = ?", taskID, model.TaskStatusProcessing).Updates(map[string]any{
			"status":        model.TaskStatusSucceeded,
			"result_url":    resultURL,
			"output_assets": string(outputAssetsJSON),
			"progress":      100,
			"finished_at":   &now,
		})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrAITaskNotCancelable
		}
		return s.createEvent(tx, taskID, "succeeded", "任务处理成功", map[string]any{"resultUrl": resultURL})
	})
}

func (s *AITaskService) MarkOutputAssets(taskID uint, outputAssets []uint) error {
	outputAssetsJSON, _ := json.Marshal(outputAssets)
	return s.db.Model(&model.AITask{}).Where("id = ? AND status = ?", taskID, model.TaskStatusSucceeded).Update("output_assets", string(outputAssetsJSON)).Error
}

func (s *AITaskService) RecordEvent(taskID uint, eventType, message string, payload any) error {
	return s.createEvent(s.db, taskID, eventType, message, payload)
}

func (s *AITaskService) AdminRefund(taskID uint, remark string) (*model.AITask, error) {
	remark = strings.TrimSpace(remark)
	if remark == "" {
		remark = "后台人工退款"
	}
	var task model.AITask
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, taskID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrAITaskNotFound
			}
			return err
		}
		if task.CostPoints <= 0 || task.RefundStatus == model.TaskRefundRefunded {
			return ErrAITaskNotRefundable
		}
		amount := task.CostPoints
		if err := tx.Model(&model.AITask{}).Where("id = ?", task.ID).Update("refund_status", model.TaskRefundPending).Error; err != nil {
			return err
		}
		if _, err := s.pointsSvc.Credit(
			tx,
			task.UserID,
			amount,
			PointsBizAIRefund,
			strconv.FormatUint(uint64(task.ID), 10),
			"后台人工退款："+remark,
		); err != nil {
			return err
		}
		if err := tx.Model(&model.AITask{}).Where("id = ?", task.ID).Updates(map[string]any{
			"cost_points":   0,
			"refund_status": model.TaskRefundRefunded,
		}).Error; err != nil {
			return err
		}
		task.CostPoints = 0
		task.RefundStatus = model.TaskRefundRefunded
		return s.createEvent(tx, task.ID, "manual_refunded", "后台人工退款", map[string]any{
			"amount": amount,
			"remark": remark,
		})
	})
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *AITaskService) AdminRetry(taskID uint, remark string) (*model.AITask, error) {
	remark = strings.TrimSpace(remark)
	if remark == "" {
		remark = "后台人工重试"
	}
	var task model.AITask
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, taskID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrAITaskNotFound
			}
			return err
		}
		if task.Status != model.TaskStatusFailed && task.Status != model.TaskStatusCanceled {
			return ErrAITaskNotRetryable
		}
		if err := tx.Model(&model.AITask{}).Where("id = ?", task.ID).Updates(map[string]any{
			"status":           model.TaskStatusPending,
			"provider_id":      0,
			"provider_task_id": "",
			"result_url":       "",
			"error_msg":        "",
			"progress":         0,
			"started_at":       nil,
			"finished_at":      nil,
		}).Error; err != nil {
			return err
		}
		task.Status = model.TaskStatusPending
		task.ProviderID = 0
		task.ProviderTaskID = ""
		task.ResultURL = ""
		task.ErrorMsg = ""
		task.Progress = 0
		task.StartedAt = nil
		task.FinishedAt = nil
		return s.createEvent(tx, task.ID, "manual_retry", "后台人工重试", map[string]any{"remark": remark})
	})
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *AITaskService) AdminRetrySuiteItem(in SuiteItemRetryInput) (*model.AITask, error) {
	if in.SuiteIndex <= 0 {
		return nil, ErrInvalidSuiteRetry
	}
	remark := strings.TrimSpace(in.Remark)
	if remark == "" {
		remark = "后台重试套图单张"
	}
	var retryTask model.AITask
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var parent model.AITask
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&parent, in.TaskID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrAITaskNotFound
			}
			return err
		}
		if strings.TrimSpace(parent.ToolCode) != "commerce_set" || parent.TaskType != model.TaskTypeImageGen {
			return ErrInvalidSuiteRetry
		}
		params, err := parseAITaskParams(parent.InputParams)
		if err != nil {
			return err
		}
		plan, total, err := suiteRetryPlanFromParams(params, in.SuiteIndex)
		if err != nil {
			return err
		}
		params["retryParentTaskId"] = parent.ID
		params["retrySuiteIndex"] = in.SuiteIndex
		params["retrySuiteTotal"] = total
		params["retrySuiteKey"] = plan.Key
		params["retrySuiteLabel"] = plan.Label
		params["retryRemark"] = remark
		params["suiteOrchestrated"] = true
		params["suiteIndex"] = in.SuiteIndex
		params["suiteTotal"] = total
		params["suiteKey"] = plan.Key
		params["suiteLabel"] = plan.Label
		params["suiteRole"] = plan.Role
		params["suitePrompt"] = plan.Prompt
		params["outputCount"] = 1
		params["imageCount"] = 1
		params["n"] = 1
		params["count"] = 1
		prompt, _ := params["prompt"].(string)
		params["prompt"] = suiteRetryPrompt(prompt, plan, total)
		paramsJSON, _ := json.Marshal(params)

		retryTask = model.AITask{
			UserID:       parent.UserID,
			TaskType:     model.TaskTypeImageGen,
			ToolCode:     parent.ToolCode,
			Status:       model.TaskStatusPending,
			InputParams:  string(paramsJSON),
			InputAssets:  parent.InputAssets,
			RefundStatus: model.TaskRefundNone,
			CostPoints:   0,
		}
		if err := tx.Create(&retryTask).Error; err != nil {
			return err
		}
		if err := s.createEvent(tx, parent.ID, "suite_item_retry", "后台重试套图单张", map[string]any{
			"retryTaskId": retryTask.ID,
			"suiteIndex":  in.SuiteIndex,
			"suiteLabel":  plan.Label,
			"remark":      remark,
		}); err != nil {
			return err
		}
		if err := s.createEvent(tx, retryTask.ID, "submitted", "套图单张重试任务已提交", map[string]any{
			"parentTaskId": parent.ID,
			"suiteIndex":   in.SuiteIndex,
			"suiteLabel":   plan.Label,
		}); err != nil {
			return err
		}
		return s.createEvent(tx, retryTask.ID, "suite_item_retry_child", "关联父套图任务", map[string]any{
			"parentTaskId": parent.ID,
			"remark":       remark,
		})
	})
	if err != nil {
		return nil, err
	}
	return &retryTask, nil
}

func (s *AITaskService) refundLocked(tx *gorm.DB, task *model.AITask, remark string) error {
	if task.CostPoints <= 0 || task.RefundStatus == model.TaskRefundRefunded {
		return nil
	}
	if err := tx.Model(&model.AITask{}).Where("id = ?", task.ID).Update("refund_status", model.TaskRefundPending).Error; err != nil {
		return err
	}
	if _, err := s.pointsSvc.Credit(
		tx,
		task.UserID,
		task.CostPoints,
		PointsBizAIRefund,
		strconv.FormatUint(uint64(task.ID), 10),
		remark,
	); err != nil {
		return err
	}
	return s.createEvent(tx, task.ID, "refunded", remark, map[string]any{"amount": task.CostPoints})
}

func (s *AITaskService) createEvent(tx *gorm.DB, taskID uint, eventType, message string, payload any) error {
	payloadJSON := ""
	if payload != nil {
		raw, _ := json.Marshal(payload)
		payloadJSON = string(raw)
	}
	return tx.Create(&model.AITaskEvent{
		TaskID:    taskID,
		EventType: eventType,
		Message:   message,
		Payload:   payloadJSON,
	}).Error
}

func validAITaskType(taskType string) bool {
	switch taskType {
	case model.TaskTypeTextGen, model.TaskTypeImageGen, model.TaskTypeVideoGen, model.TaskTypeTTS, model.TaskTypeQualityRepair:
		return true
	default:
		return false
	}
}

type suiteRetryPlan struct {
	Index  int
	Key    string
	Label  string
	Role   string
	Desc   string
	Prompt string
}

func parseAITaskParams(raw string) (map[string]any, error) {
	params := make(map[string]any)
	if strings.TrimSpace(raw) == "" {
		return params, nil
	}
	if err := json.Unmarshal([]byte(raw), &params); err != nil {
		return nil, err
	}
	return params, nil
}

func suiteRetryPlanFromParams(params map[string]any, suiteIndex int) (suiteRetryPlan, int, error) {
	plans := suiteRetryPlans(params)
	if suiteIndex <= 0 || suiteIndex > len(plans) {
		return suiteRetryPlan{}, len(plans), ErrInvalidSuiteRetry
	}
	return plans[suiteIndex-1], len(plans), nil
}

func suiteRetryPlans(params map[string]any) []suiteRetryPlan {
	items, ok := params["structure"].([]any)
	if !ok {
		return nil
	}
	plans := make([]suiteRetryPlan, 0)
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		count := intFromAIParam(item, "count")
		for i := 0; i < count; i++ {
			plans = append(plans, suiteRetryPlan{
				Index:  len(plans) + 1,
				Key:    stringFromAIParam(item, "key"),
				Label:  stringFromAIParam(item, "label"),
				Role:   firstNonEmptyAIParam(stringFromAIParam(item, "role"), stringFromAIParam(item, "key")),
				Desc:   stringFromAIParam(item, "desc"),
				Prompt: stringFromAIParam(item, "prompt"),
			})
		}
	}
	return plans
}

func suiteRetryPrompt(basePrompt string, plan suiteRetryPlan, total int) string {
	parts := []string{
		strings.TrimSpace(basePrompt),
		"这是套图单张重试，只生成替换图片。",
		"本次只生成套图第" + strconv.Itoa(plan.Index) + "/" + strconv.Itoa(total) + "张。",
		"图片类型：" + firstNonEmptyAIParam(plan.Label, "套图") + "。",
	}
	if plan.Role != "" {
		parts = append(parts, "图片角色："+plan.Role+"。")
	}
	if plan.Desc != "" {
		parts = append(parts, "图片说明："+plan.Desc+"。")
	}
	if plan.Prompt != "" {
		parts = append(parts, "单张要求："+plan.Prompt+"。")
	}
	parts = append(parts, "必须保持与上传商品图同一商品主体、同一外观材质和统一商业视觉风格；本次只输出一张图，不要拼图，不要输出文字解释。")
	return strings.Join(parts, "\n")
}

func stringFromAIParam(params map[string]any, key string) string {
	if params == nil {
		return ""
	}
	switch value := params[key].(type) {
	case string:
		return strings.TrimSpace(value)
	default:
		return strings.TrimSpace(fmt.Sprint(value))
	}
}

func intFromAIParam(params map[string]any, key string) int {
	switch value := params[key].(type) {
	case float64:
		return int(value)
	case int:
		return value
	case int64:
		return int(value)
	default:
		return 0
	}
}

func firstNonEmptyAIParam(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}
