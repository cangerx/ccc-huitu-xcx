package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/provider"
	"ai-xcx-admin/internal/service"
)

func TestAdminAITaskDetailReturnsOperationalSnapshot(t *testing.T) {
	db := adminAITaskDetailTestDB(t)
	taskID := seedAdminAITaskDetail(t, db)

	router := gin.New()
	router.GET("/admin/ai/tasks/:id", NewAdminAIHandler(db, nil).GetTaskDetail)
	req := httptest.NewRequest(http.MethodGet, "/admin/ai/tasks/"+taskID, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	task := out.Data["task"].(map[string]any)
	if task["id"].(float64) != 1 || task["toolCode"] != "image-style" {
		t.Fatalf("unexpected task: %#v", task)
	}
	provider := out.Data["provider"].(map[string]any)
	if provider["name"] != "Mock Image" {
		t.Fatalf("unexpected provider: %#v", provider)
	}
	if _, ok := provider["apiKey"]; ok {
		t.Fatalf("provider apiKey should not be exposed: %#v", provider)
	}
	if events := out.Data["events"].([]any); len(events) != 2 {
		t.Fatalf("events length = %d", len(events))
	}
	if logs := out.Data["callLogs"].([]any); len(logs) != 1 {
		t.Fatalf("callLogs length = %d", len(logs))
	}
	if ledgers := out.Data["pointsLedgers"].([]any); len(ledgers) != 2 {
		t.Fatalf("pointsLedgers length = %d", len(ledgers))
	}
	inputAssets := out.Data["inputAssets"].([]any)
	if len(inputAssets) != 1 || inputAssets[0].(map[string]any)["title"] != "source.png" {
		t.Fatalf("unexpected input assets: %#v", inputAssets)
	}
	outputAssets := out.Data["outputAssets"].([]any)
	if len(outputAssets) != 1 || outputAssets[0].(map[string]any)["title"] != "result.png" {
		t.Fatalf("unexpected output assets: %#v", outputAssets)
	}
}

func TestAdminAITaskDetailReturnsNotFound(t *testing.T) {
	db := adminAITaskDetailTestDB(t)
	router := gin.New()
	router.GET("/admin/ai/tasks/:id", NewAdminAIHandler(db, nil).GetTaskDetail)
	req := httptest.NewRequest(http.MethodGet, "/admin/ai/tasks/404", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "AI任务不存在") {
		t.Fatalf("unexpected response: %+v", out)
	}
}

func TestAdminAITaskRefundCreditsPointsAndMarksTask(t *testing.T) {
	db := adminAITaskDetailTestDB(t)
	userID := uint(1002)
	task := seedRefundableAITask(t, db, userID, 18, model.TaskStatusFailed)

	router := gin.New()
	router.POST("/admin/ai/tasks/:id/refund", NewAdminAIHandler(db, nil).RefundTask)
	req := httptest.NewRequest(http.MethodPost, "/admin/ai/tasks/"+taskIDString(task.ID)+"/refund", bytes.NewBufferString(`{"remark":"服务商异常补退"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["costPoints"].(float64) != 0 || out.Data["refundStatus"] != model.TaskRefundRefunded {
		t.Fatalf("unexpected task response: %#v", out.Data)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != 28 {
		t.Fatalf("balance = %d, want 28", account.Balance)
	}
	var ledger model.UserPointsLedger
	if err := db.Where("user_id = ? AND biz_type = ?", userID, service.PointsBizAIRefund).First(&ledger).Error; err != nil {
		t.Fatal(err)
	}
	if ledger.ChangeAmount != 18 || ledger.BizID != taskIDString(task.ID) || !strings.Contains(ledger.Remark, "服务商异常补退") {
		t.Fatalf("unexpected refund ledger: %+v", ledger)
	}
	var event model.AITaskEvent
	if err := db.Where("task_id = ? AND event_type = ?", task.ID, "manual_refunded").First(&event).Error; err != nil {
		t.Fatal(err)
	}
}

func TestAdminAITaskRefundRejectsAlreadyRefundedTask(t *testing.T) {
	db := adminAITaskDetailTestDB(t)
	task := seedRefundableAITask(t, db, 1003, 0, model.TaskStatusFailed)
	if err := db.Model(&model.AITask{}).Where("id = ?", task.ID).Update("refund_status", model.TaskRefundRefunded).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.POST("/admin/ai/tasks/:id/refund", NewAdminAIHandler(db, nil).RefundTask)
	req := httptest.NewRequest(http.MethodPost, "/admin/ai/tasks/"+taskIDString(task.ID)+"/refund", bytes.NewBufferString(`{"remark":"重复退款"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "不可退款") {
		t.Fatalf("unexpected response: %+v", out)
	}
}

func TestAdminAITaskRetryRejectsMissingQueue(t *testing.T) {
	db := adminAITaskDetailTestDB(t)
	task := seedRefundableAITask(t, db, 1004, 6, model.TaskStatusFailed)

	router := gin.New()
	router.POST("/admin/ai/tasks/:id/retry", NewAdminAIHandler(db, nil).RetryTask)
	req := httptest.NewRequest(http.MethodPost, "/admin/ai/tasks/"+taskIDString(task.ID)+"/retry", bytes.NewBufferString(`{"remark":"重新执行"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "队列未配置") {
		t.Fatalf("unexpected response: %+v", out)
	}
}

func TestAdminAICommerceSuiteCostSummaryAggregatesSuiteCosts(t *testing.T) {
	db := adminAITaskDetailTestDB(t)
	now := time.Now()
	commerceTask := model.AITask{
		UserID:     2001,
		TaskType:   model.TaskTypeImageGen,
		ToolCode:   "commerce_set",
		Status:     model.TaskStatusSucceeded,
		CostPoints: 30,
	}
	failedCommerceTask := model.AITask{
		UserID:     2002,
		TaskType:   model.TaskTypeImageGen,
		ToolCode:   "commerce_set",
		Status:     model.TaskStatusFailed,
		CostPoints: 0,
	}
	otherTask := model.AITask{
		UserID:   2003,
		TaskType: model.TaskTypeImageGen,
		ToolCode: "image-style",
		Status:   model.TaskStatusSucceeded,
	}
	if err := db.Create(&commerceTask).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&failedCommerceTask).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&otherTask).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.ProviderCallLog{
		{
			TaskID:      commerceTask.ID,
			ProviderID:  7,
			CallType:    model.ProviderCallTypeSuiteItem,
			SuiteIndex:  1,
			SuiteTotal:  3,
			SuiteKey:    "white",
			SuiteLabel:  "白底图",
			ActualCost:  0.12,
			LatencyMS:   800,
			Success:     true,
			ChannelType: model.ChannelOfficial,
			CreatedAt:   now.Add(-2 * time.Hour),
		},
		{
			TaskID:      commerceTask.ID,
			ProviderID:  7,
			CallType:    model.ProviderCallTypeSuiteItem,
			SuiteIndex:  2,
			SuiteTotal:  3,
			SuiteKey:    "scene",
			SuiteLabel:  "场景图",
			ActualCost:  0.23,
			LatencyMS:   1200,
			Success:     true,
			ChannelType: model.ChannelOfficial,
			CreatedAt:   now.Add(-90 * time.Minute),
		},
		{
			TaskID:        commerceTask.ID,
			ProviderID:    7,
			CallType:      model.ProviderCallTypeTaskSummary,
			ActualCost:    0.35,
			PointsCharged: 30,
			LatencyMS:     2100,
			Success:       true,
			ChannelType:   model.ChannelOfficial,
			CreatedAt:     now.Add(-80 * time.Minute),
		},
		{
			TaskID:      failedCommerceTask.ID,
			ProviderID:  8,
			CallType:    model.ProviderCallTypeSuiteItem,
			SuiteIndex:  1,
			SuiteTotal:  1,
			SuiteKey:    "white",
			SuiteLabel:  "白底图",
			ActualCost:  0.10,
			LatencyMS:   400,
			Success:     false,
			ErrorCode:   "bad_request",
			ChannelType: model.ChannelRelay,
			CreatedAt:   now.Add(-70 * time.Minute),
		},
		{
			TaskID:      otherTask.ID,
			ProviderID:  9,
			CallType:    model.ProviderCallTypeSuiteItem,
			SuiteIndex:  1,
			SuiteLabel:  "不应统计",
			ActualCost:  99,
			LatencyMS:   99,
			Success:     true,
			ChannelType: model.ChannelMock,
			CreatedAt:   now.Add(-60 * time.Minute),
		},
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/admin/ai/commerce-suite-cost-summary", NewAdminAIHandler(db, nil).GetCommerceSuiteCostSummary)
	req := httptest.NewRequest(http.MethodGet, "/admin/ai/commerce-suite-cost-summary?days=7&limit=10", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	overview := out.Data["overview"].(map[string]any)
	if overview["taskCount"].(float64) != 2 || overview["suiteCallCount"].(float64) != 3 {
		t.Fatalf("unexpected overview counts: %#v", overview)
	}
	if overview["suiteSuccessCount"].(float64) != 2 || overview["suiteFailedCount"].(float64) != 1 {
		t.Fatalf("unexpected suite success counts: %#v", overview)
	}
	if got := overview["providerCost"].(float64); got < 0.449 || got > 0.451 {
		t.Fatalf("provider cost = %f, want 0.45", got)
	}
	if overview["pointsCharged"].(float64) != 30 {
		t.Fatalf("points charged = %#v, want 30", overview["pointsCharged"])
	}
	labels := out.Data["bySuiteLabel"].([]any)
	if len(labels) != 2 {
		t.Fatalf("labels length = %d", len(labels))
	}
	tasks := out.Data["recentTasks"].([]any)
	if len(tasks) != 2 {
		t.Fatalf("recent tasks length = %d", len(tasks))
	}
	riskTasks := out.Data["riskTasks"].([]any)
	if len(riskTasks) != 1 {
		t.Fatalf("risk tasks length = %d, want 1", len(riskTasks))
	}
	risk := riskTasks[0].(map[string]any)
	if risk["riskLevel"] != "high" || !strings.Contains(risk["riskReasons"].(string), "失败单张") {
		t.Fatalf("unexpected risk task: %#v", risk)
	}
	if overview["riskTaskCount"].(float64) != 1 || overview["failedTaskCount"].(float64) != 1 {
		t.Fatalf("unexpected risk overview: %#v", overview)
	}
}

func TestAdminAIProviderCallLogListClassifiesErrors(t *testing.T) {
	db := adminAITaskDetailTestDB(t)
	if err := db.Create(&[]model.ProviderCallLog{
		{
			TaskID:       1,
			ProviderID:   7,
			CallType:     model.ProviderCallTypeSuiteItem,
			Success:      false,
			ErrorCode:    "401",
			ErrorMessage: "invalid API key",
			CreatedAt:    time.Now(),
		},
		{
			TaskID:       2,
			ProviderID:   8,
			CallType:     model.ProviderCallTypeSuiteItem,
			Success:      false,
			ErrorCode:    "429",
			ErrorMessage: "rate limit exceeded",
			CreatedAt:    time.Now(),
		},
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/admin/ai/provider-call-logs", NewAdminAIHandler(db, nil).GetCallLogList)
	req := httptest.NewRequest(http.MethodGet, "/admin/ai/provider-call-logs?errorCategory=auth", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["total"].(float64) != 1 {
		t.Fatalf("total = %#v, want 1", out.Data["total"])
	}
	records := out.Data["records"].([]any)
	if len(records) != 1 {
		t.Fatalf("records length = %d", len(records))
	}
	row := records[0].(map[string]any)
	if row["errorCategory"] != "auth" || row["errorCategoryLabel"] != "密钥/鉴权" || row["errorSuggestion"] == "" {
		t.Fatalf("unexpected classification: %#v", row)
	}
}

func TestAdminAIProviderTestAcceptsProbeMode(t *testing.T) {
	db := adminAITaskDetailTestDB(t)
	capture := &handlerCaptureProvider{}
	providerSvc := service.NewAIProviderService(db, func(model.AIProvider) provider.AIProvider {
		return capture
	})
	if err := db.Create(&model.AIProvider{
		Name:        "Image",
		Capability:  model.TaskTypeImageGen,
		ChannelType: model.ChannelRelay,
		BaseURL:     "https://api.ai-xcx.localprod.com",
		Enabled:     true,
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.POST("/admin/ai/providers/:id/test", NewAdminAIHandler(db, providerSvc).TestProvider)
	req := httptest.NewRequest(http.MethodPost, "/admin/ai/providers/1/test", bytes.NewBufferString(`{"probeMode":"image_single"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if capture.params.Extra["probeMode"] != service.ProviderProbeModeImageSingle || len(capture.params.Assets) != 0 {
		t.Fatalf("probe mode was not applied: %+v", capture.params)
	}
	if out.Data["probeMode"] != service.ProviderProbeModeImageSingle {
		t.Fatalf("unexpected probe mode response: %#v", out.Data)
	}
}

func adminAITaskDetailTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.AppUser{},
		&model.UserPointsAccount{},
		&model.AIProvider{},
		&model.AITask{},
		&model.AITaskEvent{},
		&model.ProviderCallLog{},
		&model.UserPointsLedger{},
		&model.UserAsset{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedRefundableAITask(t *testing.T, db *gorm.DB, userID uint, cost int64, status string) model.AITask {
	t.Helper()
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-refund-" + taskIDString(userID), Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsAccount{UserID: userID, Balance: 10}).Error; err != nil {
		t.Fatal(err)
	}
	task := model.AITask{
		UserID:       userID,
		TaskType:     model.TaskTypeImageGen,
		Status:       status,
		CostPoints:   cost,
		RefundStatus: model.TaskRefundNone,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	return task
}

func seedAdminAITaskDetail(t *testing.T, db *gorm.DB) string {
	t.Helper()
	provider := model.AIProvider{
		Name:         "Mock Image",
		Capability:   model.TaskTypeImageGen,
		ChannelType:  model.ChannelMock,
		BaseURL:      "mock://image",
		APIKey:       "stored-secret",
		ModelName:    "mock-image",
		Enabled:      true,
		HealthStatus: model.HealthHealthy,
	}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	input := model.UserAsset{
		UserID:     1001,
		AssetType:  model.AssetTypeImage,
		SourceType: model.AssetSourceUpload,
		SourceID:   1,
		Title:      "source.png",
		URL:        "https://cdn.example.com/source.png",
		Visibility: model.AssetVisibilityPrivate,
	}
	if err := db.Create(&input).Error; err != nil {
		t.Fatal(err)
	}
	task := model.AITask{
		UserID:         1001,
		TaskType:       model.TaskTypeImageGen,
		ToolCode:       "image-style",
		ProviderID:     provider.ID,
		ProviderTaskID: "provider-task-1",
		Status:         model.TaskStatusSucceeded,
		InputParams:    `{"prompt":"portrait"}`,
		InputAssets:    `[1,"bad",1]`,
		OutputAssets:   `[]`,
		ResultURL:      "https://cdn.example.com/result.png",
		CostPoints:     12,
		Progress:       100,
		RefundStatus:   model.TaskRefundRefunded,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserAsset{
		UserID:     task.UserID,
		AssetType:  model.AssetTypeImage,
		SourceType: model.AssetSourceAITask,
		SourceID:   task.ID,
		Title:      "result.png",
		URL:        task.ResultURL,
		Visibility: model.AssetVisibilityPrivate,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.AITaskEvent{
		{TaskID: task.ID, EventType: "submitted", Message: "任务已提交", Payload: `{"cost":12}`},
		{TaskID: task.ID, EventType: "succeeded", Message: "任务处理成功", Payload: `{"resultUrl":"https://cdn.example.com/result.png"}`},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProviderCallLog{
		TaskID:        task.ID,
		ProviderID:    provider.ID,
		RequestID:     "req-1",
		ChannelType:   model.ChannelMock,
		ActualCost:    0.01,
		PointsCharged: 12,
		LatencyMS:     320,
		Success:       true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.UserPointsLedger{
		{UserID: task.UserID, BizType: service.PointsBizAIConsume, BizID: taskIDString(task.ID), ChangeAmount: -12, BalanceAfter: 88, Remark: "AI生成任务扣减"},
		{UserID: task.UserID, BizType: service.PointsBizAIRefund, BizID: taskIDString(task.ID), ChangeAmount: 12, BalanceAfter: 100, Remark: "AI生成任务失败退款"},
	}).Error; err != nil {
		t.Fatal(err)
	}
	return taskIDString(task.ID)
}

func taskIDString(id uint) string {
	return strconv.FormatUint(uint64(id), 10)
}

type handlerCaptureProvider struct {
	params provider.TaskParams
}

func (p *handlerCaptureProvider) Name() string {
	return "handler-capture"
}

func (p *handlerCaptureProvider) Submit(_ context.Context, params provider.TaskParams) (string, error) {
	p.params = params
	return "handler-capture-task", nil
}

func (p *handlerCaptureProvider) QueryResult(context.Context, string) (provider.TaskResult, error) {
	return provider.TaskResult{Status: "succeeded", ResultURL: "https://cdn.example.com/probe.png"}, nil
}
