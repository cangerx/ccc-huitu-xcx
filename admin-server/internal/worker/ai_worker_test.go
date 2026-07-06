package worker

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hibiken/asynq"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/provider"
	"ai-xcx-admin/internal/service"
)

func TestAIGenerateProcessTaskRetriesWhenProvidersRateLimited(t *testing.T) {
	db := aiWorkerTestDB(t)
	task := seedPendingAITask(t, db)
	handler := NewAIGenerateHandler(db, rateLimitedRouter{}, service.NewAITaskService(db), service.NewAIProviderService(db, nil))
	handler.retryDone = func(context.Context) bool { return false }
	asynqTask := aiWorkerAsynqTask(t, task.ID)

	err := handler.ProcessTask(context.Background(), asynqTask)
	if !errors.Is(err, provider.ErrProvidersRateLimited) {
		t.Fatalf("ProcessTask() expected rate limited retry error, got %v", err)
	}
	var saved model.AITask
	if err := db.First(&saved, task.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Status != model.TaskStatusPending || saved.CostPoints != task.CostPoints {
		t.Fatalf("rate limited task should remain pending and charged, got status=%s cost=%d", saved.Status, saved.CostPoints)
	}
}

func TestAIGenerateProcessTaskFailsAndRefundsAfterRateLimitRetriesExhausted(t *testing.T) {
	db := aiWorkerTestDB(t)
	task := seedPendingAITask(t, db)
	handler := NewAIGenerateHandler(db, rateLimitedRouter{}, service.NewAITaskService(db), service.NewAIProviderService(db, nil))
	handler.retryDone = func(context.Context) bool { return true }
	asynqTask := aiWorkerAsynqTask(t, task.ID)

	if err := handler.ProcessTask(context.Background(), asynqTask); err != nil {
		t.Fatalf("ProcessTask() error = %v", err)
	}
	var saved model.AITask
	if err := db.First(&saved, task.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Status != model.TaskStatusFailed || saved.CostPoints != 0 || saved.RefundStatus != model.TaskRefundRefunded {
		t.Fatalf("exhausted rate limited task should be failed and refunded, got %+v", saved)
	}
}

func TestAIGenerateProcessTaskPassesInputAssetsToProvider(t *testing.T) {
	db := aiWorkerTestDB(t)
	task := seedPendingAITask(t, db)
	task.TaskType = model.TaskTypeImageGen
	task.InputAssets = `[10]`
	if err := db.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserAsset{
		ID:          10,
		UserID:      task.UserID,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceUpload,
		SourceID:    10,
		Title:       "source.png",
		URL:         "https://cdn.example.com/source.png",
		Visibility:  model.AssetVisibilityPrivate,
		AuditStatus: model.AssetAuditApproved,
	}).Error; err != nil {
		t.Fatal(err)
	}
	fake := &captureAssetsProvider{}
	handler := NewAIGenerateHandler(db, singleProviderRouter{provider: fake}, service.NewAITaskService(db), service.NewAIProviderService(db, nil))
	handler.pollGap = 0

	if err := handler.ProcessTask(context.Background(), aiWorkerAsynqTask(t, task.ID)); err != nil {
		t.Fatalf("ProcessTask() error = %v", err)
	}
	if len(fake.assets) != 1 || fake.assets[0].URL != "https://cdn.example.com/source.png" {
		t.Fatalf("provider assets = %+v", fake.assets)
	}
}

func TestAIGenerateProcessTaskStoresBase64ImageResult(t *testing.T) {
	db := aiWorkerTestDB(t)
	task := seedPendingAITask(t, db)
	task.TaskType = model.TaskTypeImageGen
	if err := db.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	fake := &base64ImageProvider{}
	handler := NewAIGenerateHandler(db, singleProviderRouter{provider: fake}, service.NewAITaskService(db), service.NewAIProviderService(db, nil))
	handler.pollGap = 0
	handler.SetGeneratedAssetStorage(service.NewGeneratedAssetStorage(config.StorageConfig{
		Driver:            "local",
		LocalDir:          tmp,
		MaxImageSizeBytes: 1024,
	}, nil))

	if err := handler.ProcessTask(context.Background(), aiWorkerAsynqTask(t, task.ID)); err != nil {
		t.Fatalf("ProcessTask() error = %v", err)
	}

	var saved model.AITask
	if err := db.First(&saved, task.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Status != model.TaskStatusSucceeded {
		t.Fatalf("task status = %s", saved.Status)
	}
	if strings.HasPrefix(saved.ResultURL, "data:") || !strings.HasPrefix(saved.ResultURL, "/uploads/1/ai/") || !strings.HasSuffix(saved.ResultURL, ".png") {
		t.Fatalf("task result_url = %q", saved.ResultURL)
	}
	path := filepath.Join(tmp, filepath.FromSlash(strings.TrimPrefix(saved.ResultURL, "/uploads/")))
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("stored generated image missing at %s: %v", path, err)
	}
	var asset model.UserAsset
	if err := db.Where("source_type = ? AND source_id = ?", model.AssetSourceAITask, task.ID).First(&asset).Error; err != nil {
		t.Fatal(err)
	}
	if asset.URL != saved.ResultURL || strings.HasPrefix(asset.URL, "data:") {
		t.Fatalf("asset url = %q, task result_url = %q", asset.URL, saved.ResultURL)
	}
}

func TestAIGenerateProcessTaskStoresCommerceSuiteManifestAndAssets(t *testing.T) {
	db := aiWorkerTestDB(t)
	task := seedPendingAITask(t, db)
	task.TaskType = model.TaskTypeImageGen
	task.ToolCode = "commerce_set"
	task.InputParams = `{"prompt":"商品套图","toolCode":"commerce_set","ratio":"4:5","structure":[{"key":"white","label":"白底图","count":1},{"key":"scene","label":"场景图","count":2}]}`
	if err := db.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	fake := &multiImageProvider{urls: []string{
		"https://cdn.example.com/suite-1.png",
		"https://cdn.example.com/suite-2.png",
		"https://cdn.example.com/suite-3.png",
	}}
	handler := NewAIGenerateHandler(db, singleProviderRouter{provider: fake}, service.NewAITaskService(db), service.NewAIProviderService(db, nil))
	handler.pollGap = 0

	if err := handler.ProcessTask(context.Background(), aiWorkerAsynqTask(t, task.ID)); err != nil {
		t.Fatalf("ProcessTask() error = %v", err)
	}

	var saved model.AITask
	if err := db.First(&saved, task.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Status != model.TaskStatusSucceeded {
		t.Fatalf("task status = %s", saved.Status)
	}
	var manifest struct {
		Kind      string `json:"kind"`
		ToolCode  string `json:"toolCode"`
		Ratio     string `json:"ratio"`
		Generated int    `json:"generated"`
		Items     []struct {
			Index int    `json:"index"`
			Label string `json:"label"`
			URL   string `json:"url"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(saved.ResultURL), &manifest); err != nil {
		t.Fatalf("result_url should be manifest JSON, got %q: %v", saved.ResultURL, err)
	}
	if manifest.Kind != "commerce_suite" || manifest.ToolCode != "commerce_set" || manifest.Ratio != "4:5" || manifest.Generated != 3 {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
	if len(manifest.Items) != 3 || manifest.Items[0].Label != "白底图" || manifest.Items[2].Label != "场景图" || manifest.Items[2].URL != fake.urls[2] {
		t.Fatalf("unexpected manifest items: %+v", manifest.Items)
	}

	var assetIDs []uint
	if err := json.Unmarshal([]byte(saved.OutputAssets), &assetIDs); err != nil {
		t.Fatalf("output_assets should be JSON ids, got %q: %v", saved.OutputAssets, err)
	}
	if len(assetIDs) != 3 {
		t.Fatalf("output asset ids = %+v", assetIDs)
	}
	var assets []model.UserAsset
	if err := db.Where("id IN ?", assetIDs).Order("id asc").Find(&assets).Error; err != nil {
		t.Fatal(err)
	}
	if len(assets) != 3 {
		t.Fatalf("assets count = %d, want 3", len(assets))
	}
	if assets[0].SourceType != model.AssetSourceAITask || assets[0].SourceID != task.ID {
		t.Fatalf("first suite asset source = %s/%d", assets[0].SourceType, assets[0].SourceID)
	}
	if assets[1].SourceType != model.AssetSourceAITaskSuite || assets[1].SourceID != task.ID*1000+2 {
		t.Fatalf("second suite asset source = %s/%d", assets[1].SourceType, assets[1].SourceID)
	}
	var metadata map[string]any
	if err := json.Unmarshal([]byte(assets[1].Metadata), &metadata); err != nil {
		t.Fatalf("asset metadata should be JSON: %v", err)
	}
	if metadata["taskId"] != float64(task.ID) || metadata["suiteIndex"] != float64(2) || metadata["suiteLabel"] != "场景图" {
		t.Fatalf("unexpected asset metadata: %+v", metadata)
	}
}

func TestAIGenerateProcessTaskOrchestratesCommerceSuiteSingleImageProvider(t *testing.T) {
	db := aiWorkerTestDB(t)
	task := seedPendingAITask(t, db)
	task.TaskType = model.TaskTypeImageGen
	task.ToolCode = "commerce_set"
	task.InputParams = `{"prompt":"生成商品套图","toolCode":"commerce_set","ratio":"1:1","outputCount":7,"structure":[{"key":"white","label":"白底图","count":1,"role":"hero","desc":"平台首图","prompt":"白底主图"},{"key":"scene","label":"场景图","count":2,"role":"scene","desc":"使用场景","prompt":"真实场景"},{"key":"selling","label":"卖点图","count":2,"role":"selling","desc":"核心卖点","prompt":"卖点突出"},{"key":"detail","label":"细节图","count":1,"role":"detail","desc":"材质细节","prompt":"细节特写"},{"key":"trust","label":"保障图","count":1,"role":"trust","desc":"规格保障","prompt":"规格包装"}]}`
	if err := db.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	fake := &singleImageSequenceProvider{}
	handler := NewAIGenerateHandler(db, singleProviderRouter{provider: fake}, service.NewAITaskService(db), service.NewAIProviderService(db, nil))
	handler.pollGap = 0

	if err := handler.ProcessTask(context.Background(), aiWorkerAsynqTask(t, task.ID)); err != nil {
		t.Fatalf("ProcessTask() error = %v", err)
	}

	if len(fake.prompts) != 7 {
		t.Fatalf("provider submit count = %d, want 7; prompts=%+v", len(fake.prompts), fake.prompts)
	}
	if !strings.Contains(fake.prompts[0], "本次只生成套图第1/7张") || !strings.Contains(fake.prompts[0], "图片类型：白底图") {
		t.Fatalf("first prompt missing suite context: %s", fake.prompts[0])
	}
	if !strings.Contains(fake.prompts[2], "图片类型：场景图") || !strings.Contains(fake.prompts[4], "图片类型：卖点图") {
		t.Fatalf("prompts missing structure labels: %+v", fake.prompts)
	}
	if len(fake.extras) != 7 || intFromTaskParam(fake.extras[0], "outputCount") != 1 || intFromTaskParam(fake.extras[0], "suiteIndex") != 1 {
		t.Fatalf("suite call extra not normalized: %+v", fake.extras)
	}

	var saved model.AITask
	if err := db.First(&saved, task.ID).Error; err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Kind      string `json:"kind"`
		Generated int    `json:"generated"`
		Items     []struct {
			Label string `json:"label"`
			URL   string `json:"url"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(saved.ResultURL), &manifest); err != nil {
		t.Fatalf("result_url should be suite manifest: %q err=%v", saved.ResultURL, err)
	}
	if manifest.Kind != "commerce_suite" || manifest.Generated != 7 || len(manifest.Items) != 7 {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
	if manifest.Items[0].URL != "https://cdn.example.com/single-01.png" || manifest.Items[6].Label != "保障图" {
		t.Fatalf("unexpected manifest items: %+v", manifest.Items)
	}
	var assetIDs []uint
	if err := json.Unmarshal([]byte(saved.OutputAssets), &assetIDs); err != nil {
		t.Fatalf("output_assets should be JSON ids, got %q: %v", saved.OutputAssets, err)
	}
	if len(assetIDs) != 7 {
		t.Fatalf("output asset ids = %+v", assetIDs)
	}
	var logs []model.ProviderCallLog
	if err := db.Where("task_id = ?", task.ID).Order("id asc").Find(&logs).Error; err != nil {
		t.Fatal(err)
	}
	if len(logs) != 8 {
		t.Fatalf("call logs count = %d, want 8: %+v", len(logs), logs)
	}
	for i := 0; i < 7; i++ {
		log := logs[i]
		if log.CallType != model.ProviderCallTypeSuiteItem || !log.Success || log.SuiteIndex != i+1 || log.SuiteTotal != 7 {
			t.Fatalf("suite item log[%d] unexpected: %+v", i, log)
		}
		if log.ProviderTaskID != fmt.Sprintf("single-image-task-%02d", i+1) {
			t.Fatalf("suite item log provider task id = %q", log.ProviderTaskID)
		}
	}
	if logs[2].SuiteLabel != "场景图" || logs[4].SuiteLabel != "卖点图" || logs[6].SuiteLabel != "保障图" {
		t.Fatalf("suite log labels unexpected: %+v", logs)
	}
	summary := logs[7]
	if summary.CallType != model.ProviderCallTypeTaskSummary || !summary.Success || summary.ActualCost != 0 || summary.PointsCharged != task.CostPoints {
		t.Fatalf("summary log unexpected: %+v", summary)
	}
}

func TestAIGenerateProcessTaskRecordsFailedCommerceSuiteItemLog(t *testing.T) {
	db := aiWorkerTestDB(t)
	task := seedPendingAITask(t, db)
	task.TaskType = model.TaskTypeImageGen
	task.ToolCode = "commerce_set"
	task.InputParams = `{"prompt":"生成商品套图","toolCode":"commerce_set","ratio":"1:1","outputCount":3,"structure":[{"key":"white","label":"白底图","count":1},{"key":"scene","label":"场景图","count":2}]}`
	if err := db.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	fake := &failingSuiteItemProvider{failIndex: 2}
	handler := NewAIGenerateHandler(db, singleProviderRouter{provider: fake}, service.NewAITaskService(db), service.NewAIProviderService(db, nil))
	handler.pollGap = 0

	if err := handler.ProcessTask(context.Background(), aiWorkerAsynqTask(t, task.ID)); err != nil {
		t.Fatalf("ProcessTask() error = %v", err)
	}

	var saved model.AITask
	if err := db.First(&saved, task.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Status != model.TaskStatusFailed || saved.RefundStatus != model.TaskRefundRefunded || saved.CostPoints != 0 {
		t.Fatalf("failed suite task should be refunded, got %+v", saved)
	}
	if !strings.Contains(saved.ErrorMsg, "suite item 2 场景图 failed") {
		t.Fatalf("task error missing suite context: %s", saved.ErrorMsg)
	}
	var logs []model.ProviderCallLog
	if err := db.Where("task_id = ?", task.ID).Order("id asc").Find(&logs).Error; err != nil {
		t.Fatal(err)
	}
	if len(logs) != 3 {
		t.Fatalf("call logs count = %d, want 3: %+v", len(logs), logs)
	}
	if logs[0].CallType != model.ProviderCallTypeSuiteItem || !logs[0].Success || logs[0].SuiteIndex != 1 {
		t.Fatalf("first suite log unexpected: %+v", logs[0])
	}
	if logs[1].CallType != model.ProviderCallTypeSuiteItem || logs[1].Success || logs[1].SuiteIndex != 2 || logs[1].SuiteLabel != "场景图" {
		t.Fatalf("failed suite log unexpected: %+v", logs[1])
	}
	if logs[1].ErrorCode != "quota_exceeded" || !strings.Contains(logs[1].ErrorMessage, "provider quota exhausted") {
		t.Fatalf("failed suite log error unexpected: %+v", logs[1])
	}
	if logs[2].CallType != model.ProviderCallTypeTaskSummary || logs[2].Success || logs[2].ErrorCode != "provider_error" {
		t.Fatalf("summary failure log unexpected: %+v", logs[2])
	}
}

func TestAIGenerateProcessTaskFinalizesCommerceSuiteItemRetry(t *testing.T) {
	db := aiWorkerTestDB(t)
	parent := seedPendingAITask(t, db)
	parent.TaskType = model.TaskTypeImageGen
	parent.ToolCode = "commerce_set"
	parent.Status = model.TaskStatusFailed
	parent.InputParams = `{"prompt":"生成商品套图","toolCode":"commerce_set","ratio":"1:1","outputCount":3,"structure":[{"key":"white","label":"白底图","count":1},{"key":"scene","label":"场景图","count":2}]}`
	parent.CostPoints = 0
	parent.RefundStatus = model.TaskRefundRefunded
	if err := db.Save(&parent).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.ProviderCallLog{
		{TaskID: parent.ID, ProviderID: 1, CallType: model.ProviderCallTypeSuiteItem, SuiteIndex: 1, SuiteTotal: 3, SuiteLabel: "白底图", ResultURL: "https://cdn.example.com/suite-1.png", Success: true},
		{TaskID: parent.ID, ProviderID: 1, CallType: model.ProviderCallTypeSuiteItem, SuiteIndex: 3, SuiteTotal: 3, SuiteLabel: "场景图", ResultURL: "https://cdn.example.com/suite-3.png", Success: true},
	}).Error; err != nil {
		t.Fatal(err)
	}
	child := model.AITask{
		UserID:       parent.UserID,
		TaskType:     model.TaskTypeImageGen,
		ToolCode:     "commerce_set",
		Status:       model.TaskStatusPending,
		InputParams:  fmt.Sprintf(`{"prompt":"重试第二张","toolCode":"commerce_set","ratio":"1:1","retryParentTaskId":%d,"retrySuiteIndex":2,"retrySuiteTotal":3,"suiteIndex":2,"suiteTotal":3,"suiteLabel":"场景图","outputCount":1,"structure":[{"key":"white","label":"白底图","count":1},{"key":"scene","label":"场景图","count":2}]}`, parent.ID),
		CostPoints:   0,
		RefundStatus: model.TaskRefundNone,
	}
	if err := db.Create(&child).Error; err != nil {
		t.Fatal(err)
	}
	fake := &fixedImageProvider{url: "https://cdn.example.com/suite-2-retry.png"}
	handler := NewAIGenerateHandler(db, singleProviderRouter{provider: fake}, service.NewAITaskService(db), service.NewAIProviderService(db, nil))
	handler.pollGap = 0

	if err := handler.ProcessTask(context.Background(), aiWorkerAsynqTask(t, child.ID)); err != nil {
		t.Fatalf("ProcessTask() error = %v", err)
	}

	var savedParent model.AITask
	if err := db.First(&savedParent, parent.ID).Error; err != nil {
		t.Fatal(err)
	}
	if savedParent.Status != model.TaskStatusSucceeded || savedParent.ErrorMsg != "" {
		t.Fatalf("parent should be restored to succeeded, got %+v", savedParent)
	}
	var manifest struct {
		Kind  string `json:"kind"`
		Items []struct {
			URL string `json:"url"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(savedParent.ResultURL), &manifest); err != nil {
		t.Fatalf("parent result manifest invalid: %v %s", err, savedParent.ResultURL)
	}
	if manifest.Kind != "commerce_suite" || len(manifest.Items) != 3 || manifest.Items[1].URL != fake.url {
		t.Fatalf("unexpected parent manifest: %+v", manifest)
	}
	var assetIDs []uint
	if err := json.Unmarshal([]byte(savedParent.OutputAssets), &assetIDs); err != nil {
		t.Fatalf("parent output assets invalid: %v %s", err, savedParent.OutputAssets)
	}
	if len(assetIDs) != 3 {
		t.Fatalf("parent output asset ids = %+v", assetIDs)
	}
	var event model.AITaskEvent
	if err := db.Where("task_id = ? AND event_type = ?", parent.ID, "suite_item_retry_succeeded").First(&event).Error; err != nil {
		t.Fatal(err)
	}
}

func aiWorkerTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.AITask{},
		&model.AITaskEvent{},
		&model.AIProvider{},
		&model.ProviderCallLog{},
		&model.UserPointsAccount{},
		&model.UserPointsLedger{},
		&model.User{},
		&model.UserAsset{},
		&model.UserFavorite{},
		&model.SystemSetting{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedPendingAITask(t *testing.T, db *gorm.DB) model.AITask {
	t.Helper()
	task := model.AITask{
		UserID:       1,
		TaskType:     model.TaskTypeTextGen,
		Status:       model.TaskStatusPending,
		InputParams:  `{"prompt":"hello"}`,
		CostPoints:   8,
		RefundStatus: model.TaskRefundNone,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	user := model.User{ID: 1, Username: "worker-test-user", Status: ptrStringAIWorkerTest("1")}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	account := model.UserPointsAccount{UserID: 1, Balance: 0}
	if err := db.Create(&account).Error; err != nil {
		t.Fatal(err)
	}
	return task
}

func aiWorkerAsynqTask(t *testing.T, taskID uint) *asynq.Task {
	t.Helper()
	task, err := NewAIGenerateTask(taskID)
	if err != nil {
		t.Fatal(err)
	}
	return task
}

type rateLimitedRouter struct{}

func (rateLimitedRouter) Candidates(string) ([]provider.Candidate, error) {
	return nil, provider.ErrProvidersRateLimited
}

func ptrStringAIWorkerTest(value string) *string {
	return &value
}

type singleProviderRouter struct {
	provider provider.AIProvider
}

func (r singleProviderRouter) Candidates(string) ([]provider.Candidate, error) {
	return []provider.Candidate{{
		Config:   model.AIProvider{ID: 1, Name: "fake", Capability: model.TaskTypeImageGen, ChannelType: model.ChannelRelay},
		Provider: r.provider,
	}}, nil
}

type captureAssetsProvider struct {
	assets []provider.TaskAsset
}

func (p *captureAssetsProvider) Name() string {
	return "capture"
}

func (p *captureAssetsProvider) Submit(_ context.Context, params provider.TaskParams) (string, error) {
	p.assets = params.Assets
	return "capture-task", nil
}

func (p *captureAssetsProvider) QueryResult(context.Context, string) (provider.TaskResult, error) {
	if len(p.assets) == 0 {
		return provider.TaskResult{}, fmt.Errorf("assets missing")
	}
	return provider.TaskResult{Status: "succeeded", ResultURL: "https://cdn.example.com/out.png"}, nil
}

type base64ImageProvider struct{}

func (p *base64ImageProvider) Name() string {
	return "base64-image"
}

func (p *base64ImageProvider) Submit(context.Context, provider.TaskParams) (string, error) {
	return "base64-task", nil
}

func (p *base64ImageProvider) QueryResult(context.Context, string) (provider.TaskResult, error) {
	return provider.TaskResult{Status: "succeeded", ResultURL: aiWorkerPNGDataURL()}, nil
}

type multiImageProvider struct {
	urls []string
}

func (p *multiImageProvider) Name() string {
	return "multi-image"
}

func (p *multiImageProvider) Submit(context.Context, provider.TaskParams) (string, error) {
	return "multi-image-task", nil
}

func (p *multiImageProvider) QueryResult(context.Context, string) (provider.TaskResult, error) {
	return provider.TaskResult{Status: "succeeded", ResultURL: p.urls[0], ResultURLs: p.urls}, nil
}

type singleImageSequenceProvider struct {
	prompts []string
	extras  []map[string]any
}

func (p *singleImageSequenceProvider) Name() string {
	return "single-image-sequence"
}

func (p *singleImageSequenceProvider) Submit(_ context.Context, params provider.TaskParams) (string, error) {
	p.prompts = append(p.prompts, params.Prompt)
	p.extras = append(p.extras, params.Extra)
	return fmt.Sprintf("single-image-task-%02d", len(p.prompts)), nil
}

func (p *singleImageSequenceProvider) QueryResult(_ context.Context, providerTaskID string) (provider.TaskResult, error) {
	index := len(p.prompts)
	if _, err := fmt.Sscanf(providerTaskID, "single-image-task-%02d", &index); err != nil {
		return provider.TaskResult{}, err
	}
	return provider.TaskResult{
		Status:    "succeeded",
		ResultURL: fmt.Sprintf("https://cdn.example.com/single-%02d.png", index),
	}, nil
}

type failingSuiteItemProvider struct {
	submits   int
	failIndex int
}

func (p *failingSuiteItemProvider) Name() string {
	return "failing-suite-item"
}

func (p *failingSuiteItemProvider) Submit(context.Context, provider.TaskParams) (string, error) {
	p.submits++
	return fmt.Sprintf("failing-suite-task-%02d", p.submits), nil
}

func (p *failingSuiteItemProvider) QueryResult(_ context.Context, providerTaskID string) (provider.TaskResult, error) {
	index := 0
	if _, err := fmt.Sscanf(providerTaskID, "failing-suite-task-%02d", &index); err != nil {
		return provider.TaskResult{}, err
	}
	if index == p.failIndex {
		return provider.TaskResult{
			Status:    "failed",
			ErrorCode: "quota_exceeded",
			ErrorMsg:  "provider quota exhausted",
		}, nil
	}
	return provider.TaskResult{
		Status:    "succeeded",
		ResultURL: fmt.Sprintf("https://cdn.example.com/failing-suite-%02d.png", index),
	}, nil
}

type fixedImageProvider struct {
	url string
}

func (p *fixedImageProvider) Name() string {
	return "fixed-image"
}

func (p *fixedImageProvider) Submit(context.Context, provider.TaskParams) (string, error) {
	return "fixed-image-task", nil
}

func (p *fixedImageProvider) QueryResult(context.Context, string) (provider.TaskResult, error) {
	return provider.TaskResult{Status: "succeeded", ResultURL: p.url}, nil
}

func aiWorkerPNGDataURL() string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(aiWorkerOnePixelPNG())
}

func aiWorkerOnePixelPNG() []byte {
	return []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
		0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
		0x42, 0x60, 0x82,
	}
}
