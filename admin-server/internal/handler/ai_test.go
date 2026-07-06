package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/middleware"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/provider"
	"ai-xcx-admin/internal/service"
	"ai-xcx-admin/internal/worker"
)

type fakeAIEnqueuer struct {
	taskIDs []uint
}

func (f *fakeAIEnqueuer) EnqueueAIGenerate(taskID uint) error {
	f.taskIDs = append(f.taskIDs, taskID)
	return nil
}

func TestSubmitTaskRejectsVIPOnlyToolForNonMember(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	seedAIHandlerTool(t, db, true)
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"vip-tool","prompt":"portrait"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "仅会员可用") {
		t.Fatalf("unexpected response: %+v", out)
	}
	if len(queue.taskIDs) != 0 {
		t.Fatalf("vip-only reject should not enqueue task: %+v", queue.taskIDs)
	}
	var taskCount int64
	if err := db.Model(&model.AITask{}).Count(&taskCount).Error; err != nil {
		t.Fatal(err)
	}
	if taskCount != 0 {
		t.Fatalf("task count = %d, want 0", taskCount)
	}
}

func TestSubmitTaskAllowsVIPOnlyToolForActiveMember(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	seedAIHandlerMembership(t, db, userID, "vip", time.Now().Add(24*time.Hour), model.MembershipStatusActive)
	seedAIHandlerTool(t, db, true)
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"vip-tool","prompt":"portrait"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if len(queue.taskIDs) != 1 {
		t.Fatalf("queued task ids = %+v, want one", queue.taskIDs)
	}
	var task model.AITask
	if err := db.First(&task, queue.taskIDs[0]).Error; err != nil {
		t.Fatal(err)
	}
	if task.ToolCode != "vip-tool" || task.TaskType != model.TaskTypeImageGen || task.CostPoints != 12 {
		t.Fatalf("unexpected task: %+v", task)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != 88 {
		t.Fatalf("balance = %d, want 88", account.Balance)
	}
}

func TestSubmitTaskRejectsVIPOnlyToolForExpiredMember(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	seedAIHandlerMembership(t, db, userID, "vip", time.Now().Add(-time.Hour), model.MembershipStatusActive)
	seedAIHandlerTool(t, db, true)
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"vip-tool","prompt":"portrait"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "仅会员可用") {
		t.Fatalf("unexpected response: %+v", out)
	}
	if len(queue.taskIDs) != 0 {
		t.Fatalf("expired membership should not enqueue task: %+v", queue.taskIDs)
	}
}

func TestSubmitTaskRejectsToolWhenMemberLevelTooLow(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	seedAIHandlerMembership(t, db, userID, "basic", time.Now().Add(24*time.Hour), model.MembershipStatusActive)
	seedAIHandlerToolWithMemberType(t, db, "premium-tool", "premium")
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"premium-tool","prompt":"portrait"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "premium 及以上会员") {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoAITaskCreatedAndBalance(t, db, userID, 100, queue)
}

func TestSubmitTaskAllowsToolWhenMemberLevelHigher(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	seedAIHandlerMembership(t, db, userID, "svip", time.Now().Add(24*time.Hour), model.MembershipStatusActive)
	seedAIHandlerToolWithMemberType(t, db, "premium-tool", "premium")
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"premium-tool","prompt":"portrait"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if len(queue.taskIDs) != 1 {
		t.Fatalf("queued task ids = %+v, want one", queue.taskIDs)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != 88 {
		t.Fatalf("balance = %d, want 88", account.Balance)
	}
}

func TestSubmitTaskRejectsMissingRequiredSchemaParam(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	seedAIHandlerToolWithSchema(t, db, "cutout", `{"assetIds":{"type":"array","required":true,"minLen":1}}`)
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"cutout","prompt":"remove bg"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "assetIds不能为空") {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoAITaskCreatedAndBalance(t, db, userID, 100, queue)
}

func TestSubmitTaskRejectsSchemaEnumAndRange(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	seedAIHandlerToolWithSchema(t, db, "commerce", `{"style":{"type":"string","required":true,"enum":["clean","luxury"]},"count":{"type":"integer","min":1,"max":4}}`)
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"commerce","prompt":"bag","extra":{"style":"noisy","count":5}}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !(strings.Contains(out.Msg, "style不在允许范围内") || strings.Contains(out.Msg, "count不能大于4")) {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoAITaskCreatedAndBalance(t, db, userID, 100, queue)
}

func TestSubmitTaskAcceptsJSONSchemaProperties(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	seedAIHandlerToolWithSchema(t, db, "commerce", `{"type":"object","required":["style"],"properties":{"style":{"type":"string","enum":["clean","luxury"]},"count":{"type":"integer","minimum":1,"maximum":4}}}`)
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"commerce","prompt":"bag","extra":{"style":"clean","count":3}}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if len(queue.taskIDs) != 1 {
		t.Fatalf("queued task ids = %+v, want one", queue.taskIDs)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != 88 {
		t.Fatalf("balance = %d, want 88", account.Balance)
	}
}

func TestSubmitTaskAcceptsCommerceSuiteExtraAndAssets(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	asset := seedAIHandlerAsset(t, db, userID, model.AssetTypeImage, false, model.AssetAuditApproved)
	seedAIHandlerToolWithSchema(t, db, "commerce_set", commerceSuiteSchemaForTest())
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	reqBody := `{"toolCode":"commerce_set","prompt":"生成商品套图","assetIds":[` + uintString(asset.ID) + `],"extra":{"mode":"commerce","platform":"亚马逊","market":"美国","language":"英文","ratio":"1:1","structureMode":"custom","outputCount":7,"productImageCount":1,"sellingPoints":"轻巧便携","structure":[{"key":"white","label":"白底图","count":1},{"key":"scene","label":"场景图","count":2},{"key":"selling","label":"卖点图","count":2},{"key":"detail","label":"细节图","count":1},{"key":"other","label":"其他","count":1}]}}`
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if len(queue.taskIDs) != 1 {
		t.Fatalf("queued task ids = %+v, want one", queue.taskIDs)
	}
	var task model.AITask
	if err := db.First(&task, queue.taskIDs[0]).Error; err != nil {
		t.Fatal(err)
	}
	if task.ToolCode != "commerce_set" || task.TaskType != model.TaskTypeImageGen || task.InputAssets != "["+uintString(asset.ID)+"]" {
		t.Fatalf("unexpected task: %+v", task)
	}
	var params map[string]any
	if err := json.Unmarshal([]byte(task.InputParams), &params); err != nil {
		t.Fatal(err)
	}
	if params["platform"] != "亚马逊" || params["ratio"] != "1:1" || int(params["outputCount"].(float64)) != 7 {
		t.Fatalf("input params = %+v", params)
	}
}

func TestCommerceSuiteMockRegressionSubmitWorkerAssetsAndLogs(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	asset := seedAIHandlerAsset(t, db, userID, model.AssetTypeImage, false, model.AssetAuditApproved)
	seedAIHandlerToolWithSchema(t, db, "commerce_set", commerceSuiteSchemaForTest())
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	reqBody := `{"toolCode":"commerce_set","prompt":"生成商品套图","assetIds":[` + uintString(asset.ID) + `],"extra":{"mode":"commerce","platform":"Amazon","market":"美国","language":"英文","ratio":"1:1","structureMode":"custom","outputCount":7,"productImageCount":1,"sellingPoints":"轻巧便携，适合通勤","structure":[{"key":"white","label":"白底图","count":1,"role":"hero","desc":"平台首图","prompt":"干净白底"},{"key":"scene","label":"场景图","count":2,"role":"scene","desc":"真实使用场景","prompt":"生活化场景"},{"key":"selling","label":"卖点图","count":2,"role":"selling","desc":"核心卖点","prompt":"突出便携和材质"},{"key":"detail","label":"细节图","count":1,"role":"detail","desc":"局部细节","prompt":"材质特写"},{"key":"trust","label":"保障图","count":1,"role":"trust","desc":"规格包装","prompt":"包装与保障"}]}}`
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if len(queue.taskIDs) != 1 {
		t.Fatalf("queued task ids = %+v, want one", queue.taskIDs)
	}
	taskID := queue.taskIDs[0]
	fake := &commerceSuiteRegressionProvider{}
	processor := worker.NewAIGenerateHandler(
		db,
		commerceSuiteRegressionRouter{provider: fake},
		service.NewAITaskService(db),
		service.NewAIProviderService(db, nil),
	)
	asynqTask, err := worker.NewAIGenerateTask(taskID)
	if err != nil {
		t.Fatal(err)
	}
	if err := processor.ProcessTask(context.Background(), asynqTask); err != nil {
		t.Fatalf("ProcessTask() error = %v", err)
	}

	if len(fake.prompts) != 7 {
		t.Fatalf("provider submit count = %d, want 7; prompts=%+v", len(fake.prompts), fake.prompts)
	}
	if !strings.Contains(fake.prompts[0], "本次只生成套图第1/7张") || !strings.Contains(fake.prompts[0], "图片类型：白底图") {
		t.Fatalf("first prompt missing suite context: %s", fake.prompts[0])
	}
	if len(fake.extras) != 7 || intFromAIHandlerTestParam(fake.extras[0], "outputCount") != 1 || intFromAIHandlerTestParam(fake.extras[0], "suiteIndex") != 1 {
		t.Fatalf("suite call extra not normalized: %+v", fake.extras)
	}
	if len(fake.assets) != 1 || fake.assets[0].ID != asset.ID || fake.assets[0].URL != asset.URL {
		t.Fatalf("provider assets = %+v", fake.assets)
	}

	var saved model.AITask
	if err := db.First(&saved, taskID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Status != model.TaskStatusSucceeded || saved.ProviderID != 1 || saved.Progress != 100 {
		t.Fatalf("unexpected task state: %+v", saved)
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
		t.Fatalf("result_url should be suite manifest, got %q: %v", saved.ResultURL, err)
	}
	if manifest.Kind != "commerce_suite" || manifest.ToolCode != "commerce_set" || manifest.Ratio != "1:1" || manifest.Generated != 7 || len(manifest.Items) != 7 {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
	if manifest.Items[0].Label != "白底图" || manifest.Items[2].Label != "场景图" || manifest.Items[4].Label != "卖点图" || manifest.Items[6].URL != "https://cdn.example.com/regression-suite-07.png" {
		t.Fatalf("unexpected manifest items: %+v", manifest.Items)
	}
	var assetIDs []uint
	if err := json.Unmarshal([]byte(saved.OutputAssets), &assetIDs); err != nil {
		t.Fatalf("output_assets should be JSON ids, got %q: %v", saved.OutputAssets, err)
	}
	if len(assetIDs) != 7 {
		t.Fatalf("output asset ids = %+v", assetIDs)
	}
	records, total, err := service.NewAssetService(db).ListAssets(service.AssetListFilter{
		UserID:       userID,
		AssetType:    model.AssetTypeImage,
		SourceTaskID: taskID,
	}, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if total != 7 || len(records) != 7 {
		t.Fatalf("source task assets total=%d len=%d records=%+v", total, len(records), records)
	}
	var storedAssets []model.UserAsset
	if err := db.Where(
		"user_id = ? AND asset_type = ? AND deleted_at IS NULL AND ((source_type = ? AND source_id = ?) OR (source_type = ? AND source_id > ? AND source_id < ?))",
		userID,
		model.AssetTypeImage,
		model.AssetSourceAITask,
		taskID,
		model.AssetSourceAITaskSuite,
		taskID*1000,
		(taskID+1)*1000,
	).Order("source_id asc").Find(&storedAssets).Error; err != nil {
		t.Fatal(err)
	}
	if len(storedAssets) != 7 {
		t.Fatalf("stored asset count = %d, want 7", len(storedAssets))
	}
	if storedAssets[0].SourceType != model.AssetSourceAITask || storedAssets[0].SourceID != taskID || storedAssets[0].URL != "https://cdn.example.com/regression-suite-01.png" {
		t.Fatalf("first asset unexpected: %+v", storedAssets[0])
	}
	if storedAssets[1].SourceType != model.AssetSourceAITaskSuite || storedAssets[1].SourceID != taskID*1000+2 || storedAssets[6].SourceID != taskID*1000+7 {
		t.Fatalf("suite asset source ids unexpected: %+v", storedAssets)
	}

	var logs []model.ProviderCallLog
	if err := db.Where("task_id = ?", taskID).Order("id asc").Find(&logs).Error; err != nil {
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
		if log.ProviderTaskID != fmt.Sprintf("mock-regression-%02d", i+1) || log.ResultURL != fmt.Sprintf("https://cdn.example.com/regression-suite-%02d.png", i+1) {
			t.Fatalf("suite item log[%d] provider/result unexpected: %+v", i, log)
		}
	}
	if logs[2].SuiteLabel != "场景图" || logs[4].SuiteLabel != "卖点图" || logs[6].SuiteLabel != "保障图" {
		t.Fatalf("suite log labels unexpected: %+v", logs)
	}
	summary := logs[7]
	if summary.CallType != model.ProviderCallTypeTaskSummary || !summary.Success || summary.PointsCharged != 12 || summary.ProviderTaskID == "" {
		t.Fatalf("summary log unexpected: %+v", summary)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != 88 {
		t.Fatalf("balance = %d, want 88", account.Balance)
	}
}

func TestSubmitTaskAcceptsCommerceSuiteSmartStructure(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	asset := seedAIHandlerAsset(t, db, userID, model.AssetTypeImage, false, model.AssetAuditApproved)
	seedAIHandlerToolWithSchema(t, db, "commerce_set", commerceSuiteSchemaForTest())
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	reqBody := `{"toolCode":"commerce_set","prompt":"生成商品套图","assetIds":[` + uintString(asset.ID) + `],"extra":{"mode":"commerce","platform":"亚马逊","market":"美国","language":"英文","ratio":"4:5","structureMode":"smart","outputCount":7,"productImageCount":1,"sellingPoints":"轻巧便携","structure":[{"key":"white","label":"白底主图","count":1,"role":"hero","desc":"首图","prompt":"白底主图"},{"key":"scene","label":"场景图","count":1,"role":"scene","desc":"场景","prompt":"生活场景"},{"key":"selling","label":"卖点图","count":2,"role":"selling","desc":"卖点","prompt":"卖点图"},{"key":"detail","label":"细节/尺寸图","count":2,"role":"detail","desc":"细节","prompt":"细节图"},{"key":"compare","label":"对比图","count":1,"role":"compare","desc":"对比","prompt":"对比图"}]}}`
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if len(queue.taskIDs) != 1 {
		t.Fatalf("queued task ids = %+v, want one", queue.taskIDs)
	}
}

func TestSubmitTaskRejectsCommerceSuiteInvalidRatio(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	asset := seedAIHandlerAsset(t, db, userID, model.AssetTypeImage, false, model.AssetAuditApproved)
	seedAIHandlerToolWithSchema(t, db, "commerce_set", commerceSuiteSchemaForTest())
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	reqBody := `{"toolCode":"commerce_set","prompt":"生成商品套图","assetIds":[` + uintString(asset.ID) + `],"extra":{"mode":"commerce","ratio":"2:3","structureMode":"custom","outputCount":7,"productImageCount":1,"structure":[{"key":"white","label":"白底图","count":1}]}}`
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "ratio不在允许范围内") {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoAITaskCreatedAndBalance(t, db, userID, 100, queue)
}

func TestSubmitTaskRejectsCommerceSuiteStructureMismatch(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	asset := seedAIHandlerAsset(t, db, userID, model.AssetTypeImage, false, model.AssetAuditApproved)
	seedAIHandlerToolWithSchema(t, db, "commerce_set", commerceSuiteSchemaForTest())
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	reqBody := `{"toolCode":"commerce_set","prompt":"生成商品套图","assetIds":[` + uintString(asset.ID) + `],"extra":{"mode":"commerce","ratio":"1:1","structureMode":"custom","outputCount":7,"productImageCount":1,"structure":[{"key":"white","label":"白底图","count":1},{"key":"scene","label":"场景图","count":2}]}}`
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "structure数量总和必须等于outputCount") {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoAITaskCreatedAndBalance(t, db, userID, 100, queue)
}

func TestSubmitTaskMapsSingleAssetIDForSchema(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	asset := seedAIHandlerAsset(t, db, userID, model.AssetTypeImage, false, model.AssetAuditApproved)
	seedAIHandlerToolWithSchema(t, db, "quality", `{"assetId":{"type":"number","required":true,"assetType":"image"}}`)
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"quality","prompt":"enhance","assetIds":[`+uintString(asset.ID)+`]}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if len(queue.taskIDs) != 1 {
		t.Fatalf("queued task ids = %+v, want one", queue.taskIDs)
	}
	var task model.AITask
	if err := db.First(&task, queue.taskIDs[0]).Error; err != nil {
		t.Fatal(err)
	}
	if task.InputAssets != "["+uintString(asset.ID)+"]" {
		t.Fatalf("input assets = %s", task.InputAssets)
	}
}

func TestSubmitTaskRejectsAssetOwnedByAnotherUser(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	seedAIHandlerUser(t, db, 2002, 100)
	asset := seedAIHandlerAsset(t, db, 2002, model.AssetTypeImage, false, model.AssetAuditApproved)
	seedAIHandlerToolWithSchema(t, db, "image-edit", `{"assetIds":{"type":"array","required":true,"minItems":1,"assetTypes":["image"]}}`)
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"image-edit","prompt":"edit","assetIds":[`+uintString(asset.ID)+`]}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "素材不存在或无权使用") {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoAITaskCreatedAndBalance(t, db, userID, 100, queue)
}

func TestSubmitTaskRejectsWrongAssetType(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	asset := seedAIHandlerAsset(t, db, userID, model.AssetTypeVideo, false, model.AssetAuditApproved)
	seedAIHandlerToolWithSchema(t, db, "image-edit", `{"assetIds":{"type":"array","required":true,"minItems":1,"assetType":"image"}}`)
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"image-edit","prompt":"edit","assetIds":[`+uintString(asset.ID)+`]}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "素材类型不符合工具要求") {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoAITaskCreatedAndBalance(t, db, userID, 100, queue)
}

func TestSubmitTaskRejectsDeletedAsset(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	asset := seedAIHandlerAsset(t, db, userID, model.AssetTypeImage, true, model.AssetAuditApproved)
	seedAIHandlerToolWithSchema(t, db, "image-edit", `{"assetIds":{"type":"array","required":true,"minItems":1,"assetType":"image"}}`)
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"image-edit","prompt":"edit","assetIds":[`+uintString(asset.ID)+`]}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "素材不存在或无权使用") {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoAITaskCreatedAndBalance(t, db, userID, 100, queue)
}

func TestRetrySuiteItemCreatesOwnedChildTask(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	parent := model.AITask{
		UserID:       userID,
		TaskType:     model.TaskTypeImageGen,
		ToolCode:     "commerce_set",
		Status:       model.TaskStatusFailed,
		InputParams:  `{"prompt":"生成商品套图","toolCode":"commerce_set","ratio":"1:1","outputCount":3,"structure":[{"key":"white","label":"白底图","count":1},{"key":"scene","label":"场景图","count":2}]}`,
		CostPoints:   0,
		RefundStatus: model.TaskRefundRefunded,
	}
	if err := db.Create(&parent).Error; err != nil {
		t.Fatal(err)
	}
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+uintString(parent.ID)+"/retry-suite-item", bytes.NewBufferString(`{"suiteIndex":2,"remark":"重试第二张"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if len(queue.taskIDs) != 1 {
		t.Fatalf("queued task ids = %+v", queue.taskIDs)
	}
	var child model.AITask
	if err := db.First(&child, queue.taskIDs[0]).Error; err != nil {
		t.Fatal(err)
	}
	if child.UserID != userID || child.CostPoints != 0 || !strings.Contains(child.InputParams, `"retrySuiteIndex":2`) {
		t.Fatalf("unexpected child task: %+v", child)
	}
}

func TestRetrySuiteItemRejectsOtherUserTask(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	parent := model.AITask{
		UserID:      2002,
		TaskType:    model.TaskTypeImageGen,
		ToolCode:    "commerce_set",
		Status:      model.TaskStatusFailed,
		InputParams: `{"prompt":"生成商品套图","toolCode":"commerce_set","ratio":"1:1","outputCount":1,"structure":[{"key":"white","label":"白底图","count":1}]}`,
	}
	if err := db.Create(&parent).Error; err != nil {
		t.Fatal(err)
	}
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+uintString(parent.ID)+"/retry-suite-item", bytes.NewBufferString(`{"suiteIndex":1,"remark":"重试"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "无权访问") {
		t.Fatalf("unexpected response: %+v", out)
	}
	if len(queue.taskIDs) != 0 {
		t.Fatalf("other user task should not enqueue: %+v", queue.taskIDs)
	}
}

func TestSubmitTaskRejectsInvalidParamSchema(t *testing.T) {
	db := aiHandlerTestDB(t)
	userID := uint(1001)
	seedAIHandlerUser(t, db, userID, 100)
	seedAIHandlerToolWithSchema(t, db, "bad-schema", `{"prompt":`)
	queue := &fakeAIEnqueuer{}
	router := aiHandlerTestRouter(db, queue, userID)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"toolCode":"bad-schema","prompt":"hello"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "参数Schema不是合法JSON") {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoAITaskCreatedAndBalance(t, db, userID, 100, queue)
}

func aiHandlerTestRouter(db *gorm.DB, queue *fakeAIEnqueuer, userID uint) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := newAIHandler(service.NewAITaskService(db), queue, db)
	router.POST("/tasks", func(c *gin.Context) {
		c.Set(middleware.CtxUserIDKey, userID)
		c.Next()
	}, handler.SubmitTask)
	router.POST("/tasks/:id/retry-suite-item", func(c *gin.Context) {
		c.Set(middleware.CtxUserIDKey, userID)
		c.Next()
	}, handler.RetrySuiteItem)
	return router
}

func aiHandlerTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.AppUser{},
		&model.UserPointsAccount{},
		&model.UserPointsLedger{},
		&model.AppTool{},
		&model.UserAsset{},
		&model.UserFavorite{},
		&model.VIPPlan{},
		&model.UserMembership{},
		&model.AITask{},
		&model.AITaskEvent{},
		&model.AIProvider{},
		&model.ProviderCallLog{},
		&model.SystemSetting{},
		&model.SystemSettingAudit{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedAIHandlerUser(t *testing.T, db *gorm.DB, userID uint, points int64) {
	t.Helper()
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-ai-test-" + uintString(userID), Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsAccount{UserID: userID, Balance: points}).Error; err != nil {
		t.Fatal(err)
	}
}

func seedAIHandlerTool(t *testing.T, db *gorm.DB, vipOnly bool) {
	t.Helper()
	if err := db.Create(&model.AppTool{
		ToolKey:    "vip-tool",
		Label:      "会员工具",
		Type:       model.TaskTypeImageGen,
		CostPoints: 12,
		VIPOnly:    vipOnly,
		Status:     model.ContentStatusEnabled,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

func seedAIHandlerToolWithSchema(t *testing.T, db *gorm.DB, key, schema string) {
	t.Helper()
	if err := db.Create(&model.AppTool{
		ToolKey:      key,
		Label:        key,
		Type:         model.TaskTypeImageGen,
		CostPoints:   12,
		ParamsSchema: schema,
		Status:       model.ContentStatusEnabled,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

func commerceSuiteSchemaForTest() string {
	return `{"prompt":{"type":"string","required":true},"assetIds":{"type":"array","minItems":1,"maxItems":3,"assetType":"image"},"mode":{"type":"string","enum":["commerce"]},"platform":{"type":"string","maxLength":32},"market":{"type":"string","maxLength":32},"language":{"type":"string","maxLength":16},"ratio":{"type":"string","enum":["1:1","3:4","4:5","9:16","16:9"]},"structureMode":{"type":"string","enum":["smart","custom"]},"outputCount":{"type":"integer","min":7,"max":22},"productImageCount":{"type":"integer","min":1,"max":3},"sellingPoints":{"type":"string","maxLength":500},"structure":{"type":"array","minItems":1,"maxItems":8}}`
}

func seedAIHandlerToolWithMemberType(t *testing.T, db *gorm.DB, key, requiredMemberType string) {
	t.Helper()
	if err := db.Create(&model.AppTool{
		ToolKey:            key,
		Label:              key,
		Type:               model.TaskTypeImageGen,
		CostPoints:         12,
		RequiredMemberType: requiredMemberType,
		Status:             model.ContentStatusEnabled,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

func seedAIHandlerMembership(t *testing.T, db *gorm.DB, userID uint, level string, expireAt time.Time, status string) {
	t.Helper()
	plan := model.VIPPlan{PlanKey: "monthly", Name: "月卡", MemberType: level, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserMembership{
		UserID:    userID,
		Level:     level,
		PlanID:    plan.ID,
		StartedAt: time.Now().AddDate(0, 0, -1),
		ExpireAt:  expireAt,
		Status:    status,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

func seedAIHandlerAsset(t *testing.T, db *gorm.DB, userID uint, assetType string, deleted bool, auditStatus string) model.UserAsset {
	t.Helper()
	now := time.Now()
	asset := model.UserAsset{
		UserID:      userID,
		AssetType:   assetType,
		SourceType:  model.AssetSourceUpload,
		SourceID:    uint(now.UnixNano()),
		Title:       "素材",
		URL:         "https://cdn.example.com/asset.png",
		Visibility:  model.AssetVisibilityPrivate,
		AuditStatus: auditStatus,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if deleted {
		asset.DeletedAt = &now
	}
	if err := db.Create(&asset).Error; err != nil {
		t.Fatal(err)
	}
	return asset
}

type commerceSuiteRegressionRouter struct {
	provider provider.AIProvider
}

func (r commerceSuiteRegressionRouter) Candidates(capability string) ([]provider.Candidate, error) {
	if capability != model.TaskTypeImageGen {
		return nil, fmt.Errorf("unexpected capability: %s", capability)
	}
	return []provider.Candidate{{
		Config: model.AIProvider{
			ID:           1,
			Name:         "mock-regression",
			Capability:   model.TaskTypeImageGen,
			ChannelType:  model.ChannelMock,
			CostPerCall:  0.02,
			Enabled:      true,
			HealthStatus: model.HealthHealthy,
		},
		Provider: r.provider,
	}}, nil
}

type commerceSuiteRegressionProvider struct {
	prompts []string
	extras  []map[string]any
	assets  []provider.TaskAsset
}

func (p *commerceSuiteRegressionProvider) Name() string {
	return "mock-regression"
}

func (p *commerceSuiteRegressionProvider) Submit(_ context.Context, params provider.TaskParams) (string, error) {
	p.prompts = append(p.prompts, params.Prompt)
	extra := make(map[string]any, len(params.Extra))
	for key, value := range params.Extra {
		extra[key] = value
	}
	p.extras = append(p.extras, extra)
	if len(p.assets) == 0 && len(params.Assets) > 0 {
		p.assets = append([]provider.TaskAsset(nil), params.Assets...)
	}
	return fmt.Sprintf("mock-regression-%02d", len(p.prompts)), nil
}

func (p *commerceSuiteRegressionProvider) QueryResult(_ context.Context, providerTaskID string) (provider.TaskResult, error) {
	index := 0
	if _, err := fmt.Sscanf(providerTaskID, "mock-regression-%02d", &index); err != nil || index <= 0 {
		return provider.TaskResult{Status: "failed", ErrorCode: "bad_task_id", ErrorMsg: "invalid mock task id"}, nil
	}
	return provider.TaskResult{
		Status:    "succeeded",
		ResultURL: fmt.Sprintf("https://cdn.example.com/regression-suite-%02d.png", index),
	}, nil
}

func intFromAIHandlerTestParam(params map[string]any, key string) int {
	switch value := params[key].(type) {
	case int:
		return value
	case int64:
		return int(value)
	case float64:
		return int(value)
	default:
		return 0
	}
}

func assertNoAITaskCreatedAndBalance(t *testing.T, db *gorm.DB, userID uint, expectedBalance int64, queue *fakeAIEnqueuer) {
	t.Helper()
	if len(queue.taskIDs) != 0 {
		t.Fatalf("invalid task should not enqueue: %+v", queue.taskIDs)
	}
	var taskCount int64
	if err := db.Model(&model.AITask{}).Count(&taskCount).Error; err != nil {
		t.Fatal(err)
	}
	if taskCount != 0 {
		t.Fatalf("task count = %d, want 0", taskCount)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != expectedBalance {
		t.Fatalf("balance = %d, want %d", account.Balance, expectedBalance)
	}
}
