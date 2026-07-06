package model

import "time"

// 任务类型
const (
	TaskTypeTextGen       = "text_gen"
	TaskTypeImageGen      = "image_gen"
	TaskTypeVideoGen      = "video_gen"
	TaskTypeTTS           = "tts"
	TaskTypeQualityRepair = "quality_repair"
)

// 任务状态
const (
	TaskStatusPending    = "pending"
	TaskStatusProcessing = "processing"
	TaskStatusSucceeded  = "succeeded"
	TaskStatusFailed     = "failed"
	TaskStatusCanceled   = "canceled"
)

const (
	TaskRefundNone     = "none"
	TaskRefundPending  = "pending"
	TaskRefundRefunded = "refunded"
)

// 渠道类型
const (
	ChannelMock     = "mock"     // 开发/演示 Mock 渠道
	ChannelOfficial = "official" // 官方直连
	ChannelDomestic = "domestic" // 国产大厂
	ChannelOverseas = "overseas" // 海外直连
	ChannelRelay    = "relay"    // 中转/聚合
)

// 渠道健康状态
const (
	HealthHealthy  = "healthy"
	HealthDegraded = "degraded"
	HealthDown     = "down"
)

const (
	ProviderCallTypeTask        = "task"
	ProviderCallTypeTaskSummary = "task_summary"
	ProviderCallTypeSuiteItem   = "suite_item"
	ProviderCallTypeProbe       = "probe"
)

// AITask AI 生成任务主表。屏蔽底层各服务商差异的统一任务模型。
type AITask struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	UserID         uint       `gorm:"index" json:"userId"`
	TaskType       string     `gorm:"size:32;index" json:"taskType"` // text_gen/image_gen/video_gen/tts
	ToolCode       string     `gorm:"size:64;index" json:"toolCode"`
	ProviderID     uint       `gorm:"index" json:"providerId"`        // 实际路由到的渠道，pending 时为 0
	ProviderTaskID string     `gorm:"size:128" json:"providerTaskId"` // 第三方返回的任务ID
	Status         string     `gorm:"size:16;index" json:"status"`
	InputParams    string     `gorm:"type:text" json:"inputParams"` // JSON，请求参数
	InputAssets    string     `gorm:"type:text" json:"inputAssets"`
	OutputAssets   string     `gorm:"type:text" json:"outputAssets"`
	ResultURL      string     `gorm:"type:text" json:"resultUrl"`
	CostPoints     int64      `gorm:"default:0" json:"costPoints"` // 本次扣减的算力
	Progress       int        `gorm:"default:0" json:"progress"`
	RefundStatus   string     `gorm:"size:16;default:none;index" json:"refundStatus"`
	ErrorMsg       string     `gorm:"size:512" json:"errorMsg"`
	StartedAt      *time.Time `json:"startedAt"`
	FinishedAt     *time.Time `json:"finishedAt"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

func (AITask) TableName() string {
	return "ai_tasks"
}

type AITaskEvent struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TaskID    uint      `gorm:"index;not null" json:"taskId"`
	EventType string    `gorm:"size:32;index;not null" json:"eventType"`
	Message   string    `gorm:"size:255" json:"message"`
	Payload   string    `gorm:"type:text" json:"payload"`
	CreatedAt time.Time `json:"createdAt"`
}

func (AITaskEvent) TableName() string {
	return "ai_task_event"
}

// AIProvider 渠道配置。同一 capability 下可挂多个渠道，由路由调度器按成本优先选择。
type AIProvider struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	Name            string     `gorm:"size:64" json:"name"`
	Capability      string     `gorm:"size:32;index" json:"capability"` // 对应 TaskType
	ChannelType     string     `gorm:"size:16" json:"channelType"`
	BaseURL         string     `gorm:"size:255" json:"baseURL"`
	APIKey          string     `gorm:"size:512" json:"-"`         // 不下发到前端
	APIKeyMasked    string     `gorm:"-" json:"apiKeyMasked"`     // 管理端只展示脱敏状态
	ModelName       string     `gorm:"size:128" json:"modelName"` // 服务商侧模型/部署名
	TimeoutMS       int        `gorm:"default:15000" json:"timeoutMs"`
	RateLimitQPS    float64    `gorm:"default:0" json:"rateLimitQps"`
	ConfigJSON      string     `gorm:"type:text" json:"configJson"`  // 服务商差异化配置
	SecretRef       string     `gorm:"size:128" json:"secretRef"`    // 外部密钥引用，优先级高于 api_key
	CostPerCall     float64    `gorm:"default:0" json:"costPerCall"` // 成本优先路由的主排序键
	Priority        int        `gorm:"default:0" json:"priority"`    // 同成本时的次要排序
	Enabled         bool       `gorm:"default:true" json:"enabled"`
	HealthStatus    string     `gorm:"size:16;default:healthy" json:"healthStatus"`
	RecentFailRate  float64    `gorm:"default:0" json:"recentFailRate"` // 滚动窗口失败率，作为成本排序的惩罚因子
	LastTestAt      *time.Time `json:"lastTestAt"`                      // 未测试调用时为 NULL
	LastHealthCheck *time.Time `json:"lastHealthCheck"`                 // 未探活时为 NULL
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

func (AIProvider) TableName() string {
	return "ai_providers"
}

// ProviderCallLog 调用记录。记录真实成本用于运营核算，与用户端积分消耗解耦。
type ProviderCallLog struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	TaskID         uint      `gorm:"index" json:"taskId"`
	ProviderID     uint      `gorm:"index" json:"providerId"`
	RequestID      string    `gorm:"size:64;index" json:"requestId"`
	ProviderTaskID string    `gorm:"size:128" json:"providerTaskId"`
	CallType       string    `gorm:"size:32;index" json:"callType"`
	ResultURL      string    `gorm:"type:text" json:"resultUrl"`
	SuiteIndex     int       `gorm:"default:0;index" json:"suiteIndex"`
	SuiteTotal     int       `gorm:"default:0" json:"suiteTotal"`
	SuiteKey       string    `gorm:"size:64" json:"suiteKey"`
	SuiteLabel     string    `gorm:"size:64" json:"suiteLabel"`
	ChannelType    string    `gorm:"size:16" json:"channelType"`
	ActualCost     float64   `json:"actualCost"`    // 真实成本
	PointsCharged  int64     `json:"pointsCharged"` // 扣用户的积分
	LatencyMS      int64     `json:"latencyMs"`
	Success        bool      `json:"success"`
	ErrorCode      string    `gorm:"size:64" json:"errorCode"`
	ErrorMessage   string    `gorm:"size:512" json:"errorMessage"`
	InputTokens    int       `gorm:"default:0" json:"inputTokens"`
	OutputTokens   int       `gorm:"default:0" json:"outputTokens"`
	CreatedAt      time.Time `json:"createdAt"`
}

func (ProviderCallLog) TableName() string {
	return "provider_call_logs"
}
