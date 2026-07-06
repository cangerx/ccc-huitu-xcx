package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
	"ai-xcx-admin/internal/worker"
)

type AdminAIHandler struct {
	db          *gorm.DB
	providerSvc *service.AIProviderService
	taskSvc     *service.AITaskService
	enqueuer    *worker.Enqueuer
	cfg         config.Config
	settingSvc  *service.SettingService
}

type providerErrorCategorySpec struct {
	Key        string
	Label      string
	Suggestion string
	Patterns   []string
}

var providerErrorCategorySpecs = []providerErrorCategorySpec{
	{
		Key:        "auth",
		Label:      "密钥/鉴权",
		Suggestion: "检查 AI 渠道 apiKey、Secret Ref、环境变量和厂商账号权限，保存后重新测试和探活。",
		Patterns:   []string{"api_key", "api key", "secret", "secret ref", "unauthorized", "forbidden", "401", "403", "authentication", "invalid key", "鉴权", "密钥"},
	},
	{
		Key:        "quota",
		Label:      "额度/余额",
		Suggestion: "检查厂商账号余额、套餐额度、计费开关和模型使用权限，必要时切换备用渠道。",
		Patterns:   []string{"quota", "insufficient_quota", "billing", "balance", "credits", "payment required", "余额", "额度", "欠费"},
	},
	{
		Key:        "rate_limit",
		Label:      "限流",
		Suggestion: "降低渠道 QPS、稍后重试，或启用备用 provider 分担请求。",
		Patterns:   []string{"rate limit", "rate_limit", "too many requests", "429", "qps", "限流", "频率"},
	},
	{
		Key:        "timeout",
		Label:      "超时",
		Suggestion: "检查厂商响应耗时、网络和 worker 队列，必要时调大渠道 timeoutMs。",
		Patterns:   []string{"timeout", "timed out", "deadline", "context canceled", "超时"},
	},
	{
		Key:        "storage_url",
		Label:      "素材地址",
		Suggestion: "检查存储 Public URL，真实图片上游不能访问 localhost、内网地址或非公网 HTTP 地址。",
		Patterns:   []string{"public url", "localhost", "127.0.0.1", "private url", "storage", "url reference", "download url", "公网", "内网"},
	},
	{
		Key:        "reference_asset",
		Label:      "参考图",
		Suggestion: "检查用户上传资产 URL、后端下载权限、multipart 转发和图片渠道参考图测试。",
		Patterns:   []string{"reference image", "image download", "download failed", "multipart", "asset", "参考图", "素材"},
	},
	{
		Key:        "provider_unavailable",
		Label:      "无可用渠道",
		Suggestion: "启用真实 text_gen/image_gen 渠道，停用 mock 后重新执行联调清单。",
		Patterns:   []string{"no provider", "no candidate", "mock provider", "mock channel", "未启用", "没有启用", "无可用"},
	},
	{
		Key:        "invalid_request",
		Label:      "参数/模型",
		Suggestion: "检查模型名、requestMode、modelProfile、尺寸比例和厂商参数映射。",
		Patterns:   []string{"bad_request", "invalid_request", "invalid parameter", "invalid model", "model not found", "400", "参数", "模型不存在"},
	},
	{
		Key:        "provider_error",
		Label:      "上游服务",
		Suggestion: "查看厂商状态页、服务商任务 ID 和原始错误，必要时临时切换渠道。",
		Patterns:   []string{"internal error", "server error", "bad gateway", "service unavailable", "500", "502", "503", "504", "上游"},
	},
}

func NewAdminAIHandler(db *gorm.DB, providerSvc *service.AIProviderService, enqueuer ...*worker.Enqueuer) *AdminAIHandler {
	return NewAdminAIHandlerWithConfig(db, providerSvc, config.Config{}, enqueuer...)
}

func NewAdminAIHandlerWithConfig(db *gorm.DB, providerSvc *service.AIProviderService, cfg config.Config, enqueuer ...*worker.Enqueuer) *AdminAIHandler {
	return NewAdminAIHandlerWithSettings(db, providerSvc, cfg, nil, enqueuer...)
}

func NewAdminAIHandlerWithSettings(db *gorm.DB, providerSvc *service.AIProviderService, cfg config.Config, settingSvc *service.SettingService, enqueuer ...*worker.Enqueuer) *AdminAIHandler {
	var q *worker.Enqueuer
	if len(enqueuer) > 0 {
		q = enqueuer[0]
	}
	return &AdminAIHandler{db: db, providerSvc: providerSvc, taskSvc: service.NewAITaskService(db), enqueuer: q, cfg: cfg, settingSvc: settingSvc}
}

type aiProviderRequest struct {
	ID             uint    `json:"id"`
	Name           string  `json:"name" binding:"required"`
	Capability     string  `json:"capability" binding:"required"`
	ChannelType    string  `json:"channelType"`
	BaseURL        string  `json:"baseURL"`
	APIKey         string  `json:"apiKey"`
	ModelName      string  `json:"modelName"`
	TimeoutMS      int     `json:"timeoutMs"`
	RateLimitQPS   float64 `json:"rateLimitQps"`
	ConfigJSON     string  `json:"configJson"`
	SecretRef      string  `json:"secretRef"`
	CostPerCall    float64 `json:"costPerCall"`
	Priority       int     `json:"priority"`
	Enabled        bool    `json:"enabled"`
	HealthStatus   string  `json:"healthStatus"`
	RecentFailRate float64 `json:"recentFailRate"`
}

type aiProviderProbeRequest struct {
	ProbeMode string `json:"probeMode"`
}

func (h *AdminAIHandler) GetProviderList(c *gin.Context) {
	current, size := paginate(c)
	var enabled *bool
	if v, ok := boolQueryAny(c, "enabled"); ok {
		enabled = &v
	}
	records, total, err := h.providerSvc.List(service.AIProviderListFilter{
		Name:         c.Query("name"),
		Capability:   c.Query("capability"),
		ChannelType:  c.Query("channelType"),
		HealthStatus: c.Query("healthStatus"),
		Enabled:      enabled,
	}, current, size)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取AI渠道失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *AdminAIHandler) GetCommerceSuiteReadiness(c *gin.Context) {
	report, err := h.providerSvc.CommerceSuiteReadinessWithSettings(h.cfg.Storage, h.settingSvc)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取电商套图联调就绪状态失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(report))
}

func (h *AdminAIHandler) AddProvider(c *gin.Context) {
	var req aiProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.providerSvc.Create(providerInputFromRequest(req)); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "创建AI渠道失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AdminAIHandler) UpdateProvider(c *gin.Context) {
	var req aiProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if req.ID == 0 {
		if id, ok := parseOptionalUintParam(c, "id"); ok {
			req.ID = id
		} else {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
			return
		}
	}
	if err := h.providerSvc.Update(providerInputFromRequest(req)); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "更新AI渠道失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AdminAIHandler) DeleteProvider(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.providerSvc.Delete(req.IDs); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "删除AI渠道失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AdminAIHandler) TestProvider(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req aiProviderProbeRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	result, err := h.providerSvc.TestProviderWithMode(id, req.ProbeMode)
	if err != nil {
		h.writeProviderError(c, err, "渠道测试失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

func (h *AdminAIHandler) HealthCheckProvider(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	result, err := h.providerSvc.HealthCheck(id)
	if err != nil {
		h.writeProviderError(c, err, "渠道健康检查失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

func (h *AdminAIHandler) ListProviderModels(c *gin.Context) {
	var req aiProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if req.ID == 0 {
		if id, ok := parseOptionalUintParam(c, "id"); ok {
			req.ID = id
		}
	}
	models, err := h.providerSvc.ListModels(providerInputFromRequest(req))
	if err != nil {
		h.writeProviderError(c, err, "获取模型列表失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(models))
}

func (h *AdminAIHandler) GetTaskList(c *gin.Context) {
	current, size := paginate(c)
	query := h.db.Model(&model.AITask{})
	if v := c.Query("id"); v != "" {
		if id, err := strconv.ParseUint(v, 10, 64); err == nil {
			query = query.Where("id = ?", uint(id))
		}
	}
	if v := c.Query("taskType"); v != "" {
		query = query.Where("task_type = ?", v)
	}
	if v := c.Query("toolCode"); v != "" {
		query = query.Where("tool_code = ?", v)
	}
	if v := c.Query("status"); v != "" {
		query = query.Where("status = ?", v)
	}
	if v := c.Query("providerId"); v != "" {
		if id, err := strconv.ParseUint(v, 10, 64); err == nil {
			query = query.Where("provider_id = ?", uint(id))
		}
	}
	if v := c.Query("userId"); v != "" {
		if id, err := strconv.ParseUint(v, 10, 64); err == nil {
			query = query.Where("user_id = ?", uint(id))
		}
	}

	var total int64
	query.Count(&total)

	var records []model.AITask
	query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records)

	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *AdminAIHandler) GetTaskDetail(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	detail, err := h.buildTaskDetail(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "AI任务不存在"))
			return
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取AI任务详情失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(detail))
}

type adminAITaskRefundRequest struct {
	Remark string `json:"remark" binding:"required"`
}

func (h *AdminAIHandler) RefundTask(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req adminAITaskRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	req.Remark = strings.TrimSpace(req.Remark)
	if req.Remark == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "退款原因不能为空"))
		return
	}
	if len([]rune(req.Remark)) > 120 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "退款原因不能超过120个字符"))
		return
	}
	task, err := h.taskSvc.AdminRefund(id, req.Remark)
	if err != nil {
		h.writeTaskError(c, err, "AI任务人工退款失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(task))
}

type adminAITaskRetryRequest struct {
	Remark string `json:"remark" binding:"required"`
}

type adminAITaskSuiteItemRetryRequest struct {
	SuiteIndex int    `json:"suiteIndex" binding:"required"`
	Remark     string `json:"remark" binding:"required"`
}

func (h *AdminAIHandler) RetryTask(c *gin.Context) {
	if h.enqueuer == nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "AI任务队列未配置"))
		return
	}
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req adminAITaskRetryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	req.Remark = strings.TrimSpace(req.Remark)
	if req.Remark == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "重试原因不能为空"))
		return
	}
	if len([]rune(req.Remark)) > 120 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "重试原因不能超过120个字符"))
		return
	}
	task, err := h.taskSvc.AdminRetry(id, req.Remark)
	if err != nil {
		h.writeTaskError(c, err, "AI任务人工重试失败")
		return
	}
	if err := h.enqueuer.EnqueueAIGenerate(task.ID); err != nil {
		_ = h.taskSvc.MarkFailedAndRefund(task.ID, "人工重试入队失败: "+err.Error())
		_ = h.taskSvc.RecordEvent(task.ID, "enqueue_failed", "人工重试入队失败", map[string]any{"error": err.Error()})
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "人工重试入队失败，任务已标记失败"))
		return
	}
	_ = h.taskSvc.RecordEvent(task.ID, "manual_retry_enqueued", "人工重试已入队", nil)
	c.JSON(http.StatusOK, model.Success(task))
}

func (h *AdminAIHandler) RetryTaskSuiteItem(c *gin.Context) {
	if h.enqueuer == nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "AI任务队列未配置"))
		return
	}
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req adminAITaskSuiteItemRetryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	req.Remark = strings.TrimSpace(req.Remark)
	if req.SuiteIndex <= 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "套图序号不能为空"))
		return
	}
	if req.Remark == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "重试原因不能为空"))
		return
	}
	if len([]rune(req.Remark)) > 120 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "重试原因不能超过120个字符"))
		return
	}
	task, err := h.taskSvc.AdminRetrySuiteItem(service.SuiteItemRetryInput{
		TaskID:     id,
		SuiteIndex: req.SuiteIndex,
		Remark:     req.Remark,
	})
	if err != nil {
		h.writeTaskError(c, err, "套图单张重试失败")
		return
	}
	if err := h.enqueuer.EnqueueAIGenerate(task.ID); err != nil {
		_ = h.taskSvc.MarkFailedAndRefund(task.ID, "套图单张重试入队失败: "+err.Error())
		_ = h.taskSvc.RecordEvent(task.ID, "enqueue_failed", "套图单张重试入队失败", map[string]any{"error": err.Error()})
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "套图单张重试入队失败，子任务已标记失败"))
		return
	}
	_ = h.taskSvc.RecordEvent(task.ID, "suite_item_retry_enqueued", "套图单张重试已入队", nil)
	c.JSON(http.StatusOK, model.Success(task))
}

func (h *AdminAIHandler) GetCallLogList(c *gin.Context) {
	current, size := paginate(c)
	query := h.db.Model(&model.ProviderCallLog{})
	if v := c.Query("id"); v != "" {
		if id, err := strconv.ParseUint(v, 10, 64); err == nil {
			query = query.Where("id = ?", uint(id))
		}
	}
	if v := c.Query("taskId"); v != "" {
		if id, err := strconv.ParseUint(v, 10, 64); err == nil {
			query = query.Where("task_id = ?", uint(id))
		}
	}
	if v := c.Query("providerId"); v != "" {
		if id, err := strconv.ParseUint(v, 10, 64); err == nil {
			query = query.Where("provider_id = ?", uint(id))
		}
	}
	if v := c.Query("channelType"); v != "" {
		query = query.Where("channel_type = ?", v)
	}
	if v := c.Query("callType"); v != "" {
		query = query.Where("call_type = ?", v)
	}
	if v := c.Query("suiteIndex"); v != "" {
		if index, err := strconv.Atoi(v); err == nil {
			query = query.Where("suite_index = ?", index)
		}
	}
	if v, ok := boolQueryAny(c, "success"); ok {
		query = query.Where("success = ?", v)
	}
	errorCategory := strings.TrimSpace(c.Query("errorCategory"))

	var total int64
	countQuery := query.Session(&gorm.Session{})
	if errorCategory == "" {
		countQuery.Count(&total)
	}

	var records []model.ProviderCallLog
	if errorCategory == "" {
		query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records)
	} else {
		if !validProviderErrorCategory(errorCategory) {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "错误分类不存在"))
			return
		}
		var all []model.ProviderCallLog
		query.Order("id desc").Find(&all)
		filtered := make([]model.ProviderCallLog, 0, len(all))
		for _, item := range all {
			if classifyProviderCallLog(item).Category == errorCategory {
				filtered = append(filtered, item)
			}
		}
		total = int64(len(filtered))
		start := (current - 1) * size
		if start < len(filtered) {
			end := start + size
			if end > len(filtered) {
				end = len(filtered)
			}
			records = filtered[start:end]
		} else {
			records = make([]model.ProviderCallLog, 0)
		}
	}

	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: enrichProviderCallLogs(records)}))
}

type providerCallLogResponse struct {
	model.ProviderCallLog
	ErrorCategory      string `json:"errorCategory"`
	ErrorCategoryLabel string `json:"errorCategoryLabel"`
	ErrorSuggestion    string `json:"errorSuggestion"`
}

type providerErrorClassification struct {
	Category   string
	Label      string
	Suggestion string
}

type commerceSuiteCostSummary struct {
	Days         int                         `json:"days"`
	Since        time.Time                   `json:"since"`
	GeneratedAt  time.Time                   `json:"generatedAt"`
	Overview     commerceSuiteCostOverview   `json:"overview"`
	BySuiteLabel []commerceSuiteCostLabelRow `json:"bySuiteLabel"`
	RecentTasks  []commerceSuiteCostTaskRow  `json:"recentTasks"`
	RiskTasks    []commerceSuiteCostTaskRow  `json:"riskTasks"`
}

type commerceSuiteCostOverview struct {
	TaskCount          int64   `json:"taskCount"`
	SuiteCallCount     int64   `json:"suiteCallCount"`
	SuiteSuccessCount  int64   `json:"suiteSuccessCount"`
	SuiteFailedCount   int64   `json:"suiteFailedCount"`
	ProviderCost       float64 `json:"providerCost"`
	PointsCharged      int64   `json:"pointsCharged"`
	AvgLatencyMS       float64 `json:"avgLatencyMs"`
	AvgProviderCost    float64 `json:"avgProviderCost"`
	AvgPointsPerTask   float64 `json:"avgPointsPerTask"`
	CostPerPoint       float64 `json:"costPerPoint"`
	ProviderTaskCount  int64   `json:"providerTaskCount"`
	SummaryRecordCount int64   `json:"summaryRecordCount"`
	RiskTaskCount      int64   `json:"riskTaskCount"`
	HighCostTaskCount  int64   `json:"highCostTaskCount"`
	FailedTaskCount    int64   `json:"failedTaskCount"`
}

type commerceSuiteCostLabelRow struct {
	SuiteKey      string  `json:"suiteKey"`
	SuiteLabel    string  `json:"suiteLabel"`
	CallCount     int64   `json:"callCount"`
	SuccessCount  int64   `json:"successCount"`
	FailedCount   int64   `json:"failedCount"`
	ProviderCost  float64 `json:"providerCost"`
	AvgLatencyMS  float64 `json:"avgLatencyMs"`
	LastCreatedAt string  `json:"lastCreatedAt"`
	RiskLevel     string  `json:"riskLevel"`
	RiskReasons   string  `json:"riskReasons"`
}

type commerceSuiteCostTaskRow struct {
	TaskID            uint      `json:"taskId"`
	UserID            uint      `json:"userId"`
	Status            string    `json:"status"`
	SuiteTotal        int64     `json:"suiteTotal"`
	SuiteCallCount    int64     `json:"suiteCallCount"`
	SuiteSuccessCount int64     `json:"suiteSuccessCount"`
	SuiteFailedCount  int64     `json:"suiteFailedCount"`
	ProviderCost      float64   `json:"providerCost"`
	PointsCharged     int64     `json:"pointsCharged"`
	ProviderCount     int64     `json:"providerCount"`
	AvgLatencyMS      float64   `json:"avgLatencyMs"`
	CreatedAt         time.Time `json:"createdAt"`
	LastCallAt        string    `json:"lastCallAt"`
	RiskLevel         string    `json:"riskLevel"`
	RiskReasons       string    `json:"riskReasons"`
}

func (h *AdminAIHandler) GetCommerceSuiteCostSummary(c *gin.Context) {
	days := intQueryInRange(c, "days", 30, 1, 180)
	limit := intQueryInRange(c, "limit", 20, 1, 100)
	since := time.Now().AddDate(0, 0, -days)

	query := h.db.Table("provider_call_logs AS logs").
		Joins("JOIN ai_tasks AS tasks ON tasks.id = logs.task_id").
		Where("tasks.tool_code = ?", "commerce_set").
		Where("logs.created_at >= ?", since)

	if raw := strings.TrimSpace(c.Query("taskId")); raw != "" {
		if id, err := strconv.ParseUint(raw, 10, 64); err == nil && id > 0 {
			query = query.Where("logs.task_id = ?", uint(id))
		}
	}
	if raw := strings.TrimSpace(c.Query("providerId")); raw != "" {
		if id, err := strconv.ParseUint(raw, 10, 64); err == nil && id > 0 {
			query = query.Where("logs.provider_id = ?", uint(id))
		}
	}

	var overview commerceSuiteCostOverview
	if err := query.Session(&gorm.Session{}).
		Select(`
			COUNT(DISTINCT tasks.id) AS task_count,
			COALESCE(SUM(CASE WHEN logs.call_type = ? THEN 1 ELSE 0 END), 0) AS suite_call_count,
			COALESCE(SUM(CASE WHEN logs.call_type = ? AND logs.success THEN 1 ELSE 0 END), 0) AS suite_success_count,
			COALESCE(SUM(CASE WHEN logs.call_type = ? AND NOT logs.success THEN 1 ELSE 0 END), 0) AS suite_failed_count,
			COALESCE(SUM(CASE WHEN logs.call_type = ? THEN logs.actual_cost ELSE 0 END), 0) AS provider_cost,
			COALESCE(SUM(CASE WHEN logs.call_type = ? THEN logs.points_charged ELSE 0 END), 0) AS points_charged,
			COALESCE(AVG(CASE WHEN logs.call_type = ? THEN logs.latency_ms ELSE NULL END), 0) AS avg_latency_ms,
			COUNT(DISTINCT CASE WHEN logs.call_type = ? THEN logs.provider_id ELSE NULL END) AS provider_task_count,
			COALESCE(SUM(CASE WHEN logs.call_type = ? THEN 1 ELSE 0 END), 0) AS summary_record_count
		`,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeTaskSummary,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeTaskSummary,
		).
		Scan(&overview).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取套图成本汇总失败: "+err.Error()))
		return
	}
	if overview.SuiteCallCount > 0 {
		overview.AvgProviderCost = overview.ProviderCost / float64(overview.SuiteCallCount)
	}
	if overview.TaskCount > 0 {
		overview.AvgPointsPerTask = float64(overview.PointsCharged) / float64(overview.TaskCount)
	}
	if overview.PointsCharged > 0 {
		overview.CostPerPoint = overview.ProviderCost / float64(overview.PointsCharged)
	}

	bySuiteLabel := make([]commerceSuiteCostLabelRow, 0)
	if err := query.Session(&gorm.Session{}).
		Where("logs.call_type = ?", model.ProviderCallTypeSuiteItem).
		Select(`
			logs.suite_key AS suite_key,
			COALESCE(NULLIF(logs.suite_label, ''), '未命名') AS suite_label,
			COUNT(*) AS call_count,
			COALESCE(SUM(CASE WHEN logs.success THEN 1 ELSE 0 END), 0) AS success_count,
			COALESCE(SUM(CASE WHEN NOT logs.success THEN 1 ELSE 0 END), 0) AS failed_count,
			COALESCE(SUM(logs.actual_cost), 0) AS provider_cost,
			COALESCE(AVG(logs.latency_ms), 0) AS avg_latency_ms,
			MAX(logs.created_at) AS last_created_at
		`).
		Group("logs.suite_key, COALESCE(NULLIF(logs.suite_label, ''), '未命名')").
		Order("provider_cost DESC, call_count DESC").
		Limit(20).
		Scan(&bySuiteLabel).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取套图类型成本失败: "+err.Error()))
		return
	}
	applySuiteLabelRisk(bySuiteLabel, overview)

	recentTasks := make([]commerceSuiteCostTaskRow, 0)
	if err := query.Session(&gorm.Session{}).
		Select(`
			tasks.id AS task_id,
			tasks.user_id AS user_id,
			tasks.status AS status,
			COALESCE(MAX(CASE WHEN logs.call_type = ? THEN logs.suite_total ELSE 0 END), 0) AS suite_total,
			COALESCE(SUM(CASE WHEN logs.call_type = ? THEN 1 ELSE 0 END), 0) AS suite_call_count,
			COALESCE(SUM(CASE WHEN logs.call_type = ? AND logs.success THEN 1 ELSE 0 END), 0) AS suite_success_count,
			COALESCE(SUM(CASE WHEN logs.call_type = ? AND NOT logs.success THEN 1 ELSE 0 END), 0) AS suite_failed_count,
			COALESCE(SUM(CASE WHEN logs.call_type = ? THEN logs.actual_cost ELSE 0 END), 0) AS provider_cost,
			COALESCE(SUM(CASE WHEN logs.call_type = ? THEN logs.points_charged ELSE 0 END), 0) AS points_charged,
			COUNT(DISTINCT CASE WHEN logs.call_type = ? THEN logs.provider_id ELSE NULL END) AS provider_count,
			COALESCE(AVG(CASE WHEN logs.call_type = ? THEN logs.latency_ms ELSE NULL END), 0) AS avg_latency_ms,
			tasks.created_at AS created_at,
			MAX(logs.created_at) AS last_call_at
		`,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeTaskSummary,
			model.ProviderCallTypeSuiteItem,
			model.ProviderCallTypeSuiteItem,
		).
		Group("tasks.id, tasks.user_id, tasks.status, tasks.created_at").
		Order("last_call_at DESC").
		Limit(limit).
		Scan(&recentTasks).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取套图任务成本失败: "+err.Error()))
		return
	}
	applySuiteTaskRisk(recentTasks, overview)
	riskTasks := make([]commerceSuiteCostTaskRow, 0)
	for _, task := range recentTasks {
		if task.RiskLevel != "" {
			riskTasks = append(riskTasks, task)
		}
	}
	overview.RiskTaskCount = int64(len(riskTasks))
	for _, task := range riskTasks {
		if strings.Contains(task.RiskReasons, "成本") {
			overview.HighCostTaskCount++
		}
		if task.SuiteFailedCount > 0 || strings.Contains(task.RiskReasons, "失败") {
			overview.FailedTaskCount++
		}
	}

	c.JSON(http.StatusOK, model.Success(commerceSuiteCostSummary{
		Days:         days,
		Since:        since,
		GeneratedAt:  time.Now(),
		Overview:     overview,
		BySuiteLabel: bySuiteLabel,
		RecentTasks:  recentTasks,
		RiskTasks:    riskTasks,
	}))
}

func enrichProviderCallLogs(records []model.ProviderCallLog) []providerCallLogResponse {
	result := make([]providerCallLogResponse, 0, len(records))
	for _, record := range records {
		classification := classifyProviderCallLog(record)
		result = append(result, providerCallLogResponse{
			ProviderCallLog:    record,
			ErrorCategory:      classification.Category,
			ErrorCategoryLabel: classification.Label,
			ErrorSuggestion:    classification.Suggestion,
		})
	}
	return result
}

func classifyProviderCallLog(record model.ProviderCallLog) providerErrorClassification {
	if record.Success {
		return providerErrorClassification{}
	}
	text := strings.ToLower(strings.TrimSpace(record.ErrorCode + " " + record.ErrorMessage))
	if text != "" {
		for _, spec := range providerErrorCategorySpecs {
			for _, pattern := range spec.Patterns {
				if strings.Contains(text, strings.ToLower(pattern)) {
					return providerErrorClassification{Category: spec.Key, Label: spec.Label, Suggestion: spec.Suggestion}
				}
			}
		}
	}
	return providerErrorClassification{
		Category:   "unknown",
		Label:      "未分类",
		Suggestion: "查看 Provider 调用日志原始错误、厂商任务 ID 和渠道配置，确认后补充错误码字典。",
	}
}

func validProviderErrorCategory(category string) bool {
	if category == "unknown" {
		return true
	}
	for _, spec := range providerErrorCategorySpecs {
		if spec.Key == category {
			return true
		}
	}
	return false
}

func applySuiteLabelRisk(rows []commerceSuiteCostLabelRow, overview commerceSuiteCostOverview) {
	for index := range rows {
		row := &rows[index]
		reasons := make([]string, 0)
		if row.CallCount > 0 && row.FailedCount > 0 {
			failRate := float64(row.FailedCount) / float64(row.CallCount)
			if failRate >= 0.2 {
				reasons = append(reasons, "失败率偏高")
			} else {
				reasons = append(reasons, "存在失败调用")
			}
		}
		avgCost := 0.0
		if row.CallCount > 0 {
			avgCost = row.ProviderCost / float64(row.CallCount)
		}
		if overview.AvgProviderCost > 0 && avgCost > overview.AvgProviderCost*1.5 {
			reasons = append(reasons, "单张成本高于均值")
		}
		if overview.AvgLatencyMS > 0 && row.AvgLatencyMS > overview.AvgLatencyMS*1.5 {
			reasons = append(reasons, "平均耗时偏高")
		}
		row.RiskReasons = strings.Join(reasons, "；")
		row.RiskLevel = suiteRiskLevel(reasons, row.FailedCount > 0)
	}
}

func applySuiteTaskRisk(rows []commerceSuiteCostTaskRow, overview commerceSuiteCostOverview) {
	for index := range rows {
		row := &rows[index]
		reasons := make([]string, 0)
		critical := false
		if row.Status == model.TaskStatusFailed || row.SuiteFailedCount > 0 {
			reasons = append(reasons, "存在失败单张")
			critical = true
		}
		if row.SuiteTotal > 0 && row.SuiteCallCount > row.SuiteTotal {
			reasons = append(reasons, "调用数超过目标张数")
		}
		if overview.AvgProviderCost > 0 && row.SuiteCallCount > 0 {
			expectedCost := overview.AvgProviderCost * float64(row.SuiteCallCount)
			if row.ProviderCost > expectedCost*1.5 {
				reasons = append(reasons, "任务成本高于均值")
			}
		}
		if overview.AvgLatencyMS > 0 && row.AvgLatencyMS > overview.AvgLatencyMS*1.5 {
			reasons = append(reasons, "平均耗时偏高")
		}
		row.RiskReasons = strings.Join(reasons, "；")
		row.RiskLevel = suiteRiskLevel(reasons, critical)
	}
}

func suiteRiskLevel(reasons []string, critical bool) string {
	if len(reasons) == 0 {
		return ""
	}
	if critical {
		return "high"
	}
	return "medium"
}

type adminAITaskDetail struct {
	Task          model.AITask             `json:"task"`
	Provider      *model.AIProvider        `json:"provider"`
	Events        []model.AITaskEvent      `json:"events"`
	CallLogs      []model.ProviderCallLog  `json:"callLogs"`
	PointsLedgers []model.UserPointsLedger `json:"pointsLedgers"`
	InputAssets   []model.UserAsset        `json:"inputAssets"`
	OutputAssets  []model.UserAsset        `json:"outputAssets"`
	GeneratedAt   time.Time                `json:"generatedAt"`
}

func (h *AdminAIHandler) buildTaskDetail(taskID uint) (adminAITaskDetail, error) {
	detail := adminAITaskDetail{
		Events:        make([]model.AITaskEvent, 0),
		CallLogs:      make([]model.ProviderCallLog, 0),
		PointsLedgers: make([]model.UserPointsLedger, 0),
		InputAssets:   make([]model.UserAsset, 0),
		OutputAssets:  make([]model.UserAsset, 0),
		GeneratedAt:   time.Now(),
	}

	if err := h.db.First(&detail.Task, taskID).Error; err != nil {
		return detail, err
	}
	if detail.Task.ProviderID > 0 {
		provider, err := h.loadTaskProvider(detail.Task.ProviderID)
		if err != nil {
			return detail, err
		}
		detail.Provider = provider
	}
	if err := h.db.Where("task_id = ?", detail.Task.ID).Order("id asc").Find(&detail.Events).Error; err != nil {
		return detail, err
	}
	if err := h.db.Where("task_id = ?", detail.Task.ID).Order("id desc").Find(&detail.CallLogs).Error; err != nil {
		return detail, err
	}
	if err := h.db.Where(
		"user_id = ? AND biz_type IN ? AND biz_id = ?",
		detail.Task.UserID,
		[]string{service.PointsBizAIConsume, service.PointsBizAIRefund},
		strconv.FormatUint(uint64(detail.Task.ID), 10),
	).Order("id desc").Find(&detail.PointsLedgers).Error; err != nil {
		return detail, err
	}

	inputAssets, err := h.loadTaskAssets(detail.Task, assetIDsFromJSON(detail.Task.InputAssets), false)
	if err != nil {
		return detail, err
	}
	detail.InputAssets = inputAssets
	outputAssets, err := h.loadTaskAssets(detail.Task, assetIDsFromJSON(detail.Task.OutputAssets), true)
	if err != nil {
		return detail, err
	}
	detail.OutputAssets = outputAssets

	return detail, nil
}

func (h *AdminAIHandler) loadTaskProvider(providerID uint) (*model.AIProvider, error) {
	var provider model.AIProvider
	err := h.db.Select(
		"id",
		"name",
		"capability",
		"channel_type",
		"base_url",
		"model_name",
		"timeout_ms",
		"rate_limit_qps",
		"config_json",
		"secret_ref",
		"cost_per_call",
		"priority",
		"enabled",
		"health_status",
		"recent_fail_rate",
		"last_test_at",
		"last_health_check",
		"created_at",
		"updated_at",
	).First(&provider, providerID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &provider, nil
}

func (h *AdminAIHandler) loadTaskAssets(task model.AITask, ids []uint, includeSource bool) ([]model.UserAsset, error) {
	assets := make([]model.UserAsset, 0)
	if len(ids) == 0 && !includeSource {
		return assets, nil
	}
	query := h.db.Model(&model.UserAsset{}).Where("user_id = ? AND deleted_at IS NULL", task.UserID)
	switch {
	case len(ids) > 0 && includeSource:
		query = query.Where(h.db.Where("id IN ?", ids).Or("source_type = ? AND source_id = ?", model.AssetSourceAITask, task.ID))
	case len(ids) > 0:
		query = query.Where("id IN ?", ids)
	default:
		query = query.Where(h.db.Where("source_type = ? AND source_id = ?", model.AssetSourceAITask, task.ID).
			Or("source_type = ? AND source_id > ? AND source_id < ?", model.AssetSourceAITaskSuite, task.ID*1000, (task.ID+1)*1000))
	}
	if err := query.Order("id desc").Find(&assets).Error; err != nil {
		return nil, err
	}
	return assets, nil
}

func assetIDsFromJSON(raw string) []uint {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var values []any
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return nil
	}
	ids := make([]uint, 0, len(values))
	seen := make(map[uint]struct{}, len(values))
	for _, value := range values {
		var id uint64
		switch v := value.(type) {
		case float64:
			if v <= 0 || float64(uint64(v)) != v {
				continue
			}
			id = uint64(v)
		case string:
			parsed, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
			if err != nil || parsed == 0 {
				continue
			}
			id = parsed
		default:
			continue
		}
		if _, ok := seen[uint(id)]; ok {
			continue
		}
		seen[uint(id)] = struct{}{}
		ids = append(ids, uint(id))
	}
	return ids
}

func providerInputFromRequest(req aiProviderRequest) service.AIProviderInput {
	return service.AIProviderInput{
		ID:             req.ID,
		Name:           req.Name,
		Capability:     req.Capability,
		ChannelType:    req.ChannelType,
		BaseURL:        req.BaseURL,
		APIKey:         req.APIKey,
		ModelName:      req.ModelName,
		TimeoutMS:      req.TimeoutMS,
		RateLimitQPS:   req.RateLimitQPS,
		ConfigJSON:     req.ConfigJSON,
		SecretRef:      req.SecretRef,
		CostPerCall:    req.CostPerCall,
		Priority:       req.Priority,
		Enabled:        req.Enabled,
		HealthStatus:   req.HealthStatus,
		RecentFailRate: req.RecentFailRate,
	}
}

func parseUintParam(c *gin.Context, name string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的ID"))
		return 0, false
	}
	return uint(id), true
}

func parseOptionalUintParam(c *gin.Context, name string) (uint, bool) {
	raw := c.Param(name)
	if raw == "" {
		return 0, false
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

func (h *AdminAIHandler) writeProviderError(c *gin.Context, err error, fallback string) {
	if errors.Is(err, service.ErrAIProviderNotFound) {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "AI渠道不存在"))
		return
	}
	c.JSON(http.StatusOK, model.Fail(model.CodeFail, fallback+": "+err.Error()))
}

func (h *AdminAIHandler) writeTaskError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrAITaskNotFound), errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "AI任务不存在"))
	case errors.Is(err, service.ErrAITaskNotRefundable):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "AI任务不可退款或已退款"))
	case errors.Is(err, service.ErrAITaskNotRetryable):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "AI任务当前状态不可重试"))
	case errors.Is(err, service.ErrInvalidSuiteRetry):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "套图单张重试参数无效"))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, fallback+": "+err.Error()))
	}
}
