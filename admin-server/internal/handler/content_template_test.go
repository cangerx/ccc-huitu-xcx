package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/middleware"
	"ai-xcx-admin/internal/model"
)

func TestUseTemplateRejectsWhenMemberLevelTooLow(t *testing.T) {
	db := contentHandlerTestDB(t)
	userID := uint(2001)
	seedContentHandlerUser(t, db, userID, 100)
	seedContentHandlerMembership(t, db, userID, "basic", time.Now().Add(24*time.Hour), model.MembershipStatusActive)
	seedContentHandlerTemplate(t, db, "premium-template", "premium")
	router := contentHandlerTestRouter(db, userID)

	req := httptest.NewRequest(http.MethodPost, "/templates/premium-template/use", bytes.NewBufferString(`{"prompt":"poster"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "premium 及以上会员") {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoTemplateTaskUsageAndBalance(t, db, userID, 100)
}

func TestUseTemplateAllowsWhenMemberLevelHigher(t *testing.T) {
	db := contentHandlerTestDB(t)
	userID := uint(2001)
	seedContentHandlerUser(t, db, userID, 100)
	seedContentHandlerMembership(t, db, userID, "svip", time.Now().Add(24*time.Hour), model.MembershipStatusActive)
	seedContentHandlerTemplate(t, db, "premium-template", "premium")
	router := contentHandlerTestRouter(db, userID)

	req := httptest.NewRequest(http.MethodPost, "/templates/premium-template/use", bytes.NewBufferString(`{"prompt":"poster"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	var taskCount int64
	if err := db.Model(&model.AITask{}).Where("user_id = ? AND tool_code = ?", userID, "template:premium-template").Count(&taskCount).Error; err != nil {
		t.Fatal(err)
	}
	if taskCount != 1 {
		t.Fatalf("task count = %d, want 1", taskCount)
	}
	var usageCount int64
	if err := db.Model(&model.AppTemplateUsage{}).Where("user_id = ?", userID).Count(&usageCount).Error; err != nil {
		t.Fatal(err)
	}
	if usageCount != 1 {
		t.Fatalf("usage count = %d, want 1", usageCount)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != 95 {
		t.Fatalf("balance = %d, want 95", account.Balance)
	}
}

func TestUseTemplateRejectsMissingRequiredMaterial(t *testing.T) {
	db := contentHandlerTestDB(t)
	userID := uint(2001)
	seedContentHandlerUser(t, db, userID, 100)
	seedContentHandlerTemplateWithMaterial(t, db, "poster-template", "", `{"label":"参考照片","required":true,"min":1,"max":2}`)
	router := contentHandlerTestRouter(db, userID)

	req := httptest.NewRequest(http.MethodPost, "/templates/poster-template/use", bytes.NewBufferString(`{"prompt":"poster"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "至少需要1张参考照片") {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoTemplateTaskUsageAndBalance(t, db, userID, 100)
}

func TestUseTemplateRejectsTooManyMaterials(t *testing.T) {
	db := contentHandlerTestDB(t)
	userID := uint(2001)
	seedContentHandlerUser(t, db, userID, 100)
	seedContentHandlerTemplateWithMaterial(t, db, "poster-template", "", `{"label":"参考照片","required":true,"min":1,"max":1}`)
	first := seedContentHandlerAsset(t, db, userID, "first.jpg")
	second := seedContentHandlerAsset(t, db, userID, "second.jpg")
	router := contentHandlerTestRouter(db, userID)

	body := `{"prompt":"poster","assetIds":[` + uintString(first.ID) + `,` + uintString(second.ID) + `]}`
	req := httptest.NewRequest(http.MethodPost, "/templates/poster-template/use", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "参考照片不能超过1张") {
		t.Fatalf("unexpected response: %+v", out)
	}
	assertNoTemplateTaskUsageAndBalance(t, db, userID, 100)
}

func TestUseTemplateStoresMaterialAssets(t *testing.T) {
	db := contentHandlerTestDB(t)
	userID := uint(2001)
	seedContentHandlerUser(t, db, userID, 100)
	seedContentHandlerTemplateWithMaterial(t, db, "poster-template", "", `{"assetIds":{"type":"array","required":true,"minItems":1,"maxItems":3,"label":"参考图"}}`)
	asset := seedContentHandlerAsset(t, db, userID, "poster.jpg")
	router := contentHandlerTestRouter(db, userID)

	req := httptest.NewRequest(http.MethodPost, "/templates/poster-template/use", bytes.NewBufferString(`{"prompt":"poster","assetIds":[`+uintString(asset.ID)+`]}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	var task model.AITask
	if err := db.Where("user_id = ? AND tool_code = ?", userID, "template:poster-template").First(&task).Error; err != nil {
		t.Fatal(err)
	}
	assertTaskAssets(t, task.InputAssets, []uint{asset.ID})
	assertTaskParamsAssetIDs(t, task.InputParams, []uint{asset.ID})
	var usageCount int64
	if err := db.Model(&model.AppTemplateUsage{}).Where("user_id = ?", userID).Count(&usageCount).Error; err != nil {
		t.Fatal(err)
	}
	if usageCount != 1 {
		t.Fatalf("usage count = %d, want 1", usageCount)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != 95 {
		t.Fatalf("balance = %d, want 95", account.Balance)
	}
}

func contentHandlerTestRouter(db *gorm.DB, userID uint) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewContentHandler(db)
	router.POST("/templates/:code/use", func(c *gin.Context) {
		c.Set(middleware.CtxUserIDKey, userID)
		c.Next()
	}, handler.UsePublicTemplate)
	return router
}

func contentHandlerTestDB(t *testing.T) *gorm.DB {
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
		&model.AppTemplate{},
		&model.AppTemplateUsage{},
		&model.UserAsset{},
		&model.VIPPlan{},
		&model.UserMembership{},
		&model.AITask{},
		&model.AITaskEvent{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedContentHandlerUser(t *testing.T, db *gorm.DB, userID uint, points int64) {
	t.Helper()
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-template-test", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsAccount{UserID: userID, Balance: points}).Error; err != nil {
		t.Fatal(err)
	}
}

func seedContentHandlerTemplate(t *testing.T, db *gorm.DB, key, requiredMemberType string) {
	t.Helper()
	if err := db.Create(&model.AppTemplate{
		TemplateKey:        key,
		Title:              key,
		TaskType:           model.TaskTypeImageGen,
		RequiredMemberType: requiredMemberType,
		Status:             model.ContentStatusEnabled,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

func seedContentHandlerTemplateWithMaterial(t *testing.T, db *gorm.DB, key, requiredMemberType, materialSchema string) {
	t.Helper()
	if err := db.Create(&model.AppTemplate{
		TemplateKey:        key,
		Title:              key,
		TaskType:           model.TaskTypeImageGen,
		RequiredMemberType: requiredMemberType,
		MaterialSchema:     materialSchema,
		Status:             model.ContentStatusEnabled,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

func seedContentHandlerAsset(t *testing.T, db *gorm.DB, userID uint, title string) model.UserAsset {
	t.Helper()
	var count int64
	if err := db.Model(&model.UserAsset{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	asset := model.UserAsset{
		UserID:      userID,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceUpload,
		SourceID:    uint(count + 1),
		Title:       title,
		URL:         "https://cdn.example.com/" + title,
		Visibility:  model.AssetVisibilityPrivate,
		AuditStatus: model.AssetAuditApproved,
	}
	if err := db.Create(&asset).Error; err != nil {
		t.Fatal(err)
	}
	return asset
}

func seedContentHandlerMembership(t *testing.T, db *gorm.DB, userID uint, level string, expireAt time.Time, status string) {
	t.Helper()
	plan := model.VIPPlan{PlanKey: "template-monthly", Name: "模板月卡", MemberType: level, Status: model.ContentStatusEnabled}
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

func uintString(id uint) string {
	return strconv.FormatUint(uint64(id), 10)
}

func assertTaskAssets(t *testing.T, value string, want []uint) {
	t.Helper()
	var got []uint
	if err := json.Unmarshal([]byte(value), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("assets = %+v, want %+v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("assets = %+v, want %+v", got, want)
		}
	}
}

func assertTaskParamsAssetIDs(t *testing.T, value string, want []uint) {
	t.Helper()
	var params struct {
		AssetIDs []uint `json:"assetIds"`
	}
	if err := json.Unmarshal([]byte(value), &params); err != nil {
		t.Fatal(err)
	}
	if len(params.AssetIDs) != len(want) {
		t.Fatalf("params assetIds = %+v, want %+v", params.AssetIDs, want)
	}
	for index := range want {
		if params.AssetIDs[index] != want[index] {
			t.Fatalf("params assetIds = %+v, want %+v", params.AssetIDs, want)
		}
	}
}

func assertNoTemplateTaskUsageAndBalance(t *testing.T, db *gorm.DB, userID uint, expectedBalance int64) {
	t.Helper()
	var taskCount int64
	if err := db.Model(&model.AITask{}).Count(&taskCount).Error; err != nil {
		t.Fatal(err)
	}
	if taskCount != 0 {
		t.Fatalf("task count = %d, want 0", taskCount)
	}
	var usageCount int64
	if err := db.Model(&model.AppTemplateUsage{}).Count(&usageCount).Error; err != nil {
		t.Fatal(err)
	}
	if usageCount != 0 {
		t.Fatalf("usage count = %d, want 0", usageCount)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != expectedBalance {
		t.Fatalf("balance = %d, want %d", account.Balance, expectedBalance)
	}
}
