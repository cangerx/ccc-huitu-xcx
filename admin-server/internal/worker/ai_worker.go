package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/provider"
	"ai-xcx-admin/internal/service"
)

// TypeAIGenerate asynq 任务类型名
const TypeAIGenerate = "ai:generate"

// AIGeneratePayload 入队的任务载荷，只带 taskID，详情从 DB 读，避免载荷过大或不一致
type AIGeneratePayload struct {
	TaskID uint `json:"taskId"`
}

// NewAIGenerateTask 构造一个 asynq 任务
func NewAIGenerateTask(taskID uint) (*asynq.Task, error) {
	payload, err := json.Marshal(AIGeneratePayload{TaskID: taskID})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeAIGenerate, payload), nil
}

// AIGenerateHandler 消费 AI 生成任务：路由选 Provider → Submit → 轮询结果 → 更新状态/退款/记日志
type AIGenerateHandler struct {
	db          *gorm.DB
	router      providerCandidateRouter
	taskSvc     *service.AITaskService
	providerSvc *service.AIProviderService
	assetSvc    *service.AssetService
	resultStore *service.GeneratedAssetStorage
	pollGap     time.Duration
	pollMax     time.Duration
	retryDone   func(context.Context) bool
}

type providerCandidateRouter interface {
	Candidates(capability string) ([]provider.Candidate, error)
}

type providerRunResult struct {
	ResultURL       string
	ResultURLs      []string
	ProviderTaskIDs []string
}

type providerCallContext struct {
	CallType   string
	SuiteIndex int
	SuiteTotal int
	SuiteKey   string
	SuiteLabel string
}

type suiteManifestFailure struct {
	Index   int    `json:"index"`
	Key     string `json:"key,omitempty"`
	Label   string `json:"label,omitempty"`
	Message string `json:"message,omitempty"`
}

type suiteGenerationPlan struct {
	Index  int
	Key    string
	Label  string
	Role   string
	Desc   string
	Prompt string
}

func NewAIGenerateHandler(db *gorm.DB, router providerCandidateRouter, taskSvc *service.AITaskService, providerSvc ...*service.AIProviderService) *AIGenerateHandler {
	var aiProviderSvc *service.AIProviderService
	if len(providerSvc) > 0 {
		aiProviderSvc = providerSvc[0]
	}
	if aiProviderSvc == nil {
		aiProviderSvc = service.NewAIProviderService(db, nil)
	}
	return &AIGenerateHandler{
		db:          db,
		router:      router,
		taskSvc:     taskSvc,
		providerSvc: aiProviderSvc,
		assetSvc:    service.NewAssetService(db),
		pollGap:     1 * time.Second,
		pollMax:     60 * time.Second,
		retryDone:   retryExhausted,
	}
}

func (h *AIGenerateHandler) SetGeneratedAssetStorage(store *service.GeneratedAssetStorage) {
	h.resultStore = store
}

func (h *AIGenerateHandler) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var payload AIGeneratePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return err // 载荷损坏，不重试
	}

	task, err := h.taskSvc.Get(payload.TaskID)
	if err != nil {
		return err
	}
	if task.Status != model.TaskStatusPending {
		return nil // 已被处理过，幂等跳过
	}

	candidates, err := h.router.Candidates(task.TaskType)
	if err != nil {
		if errors.Is(err, provider.ErrProvidersRateLimited) {
			if h.retryDone != nil && h.retryDone(ctx) {
				_ = h.taskSvc.MarkFailedAndRefund(task.ID, "AI渠道仍在限流中，请稍后重试")
				return nil
			}
			return err
		}
		_ = h.taskSvc.MarkFailedAndRefund(task.ID, "无可用渠道: "+err.Error())
		return nil
	}

	var params map[string]any
	json.Unmarshal([]byte(task.InputParams), &params)
	prompt, _ := params["prompt"].(string)
	assets := h.loadTaskProviderAssets(task)

	// 按成本优先顺序依次尝试候选渠道，失败自动转移到下一个
	var lastErr string
	for _, cand := range candidates {
		ok, errMsg := h.tryProvider(ctx, task, cand, provider.TaskParams{
			TaskType: task.TaskType,
			Prompt:   prompt,
			Extra:    params,
			Assets:   assets,
		})
		if ok {
			return nil
		}
		lastErr = firstNonEmptyAIWorker(errMsg, "所有候选渠道均失败")
	}

	_ = h.taskSvc.MarkFailedAndRefund(task.ID, lastErr)
	return nil
}

func (h *AIGenerateHandler) loadTaskProviderAssets(task *model.AITask) []provider.TaskAsset {
	var ids []uint
	_ = json.Unmarshal([]byte(task.InputAssets), &ids)
	if len(ids) == 0 {
		return nil
	}
	var records []model.UserAsset
	if err := h.db.Where("user_id = ? AND id IN ? AND deleted_at IS NULL", task.UserID, ids).Find(&records).Error; err != nil {
		return nil
	}
	result := make([]provider.TaskAsset, 0, len(records))
	for _, asset := range records {
		result = append(result, provider.TaskAsset{
			ID:        asset.ID,
			AssetType: asset.AssetType,
			URL:       asset.URL,
			Title:     asset.Title,
		})
	}
	return result
}

func retryExhausted(ctx context.Context) bool {
	retried, retryOK := asynq.GetRetryCount(ctx)
	maxRetry, maxOK := asynq.GetMaxRetry(ctx)
	return retryOK && maxOK && retried >= maxRetry
}

// tryProvider 尝试单个渠道，成功返回 true。会写 provider_call_logs。
func (h *AIGenerateHandler) tryProvider(ctx context.Context, task *model.AITask, cand provider.Candidate, params provider.TaskParams) (bool, string) {
	start := time.Now()

	if err := h.taskSvc.MarkProcessing(task.ID, cand.Config.ID); err != nil {
		h.logCall(task, cand.Config, service.ProviderCallLogInput{
			CallType:      model.ProviderCallTypeTaskSummary,
			ActualCost:    0,
			PointsCharged: task.CostPoints,
			LatencyMS:     time.Since(start).Milliseconds(),
			Success:       false,
			ErrorCode:     "state_error",
			ErrorMessage:  err.Error(),
		})
		return false, err.Error()
	}

	runResult, err := h.runProviderForTask(ctx, task, cand.Config, cand.Provider, params)
	if err != nil {
		h.logCall(task, cand.Config, service.ProviderCallLogInput{
			CallType:      model.ProviderCallTypeTaskSummary,
			ActualCost:    0,
			PointsCharged: task.CostPoints,
			LatencyMS:     time.Since(start).Milliseconds(),
			Success:       false,
			ErrorCode:     "provider_error",
			ErrorMessage:  err.Error(),
		})
		return false, err.Error()
	}
	_ = h.taskSvc.MarkProviderTask(task.ID, providerTaskIDSummary(runResult.ProviderTaskIDs))

	resultURL := runResult.ResultURL
	resultURLs := compactAIWorkerResultURLs(runResult.ResultURLs)
	if h.shouldUseMultiResult(task, resultURLs) {
		storedURLs, err := h.storeGeneratedResults(task, resultURLs)
		if err != nil {
			h.logCall(task, cand.Config, service.ProviderCallLogInput{
				CallType:      model.ProviderCallTypeTaskSummary,
				ActualCost:    0,
				PointsCharged: task.CostPoints,
				LatencyMS:     time.Since(start).Milliseconds(),
				Success:       false,
				ErrorCode:     "result_store_error",
				ErrorMessage:  err.Error(),
			})
			return false, err.Error()
		}
		resultURLs = storedURLs
		if len(resultURLs) > 0 {
			resultURL = h.buildSuiteManifest(task, resultURLs)
		}
	} else {
		resultURLs = nil
		if resultURL == "" && len(runResult.ResultURLs) > 0 {
			resultURL = strings.TrimSpace(runResult.ResultURLs[0])
		}
		storedURL, err := h.storeGeneratedResult(task, resultURL)
		if err != nil {
			h.logCall(task, cand.Config, service.ProviderCallLogInput{
				CallType:      model.ProviderCallTypeTaskSummary,
				ActualCost:    0,
				PointsCharged: task.CostPoints,
				LatencyMS:     time.Since(start).Milliseconds(),
				Success:       false,
				ErrorCode:     "result_store_error",
				ErrorMessage:  err.Error(),
			})
			return false, err.Error()
		}
		resultURL = storedURL
	}
	if err := h.taskSvc.MarkSucceeded(task.ID, resultURL, nil); err != nil {
		h.logCall(task, cand.Config, service.ProviderCallLogInput{
			CallType:      model.ProviderCallTypeTaskSummary,
			ActualCost:    0,
			PointsCharged: task.CostPoints,
			LatencyMS:     time.Since(start).Milliseconds(),
			Success:       false,
			ErrorCode:     "state_error",
			ErrorMessage:  err.Error(),
		})
		return false, err.Error()
	}
	assetTask := *task
	assetTask.Status = model.TaskStatusSucceeded
	assetTask.ResultURL = resultURL
	assetTask.ProviderID = cand.Config.ID
	assetIDs, err := h.createOutputAssets(assetTask, resultURLs)
	if err != nil {
		h.db.Model(&model.AITask{}).Where("id = ?", task.ID).Update("error_msg", "作品保存失败: "+err.Error())
	} else if len(assetIDs) > 0 {
		_ = h.taskSvc.MarkOutputAssets(task.ID, assetIDs)
	}
	if err := h.finalizeSuiteItemRetry(task, resultURL); err != nil {
		h.db.Model(&model.AITask{}).Where("id = ?", task.ID).Update("error_msg", "父套图回写失败: "+err.Error())
		_ = h.taskSvc.RecordEvent(task.ID, "suite_item_retry_finalize_failed", "父套图回写失败", map[string]any{"error": err.Error()})
	}
	h.logCall(task, cand.Config, service.ProviderCallLogInput{
		CallType:       model.ProviderCallTypeTaskSummary,
		ProviderTaskID: providerTaskIDSummary(runResult.ProviderTaskIDs),
		ActualCost:     0,
		PointsCharged:  task.CostPoints,
		LatencyMS:      time.Since(start).Milliseconds(),
		Success:        true,
	})
	return true, ""
}

func (h *AIGenerateHandler) runProviderForTask(ctx context.Context, task *model.AITask, cfg model.AIProvider, aiProvider provider.AIProvider, params provider.TaskParams) (providerRunResult, error) {
	if h.shouldOrchestrateSuite(task, params.Extra) {
		return h.runSuiteProvider(ctx, task, cfg, aiProvider, params)
	}
	return h.runProviderCall(ctx, task, cfg, aiProvider, params, providerCallContext{CallType: model.ProviderCallTypeTask})
}

func (h *AIGenerateHandler) runProviderCall(ctx context.Context, task *model.AITask, cfg model.AIProvider, aiProvider provider.AIProvider, params provider.TaskParams, callCtx providerCallContext) (providerRunResult, error) {
	start := time.Now()
	run, err := h.runProviderOnce(ctx, aiProvider, params)
	logInput := service.ProviderCallLogInput{
		CallType:      firstNonEmptyAIWorker(callCtx.CallType, model.ProviderCallTypeTask),
		ActualCost:    cfg.CostPerCall,
		PointsCharged: 0,
		LatencyMS:     time.Since(start).Milliseconds(),
		Success:       err == nil,
		SuiteIndex:    callCtx.SuiteIndex,
		SuiteTotal:    callCtx.SuiteTotal,
		SuiteKey:      callCtx.SuiteKey,
		SuiteLabel:    callCtx.SuiteLabel,
	}
	if err == nil {
		logInput.ProviderTaskID = providerTaskIDSummary(run.ProviderTaskIDs)
		logInput.ResultURL = firstNonEmptyAIWorker(run.ResultURL, firstAIWorkerString(run.ResultURLs))
	} else {
		logInput.ErrorCode, logInput.ErrorMessage = splitProviderRunError(err)
	}
	h.logCall(task, cfg, logInput)
	return run, err
}

func (h *AIGenerateHandler) runProviderOnce(ctx context.Context, aiProvider provider.AIProvider, params provider.TaskParams) (providerRunResult, error) {
	providerTaskID, err := aiProvider.Submit(ctx, params)
	if err != nil {
		return providerRunResult{}, fmt.Errorf("submit_error: %w", err)
	}
	deadline := time.Now().Add(h.pollMax)
	for {
		select {
		case <-ctx.Done():
			return providerRunResult{}, fmt.Errorf("context_canceled: %w", ctx.Err())
		default:
		}
		res, err := aiProvider.QueryResult(ctx, providerTaskID)
		if err != nil {
			return providerRunResult{}, fmt.Errorf("query_error: %w", err)
		}
		switch res.Status {
		case "processing":
			if !time.Now().Before(deadline) {
				return providerRunResult{}, errors.New("timeout: provider polling timeout")
			}
			select {
			case <-ctx.Done():
				return providerRunResult{}, fmt.Errorf("context_canceled: %w", ctx.Err())
			case <-time.After(h.pollGap):
			}
			continue
		case "succeeded":
			resultURL := strings.TrimSpace(res.ResultURL)
			resultURLs := compactAIWorkerResultURLs(res.ResultURLs)
			if res.Text != "" {
				resultURL = res.Text
				resultURLs = nil
			}
			if resultURL == "" && len(resultURLs) > 0 {
				resultURL = resultURLs[0]
			}
			return providerRunResult{
				ResultURL:       resultURL,
				ResultURLs:      resultURLs,
				ProviderTaskIDs: []string{providerTaskID},
			}, nil
		case "failed":
			msg := res.ErrorMsg
			if msg == "" {
				msg = "provider returned failed"
			}
			return providerRunResult{}, fmt.Errorf("%s: %s", firstNonEmptyAIWorker(res.ErrorCode, "provider_failed"), msg)
		default:
			if !time.Now().Before(deadline) {
				return providerRunResult{}, fmt.Errorf("unknown_status: %s", res.Status)
			}
			select {
			case <-ctx.Done():
				return providerRunResult{}, fmt.Errorf("context_canceled: %w", ctx.Err())
			case <-time.After(h.pollGap):
			}
		}
	}
}

func (h *AIGenerateHandler) shouldOrchestrateSuite(task *model.AITask, params map[string]any) bool {
	if strings.TrimSpace(task.ToolCode) != "commerce_set" || task.TaskType != model.TaskTypeImageGen {
		return false
	}
	return suiteExpectedCount(params) > 1
}

func (h *AIGenerateHandler) runSuiteProvider(ctx context.Context, task *model.AITask, cfg model.AIProvider, aiProvider provider.AIProvider, params provider.TaskParams) (providerRunResult, error) {
	plans := suiteGenerationPlans(params.Extra)
	if len(plans) == 0 {
		return h.runProviderCall(ctx, task, cfg, aiProvider, params, providerCallContext{CallType: model.ProviderCallTypeTask})
	}
	targetCount := len(plans)
	firstExtra := suiteCallExtra(params.Extra, plans[0], targetCount)
	firstParams := params
	firstParams.Extra = firstExtra
	firstParams.Prompt = suiteCallPrompt(params.Prompt, plans[0], targetCount)
	firstRun, err := h.runProviderCall(ctx, task, cfg, aiProvider, firstParams, suiteProviderCallContext(plans[0], targetCount))
	if err != nil {
		_ = h.writePartialSuiteManifest(task, nil, plans[0], err)
		return providerRunResult{}, err
	}
	outURLs := compactAIWorkerResultURLs(append(firstRun.ResultURLs, firstRun.ResultURL))
	providerTaskIDs := compactAIWorkerStrings(firstRun.ProviderTaskIDs)
	if len(outURLs) >= targetCount {
		return providerRunResult{ResultURL: outURLs[0], ResultURLs: outURLs[:targetCount], ProviderTaskIDs: providerTaskIDs}, nil
	}
	for _, plan := range plans[len(outURLs):] {
		callParams := params
		callParams.Extra = suiteCallExtra(params.Extra, plan, targetCount)
		callParams.Prompt = suiteCallPrompt(params.Prompt, plan, targetCount)
		run, err := h.runProviderCall(ctx, task, cfg, aiProvider, callParams, suiteProviderCallContext(plan, targetCount))
		if err != nil {
			_ = h.writePartialSuiteManifest(task, outURLs, plan, err)
			return providerRunResult{}, fmt.Errorf("suite item %d %s failed: %w", plan.Index, plan.Label, err)
		}
		providerTaskIDs = append(providerTaskIDs, run.ProviderTaskIDs...)
		nextURLs := compactAIWorkerResultURLs(append(run.ResultURLs, run.ResultURL))
		for _, url := range nextURLs {
			if len(outURLs) >= targetCount {
				break
			}
			outURLs = append(outURLs, url)
		}
	}
	outURLs = compactAIWorkerResultURLs(outURLs)
	if len(outURLs) < targetCount {
		return providerRunResult{}, fmt.Errorf("suite result count不足: got %d want %d", len(outURLs), targetCount)
	}
	return providerRunResult{ResultURL: outURLs[0], ResultURLs: outURLs[:targetCount], ProviderTaskIDs: compactAIWorkerStrings(providerTaskIDs)}, nil
}

func (h *AIGenerateHandler) writePartialSuiteManifest(task *model.AITask, resultURLs []string, failedPlan suiteGenerationPlan, cause error) error {
	var params map[string]any
	_ = json.Unmarshal([]byte(task.InputParams), &params)
	targetCount := suiteExpectedCount(params)
	if targetCount <= 0 {
		return nil
	}
	urls := make([]string, targetCount)
	copy(urls, resultURLs)
	manifest := h.buildSuiteManifest(task, urls, suiteManifestFailure{
		Index:   failedPlan.Index,
		Key:     failedPlan.Key,
		Label:   failedPlan.Label,
		Message: firstNonEmptyAIWorker(errorString(cause), "套图单张生成失败"),
	})
	return h.db.Model(&model.AITask{}).Where("id = ?", task.ID).Update("result_url", manifest).Error
}

func suiteProviderCallContext(plan suiteGenerationPlan, total int) providerCallContext {
	return providerCallContext{
		CallType:   model.ProviderCallTypeSuiteItem,
		SuiteIndex: plan.Index,
		SuiteTotal: total,
		SuiteKey:   plan.Key,
		SuiteLabel: plan.Label,
	}
}

func suiteExpectedCount(params map[string]any) int {
	if count := intFromTaskParam(params, "outputCount"); count > 0 {
		return count
	}
	return len(structureLabels(params))
}

func suiteGenerationPlans(params map[string]any) []suiteGenerationPlan {
	items, ok := params["structure"].([]any)
	if !ok {
		return nil
	}
	plans := make([]suiteGenerationPlan, 0, suiteExpectedCount(params))
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		count := intFromTaskParam(item, "count")
		for i := 0; i < count; i++ {
			plans = append(plans, suiteGenerationPlan{
				Index:  len(plans) + 1,
				Key:    stringFromTaskParam(item, "key"),
				Label:  stringFromTaskParam(item, "label"),
				Role:   firstNonEmptyAIWorker(stringFromTaskParam(item, "role"), stringFromTaskParam(item, "key")),
				Desc:   stringFromTaskParam(item, "desc"),
				Prompt: stringFromTaskParam(item, "prompt"),
			})
		}
	}
	return plans
}

func suiteCallPrompt(basePrompt string, plan suiteGenerationPlan, total int) string {
	parts := []string{
		basePrompt,
		fmt.Sprintf("本次只生成套图第%d/%d张。", plan.Index, total),
		fmt.Sprintf("图片类型：%s。", firstNonEmptyAIWorker(plan.Label, "套图")),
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

func suiteCallExtra(base map[string]any, plan suiteGenerationPlan, total int) map[string]any {
	extra := make(map[string]any, len(base)+8)
	for key, value := range base {
		extra[key] = value
	}
	extra["suiteOrchestrated"] = true
	extra["suiteIndex"] = plan.Index
	extra["suiteTotal"] = total
	extra["suiteKey"] = plan.Key
	extra["suiteLabel"] = plan.Label
	extra["suiteRole"] = plan.Role
	extra["suitePrompt"] = plan.Prompt
	extra["outputCount"] = 1
	extra["imageCount"] = 1
	extra["n"] = 1
	extra["count"] = 1
	return extra
}

func (h *AIGenerateHandler) storeGeneratedResult(task *model.AITask, resultURL string) (string, error) {
	if h.resultStore == nil || !strings.HasPrefix(strings.TrimSpace(resultURL), "data:") {
		return resultURL, nil
	}
	return h.resultStore.StoreDataURL(task.UserID, resultURL)
}

func (h *AIGenerateHandler) shouldUseMultiResult(task *model.AITask, resultURLs []string) bool {
	if len(resultURLs) == 0 {
		return false
	}
	switch strings.TrimSpace(task.ToolCode) {
	case "commerce_set", "detail_a_plus":
		return true
	default:
		return len(resultURLs) > 1
	}
}

func (h *AIGenerateHandler) storeGeneratedResults(task *model.AITask, resultURLs []string) ([]string, error) {
	if len(resultURLs) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(resultURLs))
	seen := make(map[string]struct{}, len(resultURLs))
	for _, raw := range resultURLs {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		stored, err := h.storeGeneratedResult(task, raw)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[stored]; ok {
			continue
		}
		seen[stored] = struct{}{}
		out = append(out, stored)
	}
	return out, nil
}

func compactAIWorkerResultURLs(values []string) []string {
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

func compactAIWorkerStrings(values []string) []string {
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

func firstAIWorkerString(values []string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

func providerTaskIDSummary(values []string) string {
	values = compactAIWorkerStrings(values)
	if len(values) == 0 {
		return ""
	}
	joined := strings.Join(values, ",")
	if len(joined) <= 128 {
		return joined
	}
	first := values[0]
	if len(first) > 96 {
		first = first[:96]
	}
	return fmt.Sprintf("%s,+%d", first, len(values)-1)
}

func splitProviderRunError(err error) (string, string) {
	if err == nil {
		return "", ""
	}
	msg := strings.TrimSpace(err.Error())
	if msg == "" {
		return "provider_error", ""
	}
	parts := strings.SplitN(msg, ":", 2)
	code := strings.TrimSpace(parts[0])
	if code == "" || strings.Contains(code, " ") || len(code) > 64 {
		return "provider_error", msg
	}
	if len(parts) == 1 {
		return code, msg
	}
	detail := strings.TrimSpace(parts[1])
	if detail == "" {
		detail = msg
	}
	return code, detail
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return strings.TrimSpace(err.Error())
}

func (h *AIGenerateHandler) createOutputAssets(task model.AITask, resultURLs []string) ([]uint, error) {
	if len(resultURLs) == 0 {
		asset, err := h.assetSvc.CreateFromAITask(task)
		if err != nil || asset == nil {
			return nil, err
		}
		return []uint{asset.ID}, nil
	}
	ids := make([]uint, 0, len(resultURLs))
	for index, url := range resultURLs {
		url = strings.TrimSpace(url)
		if url == "" {
			continue
		}
		asset, err := h.createMultiOutputAsset(task, url, index)
		if err != nil {
			return ids, err
		}
		ids = append(ids, asset.ID)
	}
	return ids, nil
}

func (h *AIGenerateHandler) createMultiOutputAsset(task model.AITask, url string, index int) (*model.UserAsset, error) {
	var params map[string]any
	_ = json.Unmarshal([]byte(task.InputParams), &params)
	sourceType := model.AssetSourceAITask
	sourceID := task.ID
	if index > 0 {
		sourceType = model.AssetSourceAITaskSuite
		sourceID = task.ID*1000 + uint(index+1)
	}
	title := fmt.Sprintf("AI套图-%s-%d", suiteItemLabel(params, index), index+1)
	if strings.TrimSpace(task.ToolCode) == "commerce_set" {
		title = fmt.Sprintf("电商套图-%s-%d", suiteItemLabel(params, index), index+1)
	} else if strings.TrimSpace(task.ToolCode) == "detail_a_plus" {
		title = fmt.Sprintf("A+套图-%s-%d", suiteItemLabel(params, index), index+1)
	}
	metadata, _ := json.Marshal(map[string]any{
		"taskId":     task.ID,
		"taskType":   task.TaskType,
		"toolCode":   task.ToolCode,
		"input":      task.InputParams,
		"providerId": task.ProviderID,
		"suiteIndex": index + 1,
		"suiteLabel": suiteItemLabel(params, index),
	})
	asset := model.UserAsset{
		UserID:      task.UserID,
		AssetType:   model.AssetTypeImage,
		SourceType:  sourceType,
		SourceID:    sourceID,
		Title:       title,
		URL:         url,
		ThumbURL:    url,
		Metadata:    string(metadata),
		Visibility:  model.AssetVisibilityPrivate,
		AuditStatus: model.AssetAuditPending,
	}
	if err := h.db.Clauses(clause.OnConflict{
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
	if err := h.db.Where("source_type = ? AND source_id = ?", sourceType, sourceID).First(&saved).Error; err != nil {
		return nil, err
	}
	return &saved, nil
}

func (h *AIGenerateHandler) buildSuiteManifest(task *model.AITask, resultURLs []string, failures ...suiteManifestFailure) string {
	var params map[string]any
	_ = json.Unmarshal([]byte(task.InputParams), &params)
	kind := "image_set"
	if strings.TrimSpace(task.ToolCode) == "commerce_set" {
		kind = "commerce_suite"
	} else if strings.TrimSpace(task.ToolCode) == "detail_a_plus" {
		kind = "aplus_suite"
	}
	items := make([]map[string]any, 0, len(resultURLs))
	for index, url := range resultURLs {
		items = append(items, map[string]any{
			"index": index + 1,
			"label": suiteItemLabel(params, index),
			"url":   url,
		})
	}
	payload := map[string]any{
		"kind":      kind,
		"toolCode":  task.ToolCode,
		"ratio":     firstNonEmptyAIWorker(stringFromTaskParam(params, "ratio"), "1:1"),
		"generated": len(items),
		"items":     items,
	}
	if len(failures) > 0 && failures[0].Index > 0 {
		payload["status"] = "partial_failed"
		payload["failedItem"] = failures[0]
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return resultURLs[0]
	}
	return string(raw)
}

func (h *AIGenerateHandler) finalizeSuiteItemRetry(task *model.AITask, resultURL string) error {
	var params map[string]any
	_ = json.Unmarshal([]byte(task.InputParams), &params)
	parentID := uintFromTaskParam(params, "retryParentTaskId")
	suiteIndex := intFromTaskParam(params, "retrySuiteIndex")
	if parentID == 0 || suiteIndex <= 0 || strings.TrimSpace(resultURL) == "" {
		return nil
	}
	var parent model.AITask
	if err := h.db.First(&parent, parentID).Error; err != nil {
		return err
	}
	if parent.UserID != task.UserID || strings.TrimSpace(parent.ToolCode) != "commerce_set" {
		return fmt.Errorf("父套图任务不匹配")
	}
	parentParams := make(map[string]any)
	_ = json.Unmarshal([]byte(parent.InputParams), &parentParams)
	targetCount := suiteExpectedCount(parentParams)
	if targetCount <= 0 || suiteIndex > targetCount {
		return fmt.Errorf("套图序号超出范围")
	}
	resultURLs := h.suiteResultURLsFromParent(parent, targetCount)
	if len(resultURLs) < targetCount {
		padded := make([]string, targetCount)
		copy(padded, resultURLs)
		resultURLs = padded
	}
	resultURLs[suiteIndex-1] = strings.TrimSpace(resultURL)
	if !allAIWorkerStringsPresent(resultURLs) {
		manifest := h.buildSuiteManifest(&parent, resultURLs)
		if err := h.db.Model(&model.AITask{}).Where("id = ?", parent.ID).Updates(map[string]any{
			"result_url": manifest,
			"error_msg":  fmt.Sprintf("套图第%d张已重试，仍有图片未完成", suiteIndex),
		}).Error; err != nil {
			return err
		}
		return h.taskSvc.RecordEvent(parent.ID, "suite_item_retry_partial", "套图单张重试已回写，整套仍未完成", map[string]any{
			"retryTaskId": task.ID,
			"suiteIndex":  suiteIndex,
			"resultUrl":   resultURL,
		})
	}
	manifest := h.buildSuiteManifest(&parent, resultURLs)
	now := time.Now()
	if err := h.db.Model(&model.AITask{}).Where("id = ?", parent.ID).Updates(map[string]any{
		"status":      model.TaskStatusSucceeded,
		"result_url":  manifest,
		"error_msg":   "",
		"progress":    100,
		"finished_at": &now,
	}).Error; err != nil {
		return err
	}
	parent.Status = model.TaskStatusSucceeded
	parent.ResultURL = manifest
	parent.ProviderID = task.ProviderID
	assetIDs, err := h.createOutputAssets(parent, resultURLs)
	if err != nil {
		return err
	}
	if len(assetIDs) > 0 {
		outputAssetsJSON, _ := json.Marshal(assetIDs)
		if err := h.db.Model(&model.AITask{}).Where("id = ?", parent.ID).Update("output_assets", string(outputAssetsJSON)).Error; err != nil {
			return err
		}
	}
	return h.taskSvc.RecordEvent(parent.ID, "suite_item_retry_succeeded", "套图单张重试已完成并恢复整套结果", map[string]any{
		"retryTaskId": task.ID,
		"suiteIndex":  suiteIndex,
		"resultUrl":   resultURL,
	})
}

func (h *AIGenerateHandler) suiteResultURLsFromParent(parent model.AITask, targetCount int) []string {
	resultURLs := suiteManifestURLs(parent.ResultURL, targetCount)
	var logs []model.ProviderCallLog
	if err := h.db.Where(
		"task_id = ? AND call_type = ? AND success = ? AND suite_index > 0 AND result_url <> ''",
		parent.ID,
		model.ProviderCallTypeSuiteItem,
		true,
	).Order("id asc").Find(&logs).Error; err == nil {
		if len(resultURLs) < targetCount {
			padded := make([]string, targetCount)
			copy(padded, resultURLs)
			resultURLs = padded
		}
		for _, log := range logs {
			if log.SuiteIndex <= 0 || log.SuiteIndex > targetCount {
				continue
			}
			resultURLs[log.SuiteIndex-1] = strings.TrimSpace(log.ResultURL)
		}
	}
	return resultURLs
}

func suiteManifestURLs(raw string, targetCount int) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || !strings.HasPrefix(raw, "{") {
		if targetCount > 0 {
			return make([]string, targetCount)
		}
		return nil
	}
	var manifest struct {
		Items []struct {
			Index int    `json:"index"`
			URL   string `json:"url"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(raw), &manifest); err != nil {
		if targetCount > 0 {
			return make([]string, targetCount)
		}
		return nil
	}
	size := targetCount
	if size < len(manifest.Items) {
		size = len(manifest.Items)
	}
	out := make([]string, size)
	for idx, item := range manifest.Items {
		pos := item.Index - 1
		if pos < 0 {
			pos = idx
		}
		if pos >= 0 && pos < len(out) {
			out[pos] = strings.TrimSpace(item.URL)
		}
	}
	return out
}

func allAIWorkerStringsPresent(values []string) bool {
	if len(values) == 0 {
		return false
	}
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}
	return true
}

func suiteItemLabel(params map[string]any, index int) string {
	labels := structureLabels(params)
	if index < len(labels) && strings.TrimSpace(labels[index]) != "" {
		return labels[index]
	}
	return fmt.Sprintf("套图%d", index+1)
}

func structureLabels(params map[string]any) []string {
	var labels []string
	items, ok := params["structure"].([]any)
	if !ok {
		return labels
	}
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		label := stringFromTaskParam(item, "label")
		count := intFromTaskParam(item, "count")
		for i := 0; i < count; i++ {
			labels = append(labels, label)
		}
	}
	return labels
}

func stringFromTaskParam(params map[string]any, key string) string {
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

func intFromTaskParam(params map[string]any, key string) int {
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

func uintFromTaskParam(params map[string]any, key string) uint {
	switch value := params[key].(type) {
	case float64:
		if value <= 0 {
			return 0
		}
		return uint(value)
	case int:
		if value <= 0 {
			return 0
		}
		return uint(value)
	case uint:
		return value
	default:
		return 0
	}
}

func firstNonEmptyAIWorker(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func (h *AIGenerateHandler) logCall(task *model.AITask, cfg model.AIProvider, in service.ProviderCallLogInput) {
	in.TaskID = task.ID
	in.ProviderID = cfg.ID
	in.ChannelType = cfg.ChannelType
	_ = h.providerSvc.RecordCall(in)
}
