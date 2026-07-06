package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"ai-xcx-admin/internal/model"
)

const DefaultContentSafetySensitiveWords = ""
const DefaultContentSafetyTimeoutMS = 3000

type ContentSafetyConfig struct {
	Enabled        bool     `json:"contentSafetyEnabled"`
	Provider       string   `json:"contentSafetyProvider"`
	Endpoint       string   `json:"contentSafetyEndpoint"`
	Secret         string   `json:"contentSafetySecret,omitempty"`
	TimeoutMS      int      `json:"contentSafetyTimeoutMs"`
	SensitiveWords []string `json:"contentSafetyWords"`
}

type ContentSafetyResult struct {
	Status  string `json:"status"`
	Remark  string `json:"remark"`
	Keyword string `json:"keyword,omitempty"`
}

type ContentSafetyService struct {
	settingSvc *SettingService
	client     *http.Client
}

func NewContentSafetyService(settingSvc *SettingService) *ContentSafetyService {
	return &ContentSafetyService{settingSvc: settingSvc, client: http.DefaultClient}
}

func NewContentSafetyServiceWithClient(settingSvc *SettingService, client *http.Client) *ContentSafetyService {
	if client == nil {
		client = http.DefaultClient
	}
	return &ContentSafetyService{settingSvc: settingSvc, client: client}
}

func ContentSafetyConfigFromSettings(settingSvc *SettingService) ContentSafetyConfig {
	cfg := ContentSafetyConfig{
		Enabled:        true,
		Provider:       "local",
		TimeoutMS:      DefaultContentSafetyTimeoutMS,
		SensitiveWords: splitContentSafetyWords(DefaultContentSafetySensitiveWords),
	}
	if settingSvc == nil {
		return cfg
	}
	_, _ = settingSvc.Get(SettingGroupSystem, &cfg)
	cfg.Provider = normalizeContentSafetyProvider(cfg.Provider)
	cfg.Endpoint = strings.TrimSpace(cfg.Endpoint)
	cfg.Secret = strings.TrimSpace(cfg.Secret)
	if cfg.TimeoutMS <= 0 {
		cfg.TimeoutMS = DefaultContentSafetyTimeoutMS
	}
	cfg.SensitiveWords = normalizeContentSafetyWords(cfg.SensitiveWords)
	return cfg
}

func (s *ContentSafetyService) AuditAsset(asset model.UserAsset) ContentSafetyResult {
	cfg := ContentSafetyConfigFromSettings(s.settingSvc)
	return s.AuditAssetWithConfig(context.Background(), asset, cfg)
}

func (s *ContentSafetyService) AuditAssetWithConfig(ctx context.Context, asset model.UserAsset, cfg ContentSafetyConfig) ContentSafetyResult {
	result := AuditAssetContent(asset, cfg)
	if result.Status == model.AssetAuditRejected || !shouldRunRemoteContentSafety(cfg) {
		return result
	}
	remote, err := s.auditAssetRemote(ctx, asset, cfg)
	if err != nil {
		return ContentSafetyResult{
			Status: model.AssetAuditPending,
			Remark: strings.TrimSpace(firstNonEmptyContentSafety(
				result.Remark,
				"第三方内容审核失败，待人工复核："+err.Error(),
			)),
		}
	}
	if remote.Status == "" {
		remote.Status = model.AssetAuditPending
	}
	return remote
}

func (s *ContentSafetyService) ProbeRemoteGateway(ctx context.Context, cfg ContentSafetyConfig) (ContentSafetyResult, error) {
	cfg.Provider = normalizeContentSafetyProvider(cfg.Provider)
	cfg.Endpoint = strings.TrimSpace(cfg.Endpoint)
	cfg.Secret = strings.TrimSpace(cfg.Secret)
	if !cfg.Enabled {
		return ContentSafetyResult{}, errors.New("内容安全审核已关闭")
	}
	if cfg.Provider != "http" {
		return ContentSafetyResult{}, errors.New("当前未选择HTTP内容审核网关")
	}
	if cfg.Endpoint == "" {
		return ContentSafetyResult{}, errors.New("HTTP内容审核网关地址不能为空")
	}
	if cfg.TimeoutMS <= 0 {
		cfg.TimeoutMS = DefaultContentSafetyTimeoutMS
	}
	if cfg.TimeoutMS < 500 || cfg.TimeoutMS > 30000 {
		return ContentSafetyResult{}, errors.New("HTTP内容审核超时必须在500到30000ms之间")
	}
	return s.auditAssetRemote(ctx, model.UserAsset{
		UserID:     0,
		AssetType:  model.AssetTypeImage,
		SourceType: model.AssetSourceUpload,
		Title:      "content safety connectivity probe",
		URL:        "https://cdn.ai-xcx.localprod.com/probe/content-safety.png",
		Metadata:   `{"probe":true,"text":"content safety connectivity probe"}`,
	}, cfg)
}

func AuditAssetContent(asset model.UserAsset, cfg ContentSafetyConfig) ContentSafetyResult {
	if !cfg.Enabled {
		return ContentSafetyResult{Status: model.AssetAuditPending}
	}
	keyword := matchContentSafetyKeyword(assetSafetyText(asset), cfg.SensitiveWords)
	if keyword == "" {
		return ContentSafetyResult{Status: model.AssetAuditPending}
	}
	return ContentSafetyResult{
		Status:  model.AssetAuditRejected,
		Remark:  fmt.Sprintf("自动内容安全命中：%s", keyword),
		Keyword: keyword,
	}
}

type contentSafetyRemoteRequest struct {
	AssetID    uint   `json:"assetId,omitempty"`
	UserID     uint   `json:"userId"`
	AssetType  string `json:"assetType"`
	SourceType string `json:"sourceType"`
	SourceID   uint   `json:"sourceId"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	ThumbURL   string `json:"thumbUrl"`
	Metadata   string `json:"metadata"`
	Text       string `json:"text"`
}

type contentSafetyRemoteResponse struct {
	Status  string `json:"status"`
	Remark  string `json:"remark"`
	Keyword string `json:"keyword"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (s *ContentSafetyService) auditAssetRemote(ctx context.Context, asset model.UserAsset, cfg ContentSafetyConfig) (ContentSafetyResult, error) {
	timeout := time.Duration(cfg.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = DefaultContentSafetyTimeoutMS * time.Millisecond
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	payload := contentSafetyRemoteRequest{
		AssetID:    asset.ID,
		UserID:     asset.UserID,
		AssetType:  asset.AssetType,
		SourceType: asset.SourceType,
		SourceID:   asset.SourceID,
		Title:      asset.Title,
		URL:        asset.URL,
		ThumbURL:   asset.ThumbURL,
		Metadata:   asset.Metadata,
		Text:       assetSafetyText(asset),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return ContentSafetyResult{}, err
	}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, strings.TrimSpace(cfg.Endpoint), bytes.NewReader(body))
	if err != nil {
		return ContentSafetyResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.Secret != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.Secret)
	}
	client := s.client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return ContentSafetyResult{}, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return ContentSafetyResult{}, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return ContentSafetyResult{}, fmt.Errorf("审核服务状态码 %d", resp.StatusCode)
	}
	var remote contentSafetyRemoteResponse
	if err := json.Unmarshal(raw, &remote); err != nil {
		return ContentSafetyResult{}, err
	}
	if !remoteOK(remote.Code) {
		return ContentSafetyResult{}, errors.New(firstNonEmptyContentSafety(remote.Message, remote.Code, "审核服务返回失败"))
	}
	status := normalizeContentSafetyStatus(remote.Status)
	if status == "" {
		return ContentSafetyResult{}, errors.New("审核服务返回状态无效")
	}
	remark := strings.TrimSpace(remote.Remark)
	if remark == "" && strings.TrimSpace(remote.Keyword) != "" {
		remark = fmt.Sprintf("第三方内容审核命中：%s", strings.TrimSpace(remote.Keyword))
	}
	return ContentSafetyResult{Status: status, Remark: remark, Keyword: strings.TrimSpace(remote.Keyword)}, nil
}

func shouldRunRemoteContentSafety(cfg ContentSafetyConfig) bool {
	return cfg.Enabled &&
		normalizeContentSafetyProvider(cfg.Provider) == "http" &&
		strings.TrimSpace(cfg.Endpoint) != ""
}

func normalizeContentSafetyProvider(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "", "local", "sensitive_words":
		return "local"
	case "http", "https", "remote", "third_party":
		return "http"
	default:
		return strings.ToLower(strings.TrimSpace(provider))
	}
}

func normalizeContentSafetyStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "approved", "pass", "passed", "ok", "allow", "normal":
		return model.AssetAuditApproved
	case "rejected", "reject", "blocked", "deny", "denied", "failed":
		return model.AssetAuditRejected
	case "pending", "review", "manual", "unknown":
		return model.AssetAuditPending
	default:
		return ""
	}
}

func remoteOK(code string) bool {
	code = strings.TrimSpace(code)
	return code == "" || code == model.CodeSuccess || strings.EqualFold(code, "ok") || strings.EqualFold(code, "success")
}

func firstNonEmptyContentSafety(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func splitContentSafetyWords(raw string) []string {
	return normalizeContentSafetyWords(strings.FieldsFunc(raw, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ';' || r == '，' || r == '；'
	}))
}

func normalizeContentSafetyWords(words []string) []string {
	seen := make(map[string]bool, len(words))
	result := make([]string, 0, len(words))
	for _, word := range words {
		word = strings.TrimSpace(word)
		if word == "" {
			continue
		}
		key := normalizeContentSafetyText(word)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, word)
	}
	return result
}

func matchContentSafetyKeyword(text string, words []string) string {
	normalizedText := normalizeContentSafetyText(text)
	if normalizedText == "" {
		return ""
	}
	for _, word := range normalizeContentSafetyWords(words) {
		if strings.Contains(normalizedText, normalizeContentSafetyText(word)) {
			return word
		}
	}
	return ""
}

func assetSafetyText(asset model.UserAsset) string {
	parts := []string{asset.Title, asset.URL, asset.ThumbURL, asset.Metadata}
	var metadata map[string]any
	if err := json.Unmarshal([]byte(asset.Metadata), &metadata); err == nil {
		parts = append(parts, flattenSafetyValue(metadata)...)
	}
	return strings.Join(parts, "\n")
}

func flattenSafetyValue(value any) []string {
	switch v := value.(type) {
	case string:
		return []string{v}
	case []any:
		result := make([]string, 0, len(v))
		for _, item := range v {
			result = append(result, flattenSafetyValue(item)...)
		}
		return result
	case map[string]any:
		result := make([]string, 0, len(v))
		for _, item := range v {
			result = append(result, flattenSafetyValue(item)...)
		}
		return result
	default:
		return nil
	}
}

func normalizeContentSafetyText(text string) string {
	var builder strings.Builder
	for _, r := range strings.ToLower(text) {
		if unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r) {
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}
