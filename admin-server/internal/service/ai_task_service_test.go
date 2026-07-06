package service

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

func TestAITaskAdminRetryResetsFailedTask(t *testing.T) {
	db := aiTaskServiceTestDB(t)
	started := time.Now().Add(-time.Minute)
	finished := time.Now()
	task := model.AITask{
		UserID:         1001,
		TaskType:       model.TaskTypeImageGen,
		ProviderID:     9,
		ProviderTaskID: "provider-old",
		Status:         model.TaskStatusFailed,
		ResultURL:      "https://cdn.example.com/old.png",
		CostPoints:     5,
		Progress:       100,
		ErrorMsg:       "provider failed",
		StartedAt:      &started,
		FinishedAt:     &finished,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}

	retried, err := NewAITaskService(db).AdminRetry(task.ID, "换渠道重试")
	if err != nil {
		t.Fatal(err)
	}
	if retried.Status != model.TaskStatusPending || retried.ProviderID != 0 || retried.ProviderTaskID != "" {
		t.Fatalf("unexpected retry task state: %+v", retried)
	}
	if retried.ResultURL != "" || retried.ErrorMsg != "" || retried.Progress != 0 || retried.StartedAt != nil || retried.FinishedAt != nil {
		t.Fatalf("retry did not clear runtime fields: %+v", retried)
	}
	if retried.CostPoints != 5 {
		t.Fatalf("retry should not change cost points, got %d", retried.CostPoints)
	}
	var event model.AITaskEvent
	if err := db.Where("task_id = ? AND event_type = ?", task.ID, "manual_retry").First(&event).Error; err != nil {
		t.Fatal(err)
	}
}

func TestAITaskAdminRetryRejectsRunningTask(t *testing.T) {
	db := aiTaskServiceTestDB(t)
	task := model.AITask{
		UserID:   1001,
		TaskType: model.TaskTypeImageGen,
		Status:   model.TaskStatusProcessing,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}

	_, err := NewAITaskService(db).AdminRetry(task.ID, "重试")
	if !errors.Is(err, ErrAITaskNotRetryable) {
		t.Fatalf("err = %v, want ErrAITaskNotRetryable", err)
	}
}

func TestAITaskAdminRetrySuiteItemCreatesFreeChildTask(t *testing.T) {
	db := aiTaskServiceTestDB(t)
	parent := model.AITask{
		UserID:       1001,
		TaskType:     model.TaskTypeImageGen,
		ToolCode:     "commerce_set",
		Status:       model.TaskStatusFailed,
		InputParams:  `{"prompt":"生成商品套图","toolCode":"commerce_set","ratio":"1:1","outputCount":3,"structure":[{"key":"white","label":"白底图","count":1},{"key":"scene","label":"场景图","count":2,"role":"scene","prompt":"真实场景"}]}`,
		InputAssets:  `[10]`,
		CostPoints:   0,
		RefundStatus: model.TaskRefundRefunded,
	}
	if err := db.Create(&parent).Error; err != nil {
		t.Fatal(err)
	}

	child, err := NewAITaskService(db).AdminRetrySuiteItem(SuiteItemRetryInput{
		TaskID:     parent.ID,
		SuiteIndex: 2,
		Remark:     "第二张失败",
	})
	if err != nil {
		t.Fatal(err)
	}
	if child.ID == parent.ID || child.Status != model.TaskStatusPending || child.CostPoints != 0 || child.InputAssets != parent.InputAssets {
		t.Fatalf("unexpected child task: %+v", child)
	}
	var params map[string]any
	if err := json.Unmarshal([]byte(child.InputParams), &params); err != nil {
		t.Fatal(err)
	}
	if params["retryParentTaskId"] != float64(parent.ID) || params["retrySuiteIndex"] != float64(2) || params["suiteLabel"] != "场景图" {
		t.Fatalf("retry params missing suite context: %+v", params)
	}
	if prompt, _ := params["prompt"].(string); !strings.Contains(prompt, "这是套图单张重试") || !strings.Contains(prompt, "本次只生成套图第2/3张") {
		t.Fatalf("retry prompt missing context: %s", prompt)
	}
	var parentEvent model.AITaskEvent
	if err := db.Where("task_id = ? AND event_type = ?", parent.ID, "suite_item_retry").First(&parentEvent).Error; err != nil {
		t.Fatal(err)
	}
}

func aiTaskServiceTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.AITask{}, &model.AITaskEvent{}); err != nil {
		t.Fatal(err)
	}
	return db
}
