package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
	"ai-xcx-admin/internal/worker"
)

type AIHandler struct {
	taskSvc  *service.AITaskService
	enqueuer aiTaskEnqueuer
	db       *gorm.DB
}

type aiTaskEnqueuer interface {
	EnqueueAIGenerate(taskID uint) error
}

func NewAIHandler(taskSvc *service.AITaskService, enqueuer *worker.Enqueuer, db *gorm.DB) *AIHandler {
	return newAIHandler(taskSvc, enqueuer, db)
}

func newAIHandler(taskSvc *service.AITaskService, enqueuer aiTaskEnqueuer, db *gorm.DB) *AIHandler {
	return &AIHandler{taskSvc: taskSvc, enqueuer: enqueuer, db: db}
}

// 各任务类型的算力成本（本阶段硬编码，后续可移到配置或 ai_providers）
var taskCost = map[string]int64{
	model.TaskTypeTextGen:       1,
	model.TaskTypeImageGen:      5,
	model.TaskTypeVideoGen:      20,
	model.TaskTypeTTS:           3,
	model.TaskTypeQualityRepair: 8,
}

type generateRequest struct {
	Prompt string         `json:"prompt" binding:"required"`
	Extra  map[string]any `json:"extra"`
}

type submitAITaskRequest struct {
	ToolCode string         `json:"toolCode"`
	TaskType string         `json:"taskType"`
	Prompt   string         `json:"prompt" binding:"required"`
	Extra    map[string]any `json:"extra"`
	AssetIDs []uint         `json:"assetIds"`
}

type retrySuiteItemRequest struct {
	SuiteIndex int    `json:"suiteIndex" binding:"required"`
	Remark     string `json:"remark"`
}

// submit 各生成接口的公共逻辑：扣算力建任务 → 入队 → 返回 taskId
func (h *AIHandler) submit(c *gin.Context, taskType string) {
	var req generateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	task, err := h.taskSvc.Submit(service.SubmitInput{
		UserID:   c.GetUint(middlewareUserIDKey),
		TaskType: taskType,
		Prompt:   strings.TrimSpace(req.Prompt),
		Extra:    req.Extra,
		Cost:     taskCost[taskType],
	})
	if err != nil {
		h.writeAIError(c, err, "任务创建失败")
		return
	}
	if !h.enqueueAIGenerate(c, task) {
		return
	}
	c.JSON(http.StatusOK, model.Success(gin.H{"taskId": task.ID}))
}

func (h *AIHandler) SubmitTask(c *gin.Context) {
	var req submitAITaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	taskConfig, err := h.resolveTaskConfig(req.TaskType, req.ToolCode)
	if err != nil {
		h.writeAIError(c, err, "任务配置无效")
		return
	}
	userID := c.GetUint(middlewareUserIDKey)
	if taskConfig.VIPOnly || strings.TrimSpace(taskConfig.RequiredMemberType) != "" {
		ok, err := h.hasMembershipLevel(userID, taskConfig.RequiredMemberType)
		if err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取会员状态失败: "+err.Error()))
			return
		}
		if !ok {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, membershipRequiredMessage("工具", taskConfig.RequiredMemberType)))
			return
		}
	}
	assetIDs, err := normalizeAIAssetIDs(req.AssetIDs)
	if err != nil {
		h.writeAIError(c, err, "任务素材无效")
		return
	}
	if err := validateAIParamsWithSchema(taskConfig.ParamsSchema, req.Prompt, req.Extra, assetIDs); err != nil {
		h.writeAIError(c, err, "任务参数无效")
		return
	}
	if err := validateToolSpecificAIParams(req.ToolCode, req.Extra); err != nil {
		h.writeAIError(c, err, "任务参数无效")
		return
	}
	assetIDs, err = h.validateTaskAssets(userID, taskConfig.ParamsSchema, assetIDs)
	if err != nil {
		h.writeAIError(c, err, "任务素材无效")
		return
	}
	task, err := h.taskSvc.Submit(service.SubmitInput{
		UserID:   userID,
		ToolCode: req.ToolCode,
		TaskType: taskConfig.TaskType,
		Prompt:   strings.TrimSpace(req.Prompt),
		Extra:    req.Extra,
		AssetIDs: assetIDs,
		Cost:     taskConfig.Cost,
	})
	if err != nil {
		h.writeAIError(c, err, "任务创建失败")
		return
	}

	if !h.enqueueAIGenerate(c, task) {
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{"taskId": task.ID, "task": task}))
}

func (h *AIHandler) GenerateText(c *gin.Context)  { h.submit(c, model.TaskTypeTextGen) }
func (h *AIHandler) GenerateImage(c *gin.Context) { h.submit(c, model.TaskTypeImageGen) }
func (h *AIHandler) GenerateVideo(c *gin.Context) { h.submit(c, model.TaskTypeVideoGen) }
func (h *AIHandler) GenerateTTS(c *gin.Context)   { h.submit(c, model.TaskTypeTTS) }

func (h *AIHandler) GetTasks(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	current, size := paginate(c)
	records, total, err := h.taskSvc.ListUserTasks(service.TaskListFilter{
		UserID:   userID,
		TaskType: c.Query("taskType"),
		Status:   c.Query("status"),
		ToolCode: c.Query("toolCode"),
	}, current, size)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取任务列表失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

// GetTask 前端轮询任务状态用
func (h *AIHandler) GetTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的任务ID"))
		return
	}

	task, err := h.taskSvc.GetUserTask(c.GetUint(middlewareUserIDKey), uint(id))
	if err != nil {
		h.writeAIError(c, err, "读取任务失败")
		return
	}

	c.JSON(http.StatusOK, model.Success(task))
}

func (h *AIHandler) CancelTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的任务ID"))
		return
	}
	task, err := h.taskSvc.Cancel(c.GetUint(middlewareUserIDKey), uint(id))
	if err != nil {
		h.writeAIError(c, err, "取消任务失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(task))
}

func (h *AIHandler) RetrySuiteItem(c *gin.Context) {
	if h.enqueuer == nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "任务队列未配置"))
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的任务ID"))
		return
	}
	var req retrySuiteItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if req.SuiteIndex <= 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "套图序号不能为空"))
		return
	}
	if _, err := h.taskSvc.GetUserTask(c.GetUint(middlewareUserIDKey), uint(id)); err != nil {
		h.writeAIError(c, err, "读取任务失败")
		return
	}
	remark := strings.TrimSpace(req.Remark)
	if remark == "" {
		remark = "用户重试套图单张"
	}
	task, err := h.taskSvc.AdminRetrySuiteItem(service.SuiteItemRetryInput{
		TaskID:     uint(id),
		SuiteIndex: req.SuiteIndex,
		Remark:     remark,
	})
	if err != nil {
		h.writeAIError(c, err, "套图单张重试失败")
		return
	}
	if err := h.enqueuer.EnqueueAIGenerate(task.ID); err != nil {
		_ = h.taskSvc.MarkFailedAndRefund(task.ID, "套图单张重试入队失败: "+err.Error())
		_ = h.taskSvc.RecordEvent(task.ID, "enqueue_failed", "套图单张重试入队失败", map[string]any{"error": err.Error()})
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "套图单张重试入队失败"))
		return
	}
	_ = h.taskSvc.RecordEvent(task.ID, "suite_item_retry_enqueued", "套图单张重试已入队", nil)
	c.JSON(http.StatusOK, model.Success(gin.H{"taskId": task.ID, "task": task}))
}

type aiTaskConfig struct {
	TaskType           string
	Cost               int64
	VIPOnly            bool
	RequiredMemberType string
	ParamsSchema       string
}

func (h *AIHandler) resolveTaskConfig(taskType, toolCode string) (aiTaskConfig, error) {
	taskType = strings.TrimSpace(taskType)
	toolCode = strings.TrimSpace(toolCode)
	if toolCode != "" && h.db != nil {
		var tool model.AppTool
		err := h.db.Where("tool_key = ? AND status = ?", toolCode, model.ContentStatusEnabled).First(&tool).Error
		if err == nil {
			if strings.TrimSpace(tool.Type) != "" {
				taskType = strings.TrimSpace(tool.Type)
			}
			return aiTaskConfig{
				TaskType:           taskType,
				Cost:               tool.CostPoints,
				VIPOnly:            tool.VIPOnly,
				RequiredMemberType: tool.RequiredMemberType,
				ParamsSchema:       tool.ParamsSchema,
			}, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return aiTaskConfig{}, err
		}
	}
	cost, ok := taskCost[taskType]
	if !ok {
		return aiTaskConfig{}, service.ErrInvalidTaskType
	}
	return aiTaskConfig{TaskType: taskType, Cost: cost}, nil
}

func (h *AIHandler) hasActiveMembership(userID uint) (bool, error) {
	return service.NewVIPService(h.db, nil).HasActiveMembership(userID, time.Now())
}

func (h *AIHandler) hasMembershipLevel(userID uint, requiredMemberType string) (bool, error) {
	return service.NewVIPService(h.db, nil).HasMembershipLevel(userID, requiredMemberType, time.Now())
}

func (h *AIHandler) enqueueAIGenerate(c *gin.Context, task *model.AITask) bool {
	if h.enqueuer == nil {
		_ = h.taskSvc.MarkFailedAndRefund(task.ID, "任务队列未配置")
		_ = h.taskSvc.RecordEvent(task.ID, "enqueue_failed", "任务队列未配置", nil)
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "任务队列未配置，算力已退还"))
		return false
	}
	if err := h.enqueuer.EnqueueAIGenerate(task.ID); err != nil {
		_ = h.taskSvc.MarkFailedAndRefund(task.ID, "任务入队失败: "+err.Error())
		_ = h.taskSvc.RecordEvent(task.ID, "enqueue_failed", "任务入队失败", map[string]any{"error": err.Error()})
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "任务入队失败，算力已退还"))
		return false
	}
	_ = h.taskSvc.RecordEvent(task.ID, "enqueued", "任务已入队", nil)
	return true
}

func (h *AIHandler) writeAIError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrInsufficientPoints):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "算力余额不足"))
	case errors.Is(err, service.ErrInvalidTaskType):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的任务类型"))
	case errors.Is(err, service.ErrAITaskNotFound), errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "任务不存在"))
	case errors.Is(err, service.ErrAITaskForbidden):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无权访问该任务"))
	case errors.Is(err, service.ErrAITaskNotCancelable):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "当前状态不可取消"))
	case errors.Is(err, service.ErrInvalidSuiteRetry):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "套图单张重试参数无效"))
	case errors.Is(err, ErrAIParamSchemaInvalid):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, fallback+": "+err.Error()))
	}
}
