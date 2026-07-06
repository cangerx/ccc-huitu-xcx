package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/provider"
)

const encryptedAPIKeyPrefix = "enc:v1:"

var ErrAIProviderNotFound = errors.New("AI渠道不存在")
var ErrAIProviderConfigSensitive = errors.New("AI渠道扩展配置不能包含密钥、token或凭证字段")

var (
	bearerTokenPattern = regexp.MustCompile(`(?i)\b(bearer\s+)[A-Za-z0-9._~+/=-]{8,}`)
	apiKeyLikePattern  = regexp.MustCompile(`\b(sk-[A-Za-z0-9._-]{6,}|AKIA[0-9A-Z]{12,}|[A-Za-z0-9_-]{24,})\b`)
	envRefNamePattern  = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
)

type AIProviderFactory func(cfg model.AIProvider) provider.AIProvider

type AIProviderService struct {
	db      *gorm.DB
	factory AIProviderFactory
	now     func() time.Time
}

const (
	AIProviderFailRateWindow = 24 * time.Hour
	AIProviderFailRateLimit  = 50
)

const (
	ProviderProbeModeAuto           = "auto"
	ProviderProbeModeText           = "text"
	ProviderProbeModeImageSingle    = "image_single"
	ProviderProbeModeImageReference = "image_reference"
)

type AIProviderInput struct {
	ID             uint
	Name           string
	Capability     string
	ChannelType    string
	BaseURL        string
	APIKey         string
	ModelName      string
	TimeoutMS      int
	RateLimitQPS   float64
	ConfigJSON     string
	SecretRef      string
	CostPerCall    float64
	Priority       int
	Enabled        bool
	HealthStatus   string
	RecentFailRate float64
}

type AIProviderListFilter struct {
	Name         string
	Capability   string
	ChannelType  string
	HealthStatus string
	Enabled      *bool
}

type ProviderProbeResult struct {
	ProviderID     uint    `json:"providerId"`
	ProviderName   string  `json:"providerName"`
	Capability     string  `json:"capability"`
	ProbeMode      string  `json:"probeMode"`
	HealthStatus   string  `json:"healthStatus"`
	Success        bool    `json:"success"`
	LatencyMS      int64   `json:"latencyMs"`
	ActualCost     float64 `json:"actualCost"`
	ResultURL      string  `json:"resultUrl,omitempty"`
	OutputPreview  string  `json:"outputPreview,omitempty"`
	ErrorCode      string  `json:"errorCode,omitempty"`
	ErrorMessage   string  `json:"errorMessage,omitempty"`
	ProviderTaskID string  `json:"providerTaskId,omitempty"`
}

type ProviderCallLogInput struct {
	TaskID         uint
	ProviderID     uint
	ProviderTaskID string
	CallType       string
	ResultURL      string
	SuiteIndex     int
	SuiteTotal     int
	SuiteKey       string
	SuiteLabel     string
	ChannelType    string
	ActualCost     float64
	PointsCharged  int64
	LatencyMS      int64
	Success        bool
	ErrorCode      string
	ErrorMessage   string
	InputTokens    int
	OutputTokens   int
}

type AIProviderHealthCheckSweepResult struct {
	Checked         int      `json:"checked"`
	Succeeded       int      `json:"succeeded"`
	Failed          int      `json:"failed"`
	FailedProviders []string `json:"failedProviders"`
}

type CommerceSuiteReadinessItem struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Action  string `json:"action,omitempty"`
}

type CommerceSuiteReadinessReport struct {
	Status             string                       `json:"status"`
	Ready              bool                         `json:"ready"`
	EnabledTextCount   int64                        `json:"enabledTextCount"`
	EnabledImageCount  int64                        `json:"enabledImageCount"`
	EnabledMockCount   int64                        `json:"enabledMockCount"`
	EnabledImageModels []string                     `json:"enabledImageModels"`
	Items              []CommerceSuiteReadinessItem `json:"items"`
}

func NewAIProviderService(db *gorm.DB, factory AIProviderFactory) *AIProviderService {
	if factory == nil {
		factory = provider.NewFromConfig
	}
	return &AIProviderService{db: db, factory: factory, now: time.Now}
}

func (s *AIProviderService) List(filter AIProviderListFilter, current, size int) ([]model.AIProvider, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}
	query := s.db.Model(&model.AIProvider{})
	if strings.TrimSpace(filter.Name) != "" {
		query = query.Where("name LIKE ?", "%"+strings.TrimSpace(filter.Name)+"%")
	}
	if strings.TrimSpace(filter.Capability) != "" {
		query = query.Where("capability = ?", strings.TrimSpace(filter.Capability))
	}
	if strings.TrimSpace(filter.ChannelType) != "" {
		query = query.Where("channel_type = ?", strings.TrimSpace(filter.ChannelType))
	}
	if strings.TrimSpace(filter.HealthStatus) != "" {
		query = query.Where("health_status = ?", strings.TrimSpace(filter.HealthStatus))
	}
	if filter.Enabled != nil {
		query = query.Where("enabled = ?", *filter.Enabled)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var records []model.AIProvider
	if err := query.Order("enabled desc, cost_per_call asc, priority asc, id desc").
		Offset((current - 1) * size).Limit(size).Find(&records).Error; err != nil {
		return nil, 0, err
	}
	s.maskAPIKeys(records)
	return records, total, nil
}

func (s *AIProviderService) CommerceSuiteReadiness(storage config.StorageConfig) (*CommerceSuiteReadinessReport, error) {
	return s.CommerceSuiteReadinessWithSettings(storage, nil)
}

func (s *AIProviderService) CommerceSuiteReadinessWithSettings(storage config.StorageConfig, settingSvc *SettingService) (*CommerceSuiteReadinessReport, error) {
	storage = effectiveCommerceReadinessStorage(storage, settingSvc)
	var providers []model.AIProvider
	if err := s.db.Select("id,name,capability,channel_type,base_url,model_name,config_json,enabled,health_status,last_test_at,last_health_check").
		Where("enabled = ?", true).
		Find(&providers).Error; err != nil {
		return nil, err
	}
	report := &CommerceSuiteReadinessReport{Status: "ok", Ready: true}
	var textReal, imageReal, mockEnabled []model.AIProvider
	for _, item := range providers {
		if item.ChannelType == model.ChannelMock {
			mockEnabled = append(mockEnabled, item)
			continue
		}
		switch item.Capability {
		case model.TaskTypeTextGen:
			textReal = append(textReal, item)
		case model.TaskTypeImageGen:
			imageReal = append(imageReal, item)
			report.EnabledImageModels = append(report.EnabledImageModels, aiProviderModelLabel(item))
		}
	}
	report.EnabledTextCount = int64(len(textReal))
	report.EnabledImageCount = int64(len(imageReal))
	report.EnabledMockCount = int64(len(mockEnabled))
	report.Items = append(report.Items,
		commerceReadinessProviderItem("text_provider", "视觉帮写渠道", textReal, "至少启用一个非 mock text_gen 渠道，并执行普通测试和探活"),
		commerceReadinessProviderItem("image_provider", "图片生成渠道", imageReal, "至少启用一个非 mock image_gen 渠道，并执行单图、参考图和探活"),
		commerceReadinessMockItem(mockEnabled),
		commerceReadinessTestItem("text_test", "帮写测试", textReal, "在 AI渠道 页对 text_gen 渠道执行“测试”和“探活”"),
		commerceReadinessTestItem("image_test", "图片测试", imageReal, "在 AI渠道 页对 image_gen 渠道依次执行“单图”“参考图”“探活”"),
		commerceReadinessStorageItem(storage, imageReal),
	)
	for _, item := range report.Items {
		if item.Status == "fail" {
			report.Status = "fail"
			report.Ready = false
			return report, nil
		}
		if item.Status == "warn" && report.Status == "ok" {
			report.Status = "warn"
			report.Ready = false
		}
	}
	report.Ready = report.Status == "ok"
	return report, nil
}

func effectiveCommerceReadinessStorage(storage config.StorageConfig, settingSvc *SettingService) config.StorageConfig {
	if settingSvc == nil {
		return storage
	}
	var payload commerceReadinessStorageSetting
	found, err := settingSvc.Get(SettingGroupSystem, &payload)
	if err != nil || !found {
		return storage
	}
	if payload.StorageDriver != nil {
		storage.Driver = strings.TrimSpace(*payload.StorageDriver)
	}
	if payload.StoragePublicURL != nil {
		storage.PublicURL = strings.TrimSpace(*payload.StoragePublicURL)
	}
	return storage
}

type commerceReadinessStorageSetting struct {
	StorageDriver    *string `json:"storageDriver"`
	StoragePublicURL *string `json:"storagePublicUrl"`
}

func (s *AIProviderService) Create(in AIProviderInput) error {
	if err := validateAIProviderInput(in); err != nil {
		return err
	}
	apiKey, err := encryptAPIKey(in.APIKey)
	if err != nil {
		return err
	}
	provider := model.AIProvider{
		Name:           strings.TrimSpace(in.Name),
		Capability:     strings.TrimSpace(in.Capability),
		ChannelType:    defaultChannelType(in.ChannelType),
		BaseURL:        strings.TrimSpace(in.BaseURL),
		APIKey:         apiKey,
		ModelName:      strings.TrimSpace(in.ModelName),
		TimeoutMS:      defaultTimeoutMS(in.TimeoutMS),
		RateLimitQPS:   in.RateLimitQPS,
		ConfigJSON:     strings.TrimSpace(in.ConfigJSON),
		SecretRef:      strings.TrimSpace(in.SecretRef),
		CostPerCall:    in.CostPerCall,
		Priority:       in.Priority,
		Enabled:        in.Enabled,
		HealthStatus:   defaultHealthStatus(in.HealthStatus),
		RecentFailRate: 0,
	}
	return s.db.Create(&provider).Error
}

func (s *AIProviderService) Update(in AIProviderInput) error {
	if in.ID == 0 {
		return ErrAIProviderNotFound
	}
	if err := validateAIProviderInput(in); err != nil {
		return err
	}
	updates := map[string]any{
		"name":           strings.TrimSpace(in.Name),
		"capability":     strings.TrimSpace(in.Capability),
		"channel_type":   defaultChannelType(in.ChannelType),
		"base_url":       strings.TrimSpace(in.BaseURL),
		"model_name":     strings.TrimSpace(in.ModelName),
		"timeout_ms":     defaultTimeoutMS(in.TimeoutMS),
		"rate_limit_qps": in.RateLimitQPS,
		"config_json":    strings.TrimSpace(in.ConfigJSON),
		"secret_ref":     strings.TrimSpace(in.SecretRef),
		"cost_per_call":  in.CostPerCall,
		"priority":       in.Priority,
		"enabled":        in.Enabled,
		"health_status":  defaultHealthStatus(in.HealthStatus),
	}
	if strings.TrimSpace(in.APIKey) != "" {
		encrypted, err := encryptAPIKey(in.APIKey)
		if err != nil {
			return err
		}
		updates["api_key"] = encrypted
	}
	res := s.db.Model(&model.AIProvider{}).Where("id = ?", in.ID).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrAIProviderNotFound
	}
	return nil
}

func (s *AIProviderService) Delete(ids []uint) error {
	if len(ids) == 0 {
		return ErrAIProviderNotFound
	}
	res := s.db.Delete(&model.AIProvider{}, ids)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrAIProviderNotFound
	}
	return nil
}

func commerceReadinessProviderItem(key, label string, providers []model.AIProvider, action string) CommerceSuiteReadinessItem {
	if len(providers) == 0 {
		return CommerceSuiteReadinessItem{Key: key, Label: label, Status: "fail", Message: "未启用真实渠道", Action: action}
	}
	return CommerceSuiteReadinessItem{
		Key:     key,
		Label:   label,
		Status:  "ok",
		Message: strings.Join(limitAIProviderNames(providers, 3), "、"),
	}
}

func commerceReadinessMockItem(providers []model.AIProvider) CommerceSuiteReadinessItem {
	if len(providers) == 0 {
		return CommerceSuiteReadinessItem{Key: "mock_disabled", Label: "Mock 渠道", Status: "ok", Message: "未启用 mock 渠道"}
	}
	return CommerceSuiteReadinessItem{
		Key:     "mock_disabled",
		Label:   "Mock 渠道",
		Status:  "warn",
		Message: "仍启用 " + strings.Join(limitAIProviderNames(providers, 3), "、"),
		Action:  "真实联调前停用 mock 渠道，避免路由选到模拟结果",
	}
}

func commerceReadinessTestItem(key, label string, providers []model.AIProvider, action string) CommerceSuiteReadinessItem {
	if len(providers) == 0 {
		return CommerceSuiteReadinessItem{Key: key, Label: label, Status: "fail", Message: "缺少可测试的真实渠道", Action: action}
	}
	var untested, unchecked, down []string
	for _, item := range providers {
		name := aiProviderDisplayName(item)
		if item.LastTestAt == nil {
			untested = append(untested, name)
		}
		if item.LastHealthCheck == nil {
			unchecked = append(unchecked, name)
		}
		if item.HealthStatus == model.HealthDown {
			down = append(down, name)
		}
	}
	var issues []string
	if len(untested) > 0 {
		issues = append(issues, "未测试: "+strings.Join(limitStrings(untested, 3), "、"))
	}
	if len(unchecked) > 0 {
		issues = append(issues, "未探活: "+strings.Join(limitStrings(unchecked, 3), "、"))
	}
	if len(down) > 0 {
		issues = append(issues, "down: "+strings.Join(limitStrings(down, 3), "、"))
	}
	if len(issues) > 0 {
		return CommerceSuiteReadinessItem{Key: key, Label: label, Status: "warn", Message: strings.Join(issues, "；"), Action: action}
	}
	return CommerceSuiteReadinessItem{Key: key, Label: label, Status: "ok", Message: "最近测试和探活已具备"}
}

func commerceReadinessStorageItem(storage config.StorageConfig, imageProviders []model.AIProvider) CommerceSuiteReadinessItem {
	if len(imageProviders) == 0 {
		return CommerceSuiteReadinessItem{Key: "image_storage", Label: "图片素材访问", Status: "fail", Message: "缺少真实图片渠道", Action: "先配置 image_gen 渠道"}
	}
	driver := config.NormalizeStorageDriver(storage.Driver)
	publicURL := strings.TrimSpace(storage.PublicURL)
	xai := hasAIProviderProfile(imageProviders, "xai_grok_imagine_image_quality")
	if publicURL == "" {
		return CommerceSuiteReadinessItem{
			Key:     "image_storage",
			Label:   "图片素材访问",
			Status:  "warn",
			Message: "未配置 storage.public_url，本地 mock/base64 可用，真实参考图联调不完整",
			Action:  "填写公网 HTTPS Public URL 或切换对象存储/CDN",
		}
	}
	if issue := config.ProductionPublicHTTPSURLIssue(publicURL); issue != "" {
		return CommerceSuiteReadinessItem{
			Key:     "image_storage",
			Label:   "图片素材访问",
			Status:  "warn",
			Message: "storage.public_url" + issue,
			Action:  "真实图片参考图建议使用公网 HTTPS；xAI URL 参考图必须公网 HTTPS",
		}
	}
	if !config.IsObjectStorageDriver(driver) {
		status := "warn"
		message := "本地存储已配置公网 Public URL，可短期联调；生产仍建议对象存储"
		if xai {
			message = "xAI 参考图 URL 已具备公网 HTTPS，但生产仍建议对象存储/CDN"
		}
		return CommerceSuiteReadinessItem{Key: "image_storage", Label: "图片素材访问", Status: status, Message: message, Action: "上线前切换 OSS/COS/S3/R2/CDN"}
	}
	return CommerceSuiteReadinessItem{Key: "image_storage", Label: "图片素材访问", Status: "ok", Message: "对象存储 Public URL 已具备公网 HTTPS"}
}

func limitAIProviderNames(providers []model.AIProvider, limit int) []string {
	values := make([]string, 0, len(providers))
	for _, item := range providers {
		values = append(values, aiProviderDisplayName(item))
	}
	return limitStrings(values, limit)
}

func aiProviderModelLabel(provider model.AIProvider) string {
	modelName := strings.TrimSpace(provider.ModelName)
	if modelName == "" {
		modelName = strings.TrimSpace(readAIProviderConfigString(provider.ConfigJSON, "modelProfile"))
	}
	if modelName == "" {
		return aiProviderDisplayName(provider)
	}
	return aiProviderDisplayName(provider) + " / " + modelName
}

func hasAIProviderProfile(providers []model.AIProvider, profile string) bool {
	for _, item := range providers {
		if strings.EqualFold(readAIProviderConfigString(item.ConfigJSON, "modelProfile"), profile) {
			return true
		}
	}
	return false
}

func readAIProviderConfigString(raw string, key string) string {
	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return ""
	}
	value, _ := payload[key].(string)
	return strings.TrimSpace(value)
}

func (s *AIProviderService) TestProvider(providerID uint) (*ProviderProbeResult, error) {
	return s.TestProviderWithMode(providerID, ProviderProbeModeAuto)
}

func (s *AIProviderService) TestProviderWithMode(providerID uint, probeMode string) (*ProviderProbeResult, error) {
	cfg, err := s.loadForRuntime(providerID)
	if err != nil {
		return nil, err
	}
	result, err := s.probe(cfg, false, probeMode)
	now := time.Now()
	if updateErr := s.db.Model(&model.AIProvider{}).Where("id = ?", providerID).Update("last_test_at", &now).Error; updateErr != nil && err == nil {
		err = updateErr
	}
	return result, err
}

func (s *AIProviderService) HealthCheck(providerID uint) (*ProviderProbeResult, error) {
	cfg, err := s.loadForRuntime(providerID)
	if err != nil {
		return nil, err
	}
	result, err := s.probe(cfg, true, ProviderProbeModeAuto)
	now := time.Now()
	health := model.HealthDown
	if err == nil && result.Success {
		health = model.HealthHealthy
	} else if err == nil {
		health = model.HealthDegraded
	}
	if updateErr := s.db.Model(&model.AIProvider{}).Where("id = ?", providerID).Updates(map[string]any{
		"health_status":     health,
		"last_health_check": &now,
	}).Error; updateErr != nil && err == nil {
		err = updateErr
	}
	if result != nil {
		result.HealthStatus = health
	}
	return result, err
}

func (s *AIProviderService) HealthCheckEnabledProviders() (*AIProviderHealthCheckSweepResult, error) {
	var records []model.AIProvider
	if err := s.db.Select("id", "name").Where("enabled = ?", true).Order("id asc").Find(&records).Error; err != nil {
		return nil, err
	}
	result := &AIProviderHealthCheckSweepResult{}
	for _, record := range records {
		result.Checked++
		probe, err := s.HealthCheck(record.ID)
		if err != nil || probe == nil || !probe.Success {
			result.Failed++
			name := strings.TrimSpace(record.Name)
			if probe != nil && strings.TrimSpace(probe.ProviderName) != "" {
				name = strings.TrimSpace(probe.ProviderName)
			}
			if name == "" {
				name = fmt.Sprintf("provider#%d", record.ID)
			}
			result.FailedProviders = append(result.FailedProviders, name)
			continue
		}
		result.Succeeded++
	}
	return result, nil
}

func (s *AIProviderService) ListModels(in AIProviderInput) ([]provider.ModelInfo, error) {
	cfg, err := s.runtimeConfigFromInput(in)
	if err != nil {
		return nil, err
	}
	if err := validateAIProviderInput(AIProviderInput{
		ID:           cfg.ID,
		Name:         cfg.Name,
		Capability:   cfg.Capability,
		ChannelType:  cfg.ChannelType,
		BaseURL:      cfg.BaseURL,
		APIKey:       cfg.APIKey,
		ModelName:    cfg.ModelName,
		TimeoutMS:    cfg.TimeoutMS,
		ConfigJSON:   cfg.ConfigJSON,
		SecretRef:    cfg.SecretRef,
		CostPerCall:  cfg.CostPerCall,
		Priority:     cfg.Priority,
		Enabled:      cfg.Enabled,
		HealthStatus: cfg.HealthStatus,
	}); err != nil {
		return nil, err
	}

	adapter := s.factory(cfg)
	lister, ok := adapter.(provider.ModelLister)
	if !ok {
		return nil, errors.New("AI渠道不支持一键获取模型")
	}
	timeout := time.Duration(defaultTimeoutMS(cfg.TimeoutMS)) * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	models, err := lister.ListModels(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]provider.ModelInfo, 0, len(models))
	seen := make(map[string]struct{}, len(models))
	for _, item := range models {
		item.ID = strings.TrimSpace(item.ID)
		item.Name = strings.TrimSpace(item.Name)
		item.Capability = strings.TrimSpace(item.Capability)
		if item.ID == "" {
			continue
		}
		if item.Name == "" {
			item.Name = item.ID
		}
		if _, ok := seen[item.ID]; ok {
			continue
		}
		seen[item.ID] = struct{}{}
		result = append(result, item)
	}
	if len(result) == 0 {
		return nil, errors.New("AI渠道未返回可用模型")
	}
	return result, nil
}

func (s *AIProviderService) RecordCall(in ProviderCallLogInput) error {
	now := s.now()
	requestID := fmt.Sprintf("ai-%d-%d", in.ProviderID, now.UnixNano())
	if err := s.db.Create(&model.ProviderCallLog{
		TaskID:         in.TaskID,
		ProviderID:     in.ProviderID,
		RequestID:      requestID,
		ProviderTaskID: strings.TrimSpace(in.ProviderTaskID),
		CallType:       defaultProviderCallType(in.CallType),
		ResultURL:      strings.TrimSpace(in.ResultURL),
		SuiteIndex:     in.SuiteIndex,
		SuiteTotal:     in.SuiteTotal,
		SuiteKey:       strings.TrimSpace(in.SuiteKey),
		SuiteLabel:     truncateString(strings.TrimSpace(in.SuiteLabel), 64),
		ChannelType:    in.ChannelType,
		ActualCost:     in.ActualCost,
		PointsCharged:  in.PointsCharged,
		LatencyMS:      in.LatencyMS,
		Success:        in.Success,
		ErrorCode:      strings.TrimSpace(in.ErrorCode),
		ErrorMessage:   truncateString(sanitizeProviderError(in.ErrorMessage), 512),
		InputTokens:    in.InputTokens,
		OutputTokens:   in.OutputTokens,
		CreatedAt:      now,
	}).Error; err != nil {
		return err
	}
	if defaultProviderCallType(in.CallType) == model.ProviderCallTypeTaskSummary {
		return nil
	}
	return s.refreshFailRate(in.ProviderID)
}

func defaultProviderCallType(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return model.ProviderCallTypeTask
	}
	return value
}

func (s *AIProviderService) runtimeConfigFromInput(in AIProviderInput) (model.AIProvider, error) {
	var existing model.AIProvider
	if in.ID != 0 {
		if err := s.db.First(&existing, in.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.AIProvider{}, ErrAIProviderNotFound
			}
			return model.AIProvider{}, err
		}
		apiKey, err := decryptAPIKey(existing.APIKey)
		if err != nil {
			return model.AIProvider{}, err
		}
		existing.APIKey = apiKey
	}

	if in.ID != 0 && emptyAIProviderInput(in) {
		return existing, nil
	}

	apiKey := strings.TrimSpace(in.APIKey)
	if apiKey == "" {
		apiKey = existing.APIKey
	}
	timeoutMS := in.TimeoutMS
	if timeoutMS == 0 {
		timeoutMS = existing.TimeoutMS
	}

	return model.AIProvider{
		ID:           in.ID,
		Name:         strings.TrimSpace(in.Name),
		Capability:   strings.TrimSpace(in.Capability),
		ChannelType:  strings.TrimSpace(in.ChannelType),
		BaseURL:      strings.TrimSpace(in.BaseURL),
		APIKey:       apiKey,
		ModelName:    strings.TrimSpace(in.ModelName),
		TimeoutMS:    timeoutMS,
		ConfigJSON:   strings.TrimSpace(in.ConfigJSON),
		SecretRef:    strings.TrimSpace(in.SecretRef),
		CostPerCall:  in.CostPerCall,
		Priority:     in.Priority,
		Enabled:      in.Enabled,
		HealthStatus: defaultHealthStatus(in.HealthStatus),
	}, nil
}

func emptyAIProviderInput(in AIProviderInput) bool {
	return strings.TrimSpace(in.Name) == "" &&
		strings.TrimSpace(in.Capability) == "" &&
		strings.TrimSpace(in.ChannelType) == "" &&
		strings.TrimSpace(in.BaseURL) == "" &&
		strings.TrimSpace(in.APIKey) == "" &&
		strings.TrimSpace(in.ModelName) == "" &&
		in.TimeoutMS == 0 &&
		in.RateLimitQPS == 0 &&
		strings.TrimSpace(in.ConfigJSON) == "" &&
		strings.TrimSpace(in.SecretRef) == "" &&
		in.CostPerCall == 0 &&
		in.Priority == 0 &&
		!in.Enabled &&
		strings.TrimSpace(in.HealthStatus) == "" &&
		in.RecentFailRate == 0
}

func (s *AIProviderService) loadForRuntime(providerID uint) (model.AIProvider, error) {
	var cfg model.AIProvider
	if err := s.db.First(&cfg, providerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return cfg, ErrAIProviderNotFound
		}
		return cfg, err
	}
	apiKey, err := decryptAPIKey(cfg.APIKey)
	if err != nil {
		return cfg, err
	}
	cfg.APIKey = apiKey
	return cfg, nil
}

func (s *AIProviderService) probe(cfg model.AIProvider, healthCheck bool, probeMode string) (*ProviderProbeResult, error) {
	timeout := time.Duration(defaultTimeoutMS(cfg.TimeoutMS)) * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	start := time.Now()
	adapter := s.factory(cfg)
	params, normalizedMode := buildProviderProbeParams(cfg, healthCheck, probeMode)
	providerTaskID, err := adapter.Submit(ctx, params)
	if err != nil {
		message := sanitizeProviderError(err.Error())
		result := probeResult(cfg, normalizedMode, false, time.Since(start), "", message)
		result.ErrorCode = "submit_error"
		_ = s.RecordCall(probeLogInput(cfg, result, "submit_error", message))
		return result, err
	}
	result := probeResult(cfg, normalizedMode, false, time.Since(start), providerTaskID, "")
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			err = ctx.Err()
			result.ErrorCode = "timeout"
			result.ErrorMessage = err.Error()
			_ = s.RecordCall(probeLogInput(cfg, result, "timeout", err.Error()))
			return result, err
		case <-time.After(300 * time.Millisecond):
		}
		res, queryErr := adapter.QueryResult(ctx, providerTaskID)
		result.LatencyMS = time.Since(start).Milliseconds()
		if queryErr != nil {
			message := sanitizeProviderError(queryErr.Error())
			result.ErrorCode = "query_error"
			result.ErrorMessage = message
			_ = s.RecordCall(probeLogInput(cfg, result, "query_error", message))
			return result, queryErr
		}
		switch res.Status {
		case "processing":
			continue
		case "succeeded":
			result.Success = true
			result.ErrorMessage = ""
			result.ResultURL = firstNonEmptyAIProvider(res.ResultURL, firstStringAIProvider(res.ResultURLs), res.Text)
			result.OutputPreview = truncateString(firstNonEmptyAIProvider(res.Text, firstNonEmptyAIProvider(res.ResultURL, firstStringAIProvider(res.ResultURLs))), 160)
			_ = s.RecordCall(probeLogInput(cfg, result, "", ""))
			return result, nil
		case "failed":
			msg := res.ErrorMsg
			if msg == "" {
				msg = "provider returned failed"
			}
			msg = sanitizeProviderError(msg)
			result.ErrorCode = firstNonEmptyAIProvider(res.ErrorCode, "provider_failed")
			result.ErrorMessage = msg
			_ = s.RecordCall(probeLogInput(cfg, result, result.ErrorCode, msg))
			return result, errors.New(msg)
		default:
			msg := "unknown provider status: " + res.Status
			result.ErrorCode = "unknown_status"
			result.ErrorMessage = msg
			_ = s.RecordCall(probeLogInput(cfg, result, "unknown_status", msg))
			return result, errors.New(msg)
		}
	}
	err = context.DeadlineExceeded
	result.LatencyMS = time.Since(start).Milliseconds()
	result.ErrorCode = "timeout"
	result.ErrorMessage = err.Error()
	_ = s.RecordCall(probeLogInput(cfg, result, "timeout", err.Error()))
	return result, err
}

func buildProviderProbeParams(cfg model.AIProvider, healthCheck bool, probeMode string) (provider.TaskParams, string) {
	mode := normalizeProviderProbeMode(probeMode, cfg.Capability)
	taskType := cfg.Capability
	if mode == ProviderProbeModeText {
		taskType = model.TaskTypeTextGen
	}
	prompt := "provider route test"
	if healthCheck {
		prompt = "provider health check"
	}
	params := provider.TaskParams{
		TaskType: taskType,
		Prompt:   prompt,
		Extra: map[string]any{
			"healthCheck": healthCheck,
			"providerId":  cfg.ID,
			"modelName":   cfg.ModelName,
			"probeMode":   mode,
		},
	}
	if mode == ProviderProbeModeImageSingle || mode == ProviderProbeModeImageReference {
		params.TaskType = model.TaskTypeImageGen
		params.Extra["ratio"] = "1:1"
		params.Extra["quality"] = "standard"
		params.Extra["imageCount"] = 1
		params.Extra["n"] = 1
		params.Prompt = firstNonEmptyAIProvider(prompt, "provider route test") + "\n生成一张用于渠道连通性测试的简单商品图。"
	}
	if mode == ProviderProbeModeImageReference {
		params.Assets = []provider.TaskAsset{{
			ID:        0,
			AssetType: model.AssetTypeImage,
			URL:       probeImageDataURL,
			Title:     "probe-reference.png",
		}}
	}
	return params, mode
}

func normalizeProviderProbeMode(mode string, capability string) string {
	switch strings.TrimSpace(mode) {
	case ProviderProbeModeText:
		return ProviderProbeModeText
	case ProviderProbeModeImageSingle:
		return ProviderProbeModeImageSingle
	case ProviderProbeModeImageReference:
		return ProviderProbeModeImageReference
	default:
		if capability == model.TaskTypeImageGen {
			return ProviderProbeModeImageReference
		}
		return ProviderProbeModeAuto
	}
}

const probeImageDataURL = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAACklEQVR4nGMAAQAABQABDQottAAAAABJRU5ErkJggg=="

func (s *AIProviderService) refreshFailRate(providerID uint) error {
	if providerID == 0 {
		return nil
	}
	var logs []model.ProviderCallLog
	cutoff := s.now().Add(-AIProviderFailRateWindow)
	if err := s.db.
		Where("provider_id = ? AND created_at >= ?", providerID, cutoff).
		Where("call_type = '' OR call_type IS NULL OR call_type != ?", model.ProviderCallTypeTaskSummary).
		Order("created_at desc, id desc").
		Limit(AIProviderFailRateLimit).
		Find(&logs).Error; err != nil {
		return err
	}
	if len(logs) == 0 {
		return s.db.Model(&model.AIProvider{}).Where("id = ?", providerID).Updates(map[string]any{
			"recent_fail_rate": 0,
			"health_status":    model.HealthHealthy,
		}).Error
	}
	failures := 0
	for _, log := range logs {
		if !log.Success {
			failures++
		}
	}
	rate := float64(failures) / float64(len(logs))
	health := model.HealthHealthy
	if len(logs) >= 5 && rate >= 0.8 {
		health = model.HealthDown
	} else if rate >= 0.2 {
		health = model.HealthDegraded
	}
	return s.db.Model(&model.AIProvider{}).Where("id = ?", providerID).Updates(map[string]any{
		"recent_fail_rate": rate,
		"health_status":    health,
	}).Error
}

func (s *AIProviderService) maskAPIKeys(records []model.AIProvider) {
	for i := range records {
		records[i].APIKeyMasked = maskAPIKey(records[i].APIKey, records[i].SecretRef)
		records[i].APIKey = ""
	}
}

func probeResult(cfg model.AIProvider, probeMode string, success bool, latency time.Duration, providerTaskID, errMsg string) *ProviderProbeResult {
	return &ProviderProbeResult{
		ProviderID:     cfg.ID,
		ProviderName:   cfg.Name,
		Capability:     cfg.Capability,
		ProbeMode:      probeMode,
		HealthStatus:   cfg.HealthStatus,
		Success:        success,
		LatencyMS:      latency.Milliseconds(),
		ActualCost:     cfg.CostPerCall,
		ErrorMessage:   errMsg,
		ProviderTaskID: providerTaskID,
	}
}

func firstStringAIProvider(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func probeLogInput(cfg model.AIProvider, result *ProviderProbeResult, code, message string) ProviderCallLogInput {
	return ProviderCallLogInput{
		ProviderID:     cfg.ID,
		ProviderTaskID: result.ProviderTaskID,
		CallType:       model.ProviderCallTypeProbe,
		ChannelType:    cfg.ChannelType,
		ActualCost:     cfg.CostPerCall,
		LatencyMS:      result.LatencyMS,
		Success:        result.Success,
		ErrorCode:      code,
		ErrorMessage:   message,
	}
}

func firstNonEmptyAIProvider(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func defaultChannelType(v string) string {
	v = strings.TrimSpace(v)
	switch v {
	case "":
		return model.ChannelRelay
	case model.ChannelMock, model.ChannelOfficial, model.ChannelDomestic, model.ChannelOverseas, model.ChannelRelay:
		return v
	default:
		return model.ChannelRelay
	}
}

func defaultHealthStatus(v string) string {
	switch strings.TrimSpace(v) {
	case model.HealthHealthy, model.HealthDegraded, model.HealthDown:
		return strings.TrimSpace(v)
	default:
		return model.HealthHealthy
	}
}

func defaultTimeoutMS(v int) int {
	if v <= 0 {
		return 15000
	}
	return v
}

func validateAIProviderInput(in AIProviderInput) error {
	var issues []error
	if strings.TrimSpace(in.Name) == "" {
		issues = append(issues, errors.New("name不能为空"))
	}
	if !validAIProviderCapability(in.Capability) {
		issues = append(issues, errors.New("capability无效"))
	}
	channelType := defaultChannelType(in.ChannelType)
	if strings.TrimSpace(in.ChannelType) != "" && strings.TrimSpace(in.ChannelType) != channelType {
		issues = append(issues, errors.New("channelType无效"))
	}
	if channelType != model.ChannelMock && !isMockProviderBaseURL(in.BaseURL) {
		if baseURLIssues := validateAIProviderInputBaseURL(in.BaseURL); len(baseURLIssues) > 0 {
			issues = append(issues, baseURLIssues...)
		}
	}
	if in.TimeoutMS != 0 && (in.TimeoutMS < 1000 || in.TimeoutMS > 120000) {
		issues = append(issues, errors.New("timeoutMs必须在1000到120000之间"))
	}
	if in.RateLimitQPS < 0 || in.RateLimitQPS > 1000 {
		issues = append(issues, errors.New("rateLimitQps必须在0到1000之间"))
	}
	if in.CostPerCall < 0 {
		issues = append(issues, errors.New("costPerCall不能小于0"))
	}
	if issue := validateAIProviderInputSecretRef(in.SecretRef); issue != "" {
		issues = append(issues, errors.New(issue))
	}
	if err := validateAIProviderConfigJSON(in.ConfigJSON); err != nil {
		issues = append(issues, err)
	}
	if len(issues) > 0 {
		return errors.Join(issues...)
	}
	return nil
}

func validAIProviderCapability(capability string) bool {
	switch strings.TrimSpace(capability) {
	case model.TaskTypeTextGen, model.TaskTypeImageGen, model.TaskTypeVideoGen, model.TaskTypeTTS, model.TaskTypeQualityRepair:
		return true
	default:
		return false
	}
}

func validateAIProviderInputBaseURL(raw string) []error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []error{errors.New("baseURL不能为空")}
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return []error{errors.New("baseURL不是合法URL")}
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return []error{errors.New("baseURL仅支持HTTP/HTTPS")}
	}
	return nil
}

func validateAIProviderInputSecretRef(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.HasPrefix(raw, "env:") {
		return "secretRef仅支持env:变量名格式"
	}
	envName := strings.TrimSpace(strings.TrimPrefix(raw, "env:"))
	if envName == "" {
		return "secretRef的env变量名不能为空"
	}
	if !envRefNamePattern.MatchString(envName) {
		return "secretRef的env变量名只能包含大写字母、数字和下划线，且不能以数字开头"
	}
	return ""
}

func isMockProviderBaseURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	return strings.EqualFold(raw, "mock") || strings.EqualFold(raw, "https://mock.local")
}

func validateAIProviderConfigJSON(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var payload any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return fmt.Errorf("AI渠道扩展配置不是合法JSON: %w", err)
	}
	if hasSensitiveConfigKey(payload) {
		return ErrAIProviderConfigSensitive
	}
	return nil
}

func hasSensitiveConfigKey(value any) bool {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			if isSensitiveConfigKey(key) || hasSensitiveConfigKey(item) {
				return true
			}
		}
	case []any:
		for _, item := range v {
			if hasSensitiveConfigKey(item) {
				return true
			}
		}
	}
	return false
}

func isSensitiveConfigKey(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(key), "_", ""), "-", ""))
	switch normalized {
	case "authorization", "token", "accesstoken", "refreshtoken", "authtoken", "bearertoken":
		return true
	}
	return strings.Contains(normalized, "apikey") ||
		strings.Contains(normalized, "secret") ||
		strings.Contains(normalized, "credential") ||
		strings.Contains(normalized, "privatekey")
}

func sanitizeProviderError(message string) string {
	message = strings.TrimSpace(message)
	if message == "" {
		return ""
	}
	message = bearerTokenPattern.ReplaceAllString(message, "${1}***")
	message = apiKeyLikePattern.ReplaceAllStringFunc(message, func(value string) string {
		if len(value) <= 8 {
			return "***"
		}
		return value[:4] + "***" + value[len(value)-4:]
	})
	var payload any
	if err := json.Unmarshal([]byte(message), &payload); err != nil {
		return message
	}
	masked := sanitizeProviderErrorValue(payload)
	raw, err := json.Marshal(masked)
	if err != nil {
		return message
	}
	return string(raw)
}

func sanitizeProviderErrorValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(v))
		for key, item := range v {
			if isSensitiveConfigKey(key) {
				result[key] = "***"
				continue
			}
			result[key] = sanitizeProviderErrorValue(item)
		}
		return result
	case []any:
		result := make([]any, 0, len(v))
		for _, item := range v {
			result = append(result, sanitizeProviderErrorValue(item))
		}
		return result
	case string:
		return sanitizeProviderError(v)
	default:
		return value
	}
}

func encryptAPIKey(plain string) (string, error) {
	plain = strings.TrimSpace(plain)
	if plain == "" || strings.HasPrefix(plain, encryptedAPIKeyPrefix) {
		return plain, nil
	}
	block, err := aes.NewCipher(providerSecretKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return encryptedAPIKeyPrefix + base64.RawURLEncoding.EncodeToString(ciphertext), nil
}

func decryptAPIKey(stored string) (string, error) {
	stored = strings.TrimSpace(stored)
	if stored == "" || !strings.HasPrefix(stored, encryptedAPIKeyPrefix) {
		return stored, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(stored, encryptedAPIKeyPrefix))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(providerSecretKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("invalid encrypted api key")
	}
	nonce := raw[:gcm.NonceSize()]
	ciphertext := raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func providerSecretKey() []byte {
	secret := os.Getenv("AI_PROVIDER_SECRET")
	if secret == "" {
		secret = "ai-xcx-local-provider-secret"
	}
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

func maskAPIKey(stored, secretRef string) string {
	if strings.TrimSpace(secretRef) != "" {
		return "ref:" + strings.TrimSpace(secretRef)
	}
	if strings.TrimSpace(stored) == "" {
		return ""
	}
	plain, err := decryptAPIKey(stored)
	if err != nil || plain == "" {
		return "******"
	}
	if len(plain) <= 4 {
		return "****"
	}
	return "******" + plain[len(plain)-4:]
}

func truncateString(v string, max int) string {
	if len(v) <= max {
		return v
	}
	return v[:max]
}
