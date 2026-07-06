package provider

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"ai-xcx-admin/internal/model"
)

const httpSyncTaskPrefix = "http-sync|"

type HTTPProviderConfig struct {
	SubmitPath        string            `json:"submitPath"`
	QueryPath         string            `json:"queryPath"`
	ModelsPath        string            `json:"modelsPath"`
	ModelsDataPath    string            `json:"modelsDataPath"`
	ModelIDPath       string            `json:"modelIdPath"`
	ModelNamePath     string            `json:"modelNamePath"`
	ModelProfile      string            `json:"modelProfile"`
	AuthHeader        string            `json:"authHeader"`
	AuthScheme        string            `json:"authScheme"`
	Headers           map[string]string `json:"headers"`
	RequestMode       string            `json:"requestMode"`
	SystemPrompt      string            `json:"systemPrompt"`
	ResultPath        string            `json:"resultPath"`
	TaskIDPath        string            `json:"taskIdPath"`
	StatusPath        string            `json:"statusPath"`
	ErrorCodePath     string            `json:"errorCodePath"`
	ErrorPath         string            `json:"errorPath"`
	MaxTokens         int               `json:"maxTokens"`
	Temperature       *float64          `json:"temperature"`
	ImageSize         string            `json:"imageSize"`
	ImageQuality      string            `json:"imageQuality"`
	ImageStyle        string            `json:"imageStyle"`
	ImageFormat       string            `json:"imageFormat"`
	ImageCount        int               `json:"imageCount"`
	Background        string            `json:"background"`
	Moderation        string            `json:"moderation"`
	OutputCompression *int              `json:"outputCompression"`
	AspectRatio       string            `json:"aspectRatio"`
	Resolution        string            `json:"resolution"`
	CFGScale          *float64          `json:"cfgScale"`
	Steps             int               `json:"steps"`
	Seed              *int64            `json:"seed"`
	TextMode          *bool             `json:"textMode"`
	ResponseAsync     bool              `json:"responseAsync"`
}

type HTTPProvider struct {
	name      string
	baseURL   string
	apiKey    string
	modelName string
	timeout   time.Duration
	cfg       HTTPProviderConfig
	initErr   error
	client    *http.Client
}

func NewFromConfig(cfg model.AIProvider) AIProvider {
	if isMockConfig(cfg) {
		return NewMockProvider(cfg.Name)
	}
	return NewHTTPProvider(cfg)
}

func NewHTTPProvider(cfg model.AIProvider) *HTTPProvider {
	httpCfg := HTTPProviderConfig{
		SubmitPath:     "/tasks",
		QueryPath:      "/tasks/{providerTaskId}",
		ModelsPath:     "/models",
		ModelsDataPath: "data",
		ModelIDPath:    "id",
		ModelNamePath:  "name",
		AuthHeader:     "Authorization",
		AuthScheme:     "Bearer",
	}
	var initErr error
	if strings.TrimSpace(cfg.ConfigJSON) != "" {
		if err := json.Unmarshal([]byte(cfg.ConfigJSON), &httpCfg); err != nil {
			initErr = fmt.Errorf("解析渠道配置失败: %w", err)
		}
	}
	applyImageModelProfile(&httpCfg, strings.TrimSpace(cfg.ModelName))
	if normalizeRequestMode(httpCfg.RequestMode) == "openai_image" && strings.TrimSpace(httpCfg.SubmitPath) == "/tasks" {
		httpCfg.SubmitPath = "/images/generations"
	}
	timeout := time.Duration(cfg.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" && initErr == nil {
		initErr = errors.New("真实AI渠道缺少Base URL")
	}

	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" && strings.TrimSpace(cfg.SecretRef) != "" {
		apiKey = secretFromRef(cfg.SecretRef)
	}

	return &HTTPProvider{
		name:      cfg.Name,
		baseURL:   baseURL,
		apiKey:    apiKey,
		modelName: strings.TrimSpace(cfg.ModelName),
		timeout:   timeout,
		cfg:       httpCfg,
		initErr:   initErr,
		client:    &http.Client{Timeout: timeout},
	}
}

func (p *HTTPProvider) Name() string {
	return p.name
}

func (p *HTTPProvider) Submit(ctx context.Context, params TaskParams) (string, error) {
	if p.initErr != nil {
		return "", p.initErr
	}
	var raw map[string]any
	var err error
	if p.shouldSubmitImageMultipart(params) {
		raw, err = p.submitImageMultipart(ctx, params)
	} else {
		body, buildErr := p.buildSubmitBody(params)
		if buildErr != nil {
			return "", buildErr
		}
		raw, err = p.doJSON(ctx, http.MethodPost, p.buildURL(p.submitPath(params), ""), body)
	}
	if err != nil {
		return "", err
	}

	taskID, result, err := parseHTTPProviderResponse(raw)
	if p.cfg.ResponseAsync {
		taskID = firstNonEmpty(
			valueAtString(raw, p.cfg.TaskIDPath),
			taskID,
		)
		status := normalizeStatus(firstNonEmpty(valueAtString(raw, p.cfg.StatusPath), result.Status))
		if status == "succeeded" || status == "failed" {
			result = p.resultFromResponse(raw, result)
		} else {
			result.Status = status
		}
	} else if p.hasResponseMapping() {
		result = p.resultFromResponse(raw, result)
	}
	if err != nil {
		return "", err
	}
	if result.Status == "succeeded" || result.Status == "failed" {
		return encodeSyncTask(result)
	}
	if taskID == "" {
		return "", errors.New("AI渠道未返回providerTaskId")
	}
	return taskID, nil
}

func (p *HTTPProvider) QueryResult(ctx context.Context, providerTaskID string) (TaskResult, error) {
	if strings.HasPrefix(providerTaskID, httpSyncTaskPrefix) {
		return decodeSyncTask(providerTaskID)
	}
	if p.initErr != nil {
		return TaskResult{}, p.initErr
	}
	raw, err := p.doJSON(ctx, http.MethodGet, p.buildURL(p.cfg.QueryPath, providerTaskID), nil)
	if err != nil {
		return TaskResult{}, err
	}
	_, result, err := parseHTTPProviderResponse(raw)
	if p.cfg.ResultPath != "" || p.cfg.StatusPath != "" || p.cfg.ErrorPath != "" {
		result = p.resultFromResponse(raw, result)
	}
	return result, err
}

func (p *HTTPProvider) shouldSubmitImageMultipart(params TaskParams) bool {
	profile := normalizeImageModelProfile(p.cfg.ModelProfile, p.modelName)
	return normalizeRequestMode(p.cfg.RequestMode) == "openai_image" &&
		len(params.Assets) > 0 &&
		(profile == "stepfun_step_image_edit_2" || profile == "openai_gpt_image_2")
}

func (p *HTTPProvider) submitPath(params TaskParams) string {
	profile := normalizeImageModelProfile(p.cfg.ModelProfile, p.modelName)
	if profile == "openai_gpt_image_2" && len(params.Assets) > 0 && strings.TrimSpace(p.cfg.SubmitPath) == "/images/generations" {
		return "/images/edits"
	}
	if profile == "stepfun_step_image_edit_2" && len(params.Assets) == 0 && strings.TrimSpace(p.cfg.SubmitPath) == "/images/edits" {
		return "/images/generations"
	}
	return p.cfg.SubmitPath
}

func (p *HTTPProvider) submitImageMultipart(ctx context.Context, params TaskParams) (map[string]any, error) {
	body, err := p.buildSubmitBody(params)
	if err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	for key, value := range body {
		if key == "image" || key == "images" {
			continue
		}
		if err := writer.WriteField(key, fmt.Sprint(value)); err != nil {
			return nil, err
		}
	}
	for index, asset := range params.Assets {
		if strings.TrimSpace(asset.URL) == "" {
			continue
		}
		fieldName := "image[]"
		if normalizeImageModelProfile(p.cfg.ModelProfile, p.modelName) == "stepfun_step_image_edit_2" {
			fieldName = "image"
		}
		fileName := imageFileName(asset, index)
		part, err := writer.CreateFormFile(fieldName, fileName)
		if err != nil {
			return nil, err
		}
		if err := p.writeAssetToPart(ctx, asset.URL, part); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	reqCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, p.buildURL(p.submitPath(params), ""), &buffer)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", writer.FormDataContentType())
	for key, value := range p.cfg.Headers {
		if strings.TrimSpace(key) != "" {
			req.Header.Set(key, value)
		}
	}
	if p.apiKey != "" && strings.TrimSpace(p.cfg.AuthHeader) != "" {
		value := p.apiKey
		if scheme := strings.TrimSpace(p.cfg.AuthScheme); scheme != "" {
			value = scheme + " " + value
		}
		req.Header.Set(p.cfg.AuthHeader, value)
	}
	return p.do(req)
}

func (p *HTTPProvider) writeAssetToPart(ctx context.Context, rawURL string, dst io.Writer) error {
	if strings.HasPrefix(rawURL, "data:") {
		payload := rawURL
		if comma := strings.Index(payload, ","); comma >= 0 {
			payload = payload[comma+1:]
		}
		decoded, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return err
		}
		_, err = dst.Write(decoded)
		return err
	}
	reqCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("下载参考图失败: %s", resp.Status)
	}
	_, err = io.Copy(dst, io.LimitReader(resp.Body, 20<<20))
	return err
}

func (p *HTTPProvider) ListModels(ctx context.Context) ([]ModelInfo, error) {
	if p.initErr != nil {
		return nil, p.initErr
	}
	raw, err := p.doJSON(ctx, http.MethodGet, p.buildURL(p.cfg.ModelsPath, ""), nil)
	if err != nil {
		return nil, err
	}
	models := parseHTTPProviderModels(raw, p.cfg)
	if len(models) == 0 {
		return nil, errors.New("AI渠道未返回可用模型")
	}
	return models, nil
}

func (p *HTTPProvider) buildSubmitBody(params TaskParams) (map[string]any, error) {
	switch normalizeRequestMode(p.cfg.RequestMode) {
	case "openai_chat":
		body := map[string]any{
			"model":    p.modelName,
			"messages": buildOpenAIChatMessages(strings.TrimSpace(p.cfg.SystemPrompt), params),
		}
		if p.cfg.MaxTokens > 0 {
			body["max_tokens"] = p.cfg.MaxTokens
		}
		if p.cfg.Temperature != nil {
			body["temperature"] = *p.cfg.Temperature
		}
		for key, value := range params.Extra {
			if strings.HasPrefix(key, "openai_") {
				body[strings.TrimPrefix(key, "openai_")] = value
			}
		}
		return body, nil
	case "openai_image":
		return p.buildImageBody(params)
	default:
		return map[string]any{
			"taskType": params.TaskType,
			"prompt":   params.Prompt,
			"model":    p.modelName,
			"extra":    params.Extra,
		}, nil
	}
}

func buildOpenAIChatMessages(systemPrompt string, params TaskParams) []map[string]any {
	messages := make([]map[string]any, 0, 2)
	if strings.TrimSpace(systemPrompt) != "" {
		messages = append(messages, map[string]any{"role": "system", "content": strings.TrimSpace(systemPrompt)})
	}
	user := map[string]any{"role": "user", "content": params.Prompt}
	if content := buildOpenAIChatUserContent(params); len(content) > 1 {
		user["content"] = content
	}
	messages = append(messages, user)
	return messages
}

func buildOpenAIChatUserContent(params TaskParams) []map[string]any {
	content := []map[string]any{{"type": "text", "text": params.Prompt}}
	imageCount := 0
	for _, asset := range params.Assets {
		if asset.AssetType != model.AssetTypeImage {
			continue
		}
		assetURL := strings.TrimSpace(asset.URL)
		if assetURL == "" {
			continue
		}
		content = append(content, map[string]any{
			"type":      "image_url",
			"image_url": map[string]any{"url": assetURL},
		})
		imageCount += 1
		if imageCount >= 3 {
			break
		}
	}
	return content
}

func (p *HTTPProvider) buildImageBody(params TaskParams) (map[string]any, error) {
	profile := normalizeImageModelProfile(p.cfg.ModelProfile, p.modelName)
	switch profile {
	case "openai_gpt_image_2":
		return p.buildOpenAIGPTImage2Body(params)
	case "xai_grok_imagine_image_quality":
		return p.buildXAIImagineBody(params)
	case "stepfun_step_image_edit_2":
		return p.buildStepFunImageEdit2Body(params)
	default:
		return p.buildGenericOpenAIImageBody(params), nil
	}
}

func (p *HTTPProvider) buildGenericOpenAIImageBody(params TaskParams) map[string]any {
	body := map[string]any{"prompt": params.Prompt}
	if p.modelName != "" {
		body["model"] = p.modelName
	}
	if value := firstNonEmpty(p.cfg.ImageSize, extraString(params.Extra, "imageSize", "size"), imageSizeFromRatio(extraString(params.Extra, "ratio"))); value != "" {
		body["size"] = value
	}
	if value := firstNonEmpty(p.cfg.ImageQuality, genericImageQualityFromExtra(params.Extra)); value != "" {
		body["quality"] = value
	}
	if value := firstNonEmpty(p.cfg.ImageStyle, extraString(params.Extra, "imageStyle", "style"), extraString(params.Extra, "visualStyle")); value != "" {
		body["style"] = value
	}
	if value := firstNonEmpty(p.cfg.ImageFormat, extraString(params.Extra, "imageFormat", "responseFormat", "response_format")); value != "" {
		body["response_format"] = value
	}
	if count := firstPositiveInt(p.cfg.ImageCount, extraInt(params.Extra, "imageCount", "n", "count")); count > 0 {
		body["n"] = count
	}
	addOpenAIPrefixedExtra(body, params.Extra)
	return body
}

func (p *HTTPProvider) buildOpenAIGPTImage2Body(params TaskParams) (map[string]any, error) {
	body := map[string]any{
		"model":  "gpt-image-2",
		"prompt": params.Prompt,
	}
	size := firstNonEmpty(p.cfg.ImageSize, extraString(params.Extra, "imageSize", "size"), imageSizeFromRatio(extraString(params.Extra, "ratio")), "1024x1024")
	if err := validateOpenAIGPTImage2Size(size); err != nil {
		return nil, err
	}
	body["size"] = size
	quality := firstNonEmpty(p.cfg.ImageQuality, openAIImageQualityFromExtra(params.Extra), "medium")
	if !oneOf(quality, "low", "medium", "high", "auto") {
		return nil, fmt.Errorf("gpt-image-2 quality无效: %s", quality)
	}
	body["quality"] = quality
	format := firstNonEmpty(p.cfg.ImageFormat, extraString(params.Extra, "imageFormat", "outputFormat", "output_format"), "webp")
	if !oneOf(format, "png", "jpeg", "webp") {
		return nil, fmt.Errorf("gpt-image-2 output_format无效: %s", format)
	}
	body["output_format"] = format
	if compression, ok := imageCompression(p.cfg.OutputCompression, params.Extra); ok {
		if format == "png" {
			return nil, errors.New("gpt-image-2 output_compression仅支持jpeg/webp")
		}
		if compression < 0 || compression > 100 {
			return nil, errors.New("gpt-image-2 output_compression必须在0到100之间")
		}
		body["output_compression"] = compression
	}
	background := firstNonEmpty(p.cfg.Background, extraString(params.Extra, "background"), "auto")
	if !oneOf(background, "auto", "opaque") {
		return nil, fmt.Errorf("gpt-image-2 background无效: %s", background)
	}
	body["background"] = background
	moderation := firstNonEmpty(p.cfg.Moderation, extraString(params.Extra, "moderation"), "auto")
	if !oneOf(moderation, "auto", "low") {
		return nil, fmt.Errorf("gpt-image-2 moderation无效: %s", moderation)
	}
	body["moderation"] = moderation
	body["n"] = 1
	return body, nil
}

func (p *HTTPProvider) buildXAIImagineBody(params TaskParams) (map[string]any, error) {
	body := map[string]any{
		"model":  firstNonEmpty(p.modelName, "grok-imagine-image-quality"),
		"prompt": params.Prompt,
	}
	count := firstPositiveInt(p.cfg.ImageCount, extraInt(params.Extra, "imageCount", "n", "count"), 1)
	if count < 1 || count > 10 {
		return nil, errors.New("xAI n必须在1到10之间")
	}
	body["n"] = count
	aspectRatio := firstNonEmpty(p.cfg.AspectRatio, extraString(params.Extra, "aspectRatio", "aspect_ratio"), aspectRatioFromBusiness(extraString(params.Extra, "ratio")), "1:1")
	if !oneOf(aspectRatio, "1:1", "16:9", "9:16", "4:3", "3:4", "3:2", "2:3", "2:1", "1:2", "auto") {
		return nil, fmt.Errorf("xAI aspect_ratio无效: %s", aspectRatio)
	}
	body["aspect_ratio"] = aspectRatio
	resolution := firstNonEmpty(p.cfg.Resolution, extraString(params.Extra, "resolution"), xAIResolutionFromBusiness(extraString(params.Extra, "quality")), "1k")
	if !oneOf(resolution, "1k", "2k") {
		return nil, fmt.Errorf("xAI resolution无效: %s", resolution)
	}
	body["resolution"] = resolution
	format := firstNonEmpty(p.cfg.ImageFormat, extraString(params.Extra, "imageFormat", "responseFormat", "response_format"), "url")
	if !oneOf(format, "url", "b64_json") {
		return nil, fmt.Errorf("xAI response_format无效: %s", format)
	}
	body["response_format"] = format
	if len(params.Assets) > 0 {
		body["image"] = params.Assets[0].URL
	}
	return body, nil
}

func (p *HTTPProvider) buildStepFunImageEdit2Body(params TaskParams) (map[string]any, error) {
	body := map[string]any{
		"model":  firstNonEmpty(p.modelName, "step-image-edit-2"),
		"prompt": params.Prompt,
	}
	size := firstNonEmpty(p.cfg.ImageSize, extraString(params.Extra, "imageSize", "size"), stepFunSizeFromRatio(extraString(params.Extra, "ratio")), "1024x1024")
	if !oneOf(size, "1024x1024", "768x1360", "896x1184", "1360x768", "1184x896") {
		return nil, fmt.Errorf("step-image-edit-2 size无效: %s", size)
	}
	body["size"] = size
	format := firstNonEmpty(p.cfg.ImageFormat, extraString(params.Extra, "imageFormat", "responseFormat", "response_format"), "b64_json")
	if format != "b64_json" {
		return nil, errors.New("step-image-edit-2 response_format仅支持b64_json")
	}
	body["response_format"] = format
	if p.cfg.CFGScale != nil {
		body["cfg_scale"] = *p.cfg.CFGScale
	}
	if p.cfg.Steps > 0 {
		body["steps"] = p.cfg.Steps
	}
	if p.cfg.Seed != nil {
		body["seed"] = *p.cfg.Seed
	}
	if p.cfg.TextMode != nil {
		body["text_mode"] = *p.cfg.TextMode
	}
	return body, nil
}

func (p *HTTPProvider) resultFromResponse(raw map[string]any, fallback TaskResult) TaskResult {
	result := fallback
	switch normalizeRequestMode(p.cfg.RequestMode) {
	case "openai_chat":
		if text := valueAtString(raw, "choices.0.message.content"); text != "" {
			result.Text = text
			result.ResultURL = ""
			result.Status = "succeeded"
		}
		if errMsg := valueAtString(raw, "error.message"); errMsg != "" {
			result.ErrorMsg = errMsg
			result.Status = "failed"
		}
		if errCode := valueAtString(raw, "error.code"); errCode != "" {
			result.ErrorCode = errCode
		}
	case "openai_image":
		if urls := imageResultURLs(raw); len(urls) > 0 {
			result.ResultURLs = urls
			result.ResultURL = urls[0]
			result.Text = ""
			result.Status = "succeeded"
		}
		if resultURL := firstNonEmpty(
			valueAtString(raw, "data.0.url"),
			valueAtString(raw, "data.0.image_url.url"),
			valueAtString(raw, "output.0.url"),
			valueAtString(raw, "url"),
		); resultURL != "" {
			result.ResultURL = resultURL
			result.Text = ""
			result.Status = "succeeded"
		}
		if b64 := firstNonEmpty(
			valueAtString(raw, "data.0.b64_json"),
			valueAtString(raw, "data.0.b64"),
			valueAtString(raw, "b64_json"),
		); b64 != "" {
			result.ResultURL = "data:image/png;base64," + b64
			result.Text = ""
			result.Status = "succeeded"
		}
		if errMsg := valueAtString(raw, "error.message"); errMsg != "" {
			result.ErrorMsg = errMsg
			result.Status = "failed"
		}
		if errCode := valueAtString(raw, "error.code"); errCode != "" {
			result.ErrorCode = errCode
		}
	}
	if p.cfg.ResultPath != "" {
		if value := valueAtString(raw, p.cfg.ResultPath); value != "" {
			if looksLikeURL(value) {
				result.ResultURL = value
				result.Text = ""
			} else {
				result.Text = value
			}
			if result.Status == "" || result.Status == "processing" {
				result.Status = "succeeded"
			}
		}
	}
	if urls := genericResultURLs(raw); len(urls) > 0 {
		result.ResultURLs = urls
		if result.ResultURL == "" {
			result.ResultURL = urls[0]
		}
		if result.Status == "" || result.Status == "processing" {
			result.Status = "succeeded"
		}
	}
	if p.cfg.StatusPath != "" {
		if status := normalizeStatus(valueAtString(raw, p.cfg.StatusPath)); status != "" {
			result.Status = status
		}
	}
	if p.cfg.ErrorPath != "" {
		if errMsg := valueAtString(raw, p.cfg.ErrorPath); errMsg != "" {
			result.ErrorMsg = errMsg
			result.Status = "failed"
		}
	}
	if p.cfg.ErrorCodePath != "" {
		if errCode := valueAtString(raw, p.cfg.ErrorCodePath); errCode != "" {
			result.ErrorCode = errCode
		}
	}
	if result.Status == "" {
		switch {
		case result.ErrorMsg != "":
			result.Status = "failed"
		case result.ResultURL != "" || result.Text != "":
			result.Status = "succeeded"
		default:
			result.Status = "processing"
		}
	}
	return result
}

func (p *HTTPProvider) hasResponseMapping() bool {
	return normalizeRequestMode(p.cfg.RequestMode) != "" ||
		strings.TrimSpace(p.cfg.ResultPath) != "" ||
		strings.TrimSpace(p.cfg.StatusPath) != "" ||
		strings.TrimSpace(p.cfg.ErrorCodePath) != "" ||
		strings.TrimSpace(p.cfg.ErrorPath) != ""
}

func (p *HTTPProvider) doJSON(ctx context.Context, method, requestURL string, body any) (map[string]any, error) {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(payload)
	}
	reqCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, method, requestURL, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range p.cfg.Headers {
		if strings.TrimSpace(key) != "" {
			req.Header.Set(key, value)
		}
	}
	if p.apiKey != "" && strings.TrimSpace(p.cfg.AuthHeader) != "" {
		value := p.apiKey
		if scheme := strings.TrimSpace(p.cfg.AuthScheme); scheme != "" {
			value = scheme + " " + value
		}
		req.Header.Set(p.cfg.AuthHeader, value)
	}

	return p.do(req)
}

func (p *HTTPProvider) do(req *http.Request) (map[string]any, error) {
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(rawBody))
		if msg == "" {
			msg = resp.Status
		}
		return nil, fmt.Errorf("AI渠道HTTP失败: %s", msg)
	}
	if len(rawBody) == 0 {
		return nil, errors.New("AI渠道返回空响应")
	}
	var out map[string]any
	if err := json.Unmarshal(rawBody, &out); err != nil {
		return nil, fmt.Errorf("解析AI渠道响应失败: %w", err)
	}
	return out, nil
}

func imageFileName(asset TaskAsset, index int) string {
	if strings.TrimSpace(asset.Title) != "" {
		name := path.Base(strings.TrimSpace(asset.Title))
		if strings.Contains(name, ".") {
			return name
		}
	}
	if parsed, err := url.Parse(asset.URL); err == nil {
		name := path.Base(parsed.Path)
		if name != "." && name != "/" && strings.Contains(name, ".") {
			return name
		}
	}
	return fmt.Sprintf("image-%d.png", index+1)
}

func (p *HTTPProvider) buildURL(path, providerTaskID string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		path = "/tasks/{providerTaskId}"
	}
	path = strings.ReplaceAll(path, "{providerTaskId}", url.PathEscape(providerTaskID))
	path = strings.ReplaceAll(path, ":providerTaskId", url.PathEscape(providerTaskID))
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return p.baseURL + path
}

func parseHTTPProviderResponse(raw map[string]any) (string, TaskResult, error) {
	payload := unwrapData(raw)
	taskID := stringByKeys(payload, "providerTaskId", "providerTaskID", "taskId", "taskID", "id", "requestId")
	result := TaskResult{
		Status:    normalizeStatus(stringByKeys(payload, "status", "state", "taskStatus")),
		ResultURL: stringByKeys(payload, "resultUrl", "resultURL", "outputUrl", "outputURL", "fileUrl", "fileURL", "url"),
		Text:      stringByKeys(payload, "text", "content", "output"),
		ErrorCode: stringByKeys(payload, "errorCode", "errCode", "code"),
		ErrorMsg:  stringByKeys(payload, "errorMsg", "errorMessage", "message", "error"),
	}
	if urls := genericResultURLs(payload); len(urls) > 0 {
		result.ResultURLs = urls
		if result.ResultURL == "" {
			result.ResultURL = urls[0]
		}
	}
	if result.ErrorCode == "" {
		if errPayload, ok := payload["error"].(map[string]any); ok {
			result.ErrorCode = stringByKeys(errPayload, "code", "errorCode", "errCode")
		}
	}
	if result.ErrorMsg == "" {
		if errPayload, ok := payload["error"].(map[string]any); ok {
			result.ErrorMsg = stringByKeys(errPayload, "message", "errorMessage", "msg")
		}
	}
	if result.Text == "" {
		if resultValue, ok := payload["result"].(string); ok {
			if looksLikeURL(resultValue) {
				result.ResultURL = resultValue
			} else {
				result.Text = resultValue
			}
		}
	}
	if result.Status == "" {
		switch {
		case result.ErrorMsg != "":
			result.Status = "failed"
		case result.ResultURL != "" || len(result.ResultURLs) > 0 || result.Text != "":
			result.Status = "succeeded"
		default:
			result.Status = "processing"
		}
	}
	if result.Status == "failed" && result.ErrorMsg == "" {
		result.ErrorMsg = "provider returned failed"
	}
	return taskID, result, nil
}

func unwrapData(raw map[string]any) map[string]any {
	if data, ok := raw["data"].(map[string]any); ok {
		return data
	}
	return raw
}

func parseHTTPProviderModels(raw map[string]any, cfg HTTPProviderConfig) []ModelInfo {
	values := valuesAt(raw, firstNonEmpty(cfg.ModelsDataPath, "data"))
	if len(values) == 0 {
		if items, ok := raw["models"].([]any); ok {
			values = items
		} else if items, ok := raw["data"].([]any); ok {
			values = items
		}
	}
	models := make([]ModelInfo, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		item, ok := value.(map[string]any)
		if !ok {
			if id := stringFromAny(value); id != "" {
				item = map[string]any{"id": id, "name": id}
			} else {
				continue
			}
		}
		id := firstNonEmpty(
			valueAtString(item, firstNonEmpty(cfg.ModelIDPath, "id")),
			stringByKeys(item, "id", "model", "name"),
		)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		name := firstNonEmpty(
			valueAtString(item, firstNonEmpty(cfg.ModelNamePath, "name")),
			stringByKeys(item, "name", "displayName", "label"),
			id,
		)
		models = append(models, ModelInfo{
			ID:         id,
			Name:       name,
			Capability: stringByKeys(item, "capability", "taskType", "type"),
		})
	}
	return models
}

func applyImageModelProfile(cfg *HTTPProviderConfig, modelName string) {
	profile := normalizeImageModelProfile(cfg.ModelProfile, modelName)
	cfg.ModelProfile = profile
	switch profile {
	case "openai_gpt_image_2":
		cfg.RequestMode = "openai_image"
		if strings.TrimSpace(cfg.SubmitPath) == "" || strings.TrimSpace(cfg.SubmitPath) == "/tasks" {
			cfg.SubmitPath = "/images/generations"
		}
	case "xai_grok_imagine_image_quality":
		cfg.RequestMode = "openai_image"
		if strings.TrimSpace(cfg.SubmitPath) == "" || strings.TrimSpace(cfg.SubmitPath) == "/tasks" {
			cfg.SubmitPath = "/images/generations"
		}
	case "stepfun_step_image_edit_2":
		cfg.RequestMode = "openai_image"
		if strings.TrimSpace(cfg.SubmitPath) == "" || strings.TrimSpace(cfg.SubmitPath) == "/tasks" {
			cfg.SubmitPath = "/images/edits"
		}
	}
}

func normalizeImageModelProfile(profile, modelName string) string {
	value := strings.ToLower(strings.TrimSpace(profile))
	value = strings.ReplaceAll(value, "-", "_")
	switch value {
	case "openai_gpt_image_2", "gpt_image_2", "gpt_image2":
		return "openai_gpt_image_2"
	case "xai_grok_imagine_image_quality", "grok_imagine_image_quality":
		return "xai_grok_imagine_image_quality"
	case "stepfun_step_image_edit_2", "step_image_edit_2":
		return "stepfun_step_image_edit_2"
	}
	model := strings.ToLower(strings.TrimSpace(modelName))
	switch model {
	case "gpt-image-2":
		return "openai_gpt_image_2"
	case "grok-imagine-image-quality":
		return "xai_grok_imagine_image_quality"
	case "step-image-edit-2":
		return "stepfun_step_image_edit_2"
	default:
		return value
	}
}

func valuesAt(raw map[string]any, path string) []any {
	path = strings.TrimSpace(path)
	if path == "" || raw == nil {
		return nil
	}
	var current any = raw
	for _, part := range strings.Split(path, ".") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil
		}
		switch node := current.(type) {
		case map[string]any:
			value, ok := node[part]
			if !ok {
				return nil
			}
			current = value
		case []any:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(node) {
				return nil
			}
			current = node[index]
		default:
			return nil
		}
	}
	switch value := current.(type) {
	case []any:
		return value
	case []map[string]any:
		values := make([]any, 0, len(value))
		for _, item := range value {
			values = append(values, item)
		}
		return values
	default:
		return nil
	}
}

func stringFromAny(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case json.Number:
		return v.String()
	case float64:
		if v == float64(int64(v)) {
			return fmt.Sprintf("%.0f", v)
		}
		return fmt.Sprintf("%g", v)
	default:
		return ""
	}
}

func stringByKeys(raw map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := raw[key]; ok {
			switch v := value.(type) {
			case string:
				return strings.TrimSpace(v)
			case json.Number:
				return v.String()
			case float64:
				if v == float64(int64(v)) {
					return fmt.Sprintf("%.0f", v)
				}
			}
		}
	}
	return ""
}

func imageResultURLs(raw map[string]any) []string {
	var urls []string
	for _, item := range valuesAt(raw, "data") {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		value := firstNonEmpty(
			valueAtString(entry, "url"),
			valueAtString(entry, "image_url.url"),
		)
		if value == "" {
			if b64 := firstNonEmpty(valueAtString(entry, "b64_json"), valueAtString(entry, "b64")); b64 != "" {
				value = "data:image/png;base64," + b64
			}
		}
		if value != "" {
			urls = append(urls, value)
		}
	}
	for _, item := range valuesAt(raw, "output") {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if value := firstNonEmpty(valueAtString(entry, "url"), valueAtString(entry, "image_url.url")); value != "" {
			urls = append(urls, value)
		}
	}
	return compactResultURLs(urls)
}

func genericResultURLs(raw map[string]any) []string {
	for _, key := range []string{"resultUrls", "resultURLs", "outputUrls", "outputURLs", "fileUrls", "fileURLs", "urls", "images"} {
		if urls := urlsFromValue(raw[key]); len(urls) > 0 {
			return urls
		}
	}
	return nil
}

func urlsFromValue(value any) []string {
	var urls []string
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			urls = append(urls, urlsFromValue(item)...)
		}
	case []string:
		urls = append(urls, v...)
	case map[string]any:
		urls = append(urls, firstNonEmpty(
			stringByKeys(v, "url", "resultUrl", "resultURL", "outputUrl", "outputURL", "fileUrl", "fileURL"),
			valueAtString(v, "image_url.url"),
		))
	case string:
		urls = append(urls, v)
	}
	return compactResultURLs(urls)
}

func compactResultURLs(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func valueAtString(raw map[string]any, path string) string {
	path = strings.TrimSpace(path)
	if path == "" || raw == nil {
		return ""
	}
	var current any = raw
	for _, part := range strings.Split(path, ".") {
		part = strings.TrimSpace(part)
		if part == "" {
			return ""
		}
		switch node := current.(type) {
		case map[string]any:
			value, ok := node[part]
			if !ok {
				return ""
			}
			current = value
		case []any:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(node) {
				return ""
			}
			current = node[index]
		default:
			return ""
		}
	}
	switch value := current.(type) {
	case string:
		return strings.TrimSpace(value)
	case json.Number:
		return value.String()
	case float64:
		if value == float64(int64(value)) {
			return fmt.Sprintf("%.0f", value)
		}
		return fmt.Sprintf("%g", value)
	case bool:
		if value {
			return "true"
		}
		return "false"
	default:
		return ""
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func normalizeRequestMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "openai_chat", "openai-chat", "openai":
		return "openai_chat"
	case "openai_image", "openai-image", "openai_images", "openai-images", "openai_image_generation", "openai-image-generation":
		return "openai_image"
	default:
		return ""
	}
}

func extraString(extra map[string]any, keys ...string) string {
	for _, key := range keys {
		value, ok := extra[key]
		if !ok {
			continue
		}
		if str := stringFromAny(value); str != "" {
			return str
		}
	}
	return ""
}

func extraInt(extra map[string]any, keys ...string) int {
	for _, key := range keys {
		value, ok := extra[key]
		if !ok {
			continue
		}
		switch v := value.(type) {
		case int:
			return v
		case int64:
			return int(v)
		case float64:
			return int(v)
		case json.Number:
			if n, err := strconv.Atoi(v.String()); err == nil {
				return n
			}
		case string:
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				return n
			}
		}
	}
	return 0
}

func firstPositiveInt(values ...int) int {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}

func addOpenAIPrefixedExtra(body map[string]any, extra map[string]any) {
	for key, value := range extra {
		if strings.HasPrefix(key, "openai_") {
			body[strings.TrimPrefix(key, "openai_")] = value
		}
	}
}

func imageCompression(configValue *int, extra map[string]any) (int, bool) {
	if configValue != nil {
		return *configValue, true
	}
	value := extraInt(extra, "outputCompression", "output_compression")
	if value > 0 {
		return value, true
	}
	if raw, ok := extra["outputCompression"]; ok {
		if n, ok := raw.(float64); ok && n == 0 {
			return 0, true
		}
	}
	if raw, ok := extra["output_compression"]; ok {
		if n, ok := raw.(float64); ok && n == 0 {
			return 0, true
		}
	}
	return 0, false
}

func aspectRatioFromBusiness(ratio string) string {
	switch normalizeBusinessRatio(ratio) {
	case "1:1", "3:4", "4:5", "9:16", "16:9":
		return normalizeBusinessRatio(ratio)
	default:
		return ""
	}
}

func imageSizeFromRatio(ratio string) string {
	switch normalizeBusinessRatio(ratio) {
	case "1:1":
		return "1024x1024"
	case "3:4":
		return "1024x1360"
	case "4:5":
		return "1024x1280"
	case "9:16":
		return "1024x1792"
	case "16:9":
		return "1792x1024"
	default:
		return ""
	}
}

func stepFunSizeFromRatio(ratio string) string {
	switch normalizeBusinessRatio(ratio) {
	case "1:1":
		return "1024x1024"
	case "3:4", "4:5":
		return "896x1184"
	case "9:16":
		return "768x1360"
	case "16:9":
		return "1360x768"
	default:
		return ""
	}
}

func openAIImageQualityFromBusiness(quality string) string {
	switch normalizeImageQuality(quality) {
	case "draft", "low", "speed":
		return "low"
	case "standard", "medium", "normal":
		return "medium"
	case "hd", "high", "premium":
		return "high"
	case "auto":
		return "auto"
	default:
		return ""
	}
}

func openAIImageQualityFromExtra(extra map[string]any) string {
	if value := extraString(extra, "imageQuality"); value != "" {
		return value
	}
	value := extraString(extra, "quality")
	if oneOf(value, "low", "medium", "high", "auto") {
		return value
	}
	return openAIImageQualityFromBusiness(value)
}

func genericImageQualityFromBusiness(quality string) string {
	switch normalizeImageQuality(quality) {
	case "draft", "low", "speed":
		return "low"
	case "standard", "medium", "normal":
		return "medium"
	case "hd", "high", "premium":
		return "high"
	case "auto":
		return "auto"
	default:
		return ""
	}
}

func genericImageQualityFromExtra(extra map[string]any) string {
	if value := extraString(extra, "imageQuality"); value != "" {
		return value
	}
	value := extraString(extra, "quality")
	if oneOf(value, "low", "medium", "high", "auto", "standard", "hd") {
		return value
	}
	return genericImageQualityFromBusiness(value)
}

func xAIResolutionFromBusiness(quality string) string {
	switch normalizeImageQuality(quality) {
	case "hd", "high", "premium":
		return "2k"
	default:
		return ""
	}
}

func normalizeBusinessRatio(ratio string) string {
	ratio = strings.TrimSpace(ratio)
	ratio = strings.ReplaceAll(ratio, "：", ":")
	ratio = strings.ReplaceAll(ratio, " ", "")
	return ratio
}

func normalizeImageQuality(quality string) string {
	return strings.ToLower(strings.TrimSpace(quality))
}

func validateOpenAIGPTImage2Size(size string) error {
	size = strings.TrimSpace(size)
	if size == "auto" {
		return nil
	}
	parts := strings.Split(size, "x")
	if len(parts) != 2 {
		return fmt.Errorf("gpt-image-2 size格式无效: %s", size)
	}
	width, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("gpt-image-2 size格式无效: %s", size)
	}
	height, err := strconv.Atoi(parts[1])
	if err != nil {
		return fmt.Errorf("gpt-image-2 size格式无效: %s", size)
	}
	if width <= 0 || height <= 0 || width > 3840 || height > 3840 {
		return fmt.Errorf("gpt-image-2 size超出范围: %s", size)
	}
	if width%16 != 0 || height%16 != 0 {
		return fmt.Errorf("gpt-image-2 size宽高必须是16的倍数: %s", size)
	}
	longSide, shortSide := width, height
	if shortSide > longSide {
		longSide, shortSide = shortSide, longSide
	}
	if shortSide == 0 || float64(longSide)/float64(shortSide) > 3 {
		return fmt.Errorf("gpt-image-2 size长短边比例不能超过3:1: %s", size)
	}
	pixels := width * height
	if pixels < 655360 || pixels > 8294400 {
		return fmt.Errorf("gpt-image-2 size总像素必须在655360到8294400之间: %s", size)
	}
	return nil
}

func oneOf(value string, values ...string) bool {
	value = strings.TrimSpace(value)
	for _, item := range values {
		if value == item {
			return true
		}
	}
	return false
}

func normalizeStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "success", "succeeded", "completed", "complete", "done", "paid":
		return "succeeded"
	case "fail", "failed", "failure", "error", "canceled", "cancelled":
		return "failed"
	case "pending", "processing", "running", "queued", "submitted", "in_progress":
		return "processing"
	default:
		return ""
	}
}

func encodeSyncTask(result TaskResult) (string, error) {
	raw, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	return httpSyncTaskPrefix + base64.RawURLEncoding.EncodeToString(raw), nil
}

func decodeSyncTask(providerTaskID string) (TaskResult, error) {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(providerTaskID, httpSyncTaskPrefix))
	if err != nil {
		return TaskResult{}, err
	}
	var result TaskResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return TaskResult{}, err
	}
	return result, nil
}

func looksLikeURL(value string) bool {
	return strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://")
}

func isMockConfig(cfg model.AIProvider) bool {
	return strings.TrimSpace(cfg.ChannelType) == model.ChannelMock ||
		strings.EqualFold(strings.TrimSpace(cfg.BaseURL), "https://mock.local") ||
		strings.EqualFold(strings.TrimSpace(cfg.BaseURL), "mock")
}

func secretFromRef(ref string) string {
	ref = strings.TrimSpace(ref)
	ref = strings.TrimPrefix(ref, "env:")
	if ref == "" {
		return ""
	}
	return strings.TrimSpace(os.Getenv(ref))
}
