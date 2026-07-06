package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
)

func TestAppUserAdminDetailReturnsOperationalSnapshot(t *testing.T) {
	db := appUserAdminTestDB(t)
	userID := uint(1000001)
	seedAppUserAdminDetail(t, db, userID)

	router := gin.New()
	router.GET("/admin/app-users/:id", NewAppUserAdminHandler(db).Detail)
	req := httptest.NewRequest(http.MethodGet, "/admin/app-users/1000001", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	user, ok := out.Data["user"].(map[string]any)
	if !ok || user["id"].(float64) != float64(userID) {
		t.Fatalf("unexpected user data: %#v", out.Data["user"])
	}
	points := out.Data["points"].(map[string]any)
	if points["balance"].(float64) != 120 || points["frozen"].(float64) != 5 {
		t.Fatalf("unexpected points: %#v", points)
	}
	stats := out.Data["stats"].(map[string]any)
	if stats["assets"].(float64) != 1 || stats["favorites"].(float64) != 1 || stats["tasks"].(float64) != 2 {
		t.Fatalf("unexpected stats: %#v", stats)
	}
	if stats["paidOrders"].(float64) != 1 || stats["revenueCents"].(float64) != 990 {
		t.Fatalf("unexpected order stats: %#v", stats)
	}
	if ledgers := out.Data["recentLedgers"].([]any); len(ledgers) != 1 {
		t.Fatalf("recentLedgers length = %d", len(ledgers))
	}
	if orders := out.Data["recentOrders"].([]any); len(orders) != 1 {
		t.Fatalf("recentOrders length = %d", len(orders))
	}
	if tasks := out.Data["recentTasks"].([]any); len(tasks) != 2 {
		t.Fatalf("recentTasks length = %d", len(tasks))
	}
	if assets := out.Data["recentAssets"].([]any); len(assets) != 1 {
		t.Fatalf("recentAssets length = %d", len(assets))
	}
	if out.Data["membership"] == nil {
		t.Fatalf("membership missing: %#v", out.Data)
	}
}

func TestAppUserAdminDetailDoesNotCreatePointsAccount(t *testing.T) {
	db := appUserAdminTestDB(t)
	user := model.AppUser{ID: 1000002, OpenID: "openid-no-points", Nickname: "No Points", Status: model.AppUserStatusEnabled}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/admin/app-users/:id", NewAppUserAdminHandler(db).Detail)
	req := httptest.NewRequest(http.MethodGet, "/admin/app-users/1000002", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	points := out.Data["points"].(map[string]any)
	if points["balance"].(float64) != 0 || points["frozen"].(float64) != 0 {
		t.Fatalf("unexpected default points: %#v", points)
	}
	var accounts int64
	if err := db.Model(&model.UserPointsAccount{}).Where("user_id = ?", user.ID).Count(&accounts).Error; err != nil {
		t.Fatal(err)
	}
	if accounts != 0 {
		t.Fatalf("detail should not create points account, got %d", accounts)
	}
}

func TestAppUserAdminAdjustPointsCreditsAccountAndLedger(t *testing.T) {
	db := appUserAdminTestDB(t)
	userID := uint(1000003)
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-adjust-credit", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.POST("/admin/app-users/:id/points-adjust", NewAppUserAdminHandler(db).AdjustPoints)
	req := httptest.NewRequest(http.MethodPost, "/admin/app-users/1000003/points-adjust", bytes.NewBufferString(`{"direction":"credit","amount":50,"remark":"客服补偿"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["balance"].(float64) != 50 {
		t.Fatalf("unexpected account: %#v", out.Data)
	}
	var ledger model.UserPointsLedger
	if err := db.Where("user_id = ? AND biz_type = ?", userID, service.PointsBizManual).First(&ledger).Error; err != nil {
		t.Fatal(err)
	}
	if ledger.ChangeAmount != 50 || ledger.BalanceAfter != 50 || !strings.Contains(ledger.Remark, "客服补偿") {
		t.Fatalf("unexpected ledger: %+v", ledger)
	}
}

func TestAppUserAdminAdjustPointsDebitsAccount(t *testing.T) {
	db := appUserAdminTestDB(t)
	userID := uint(1000004)
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-adjust-debit", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsAccount{UserID: userID, Balance: 80}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.POST("/admin/app-users/:id/points-adjust", NewAppUserAdminHandler(db).AdjustPoints)
	req := httptest.NewRequest(http.MethodPost, "/admin/app-users/1000004/points-adjust", bytes.NewBufferString(`{"direction":"debit","amount":30,"remark":"误发扣回"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["balance"].(float64) != 50 {
		t.Fatalf("unexpected account: %#v", out.Data)
	}
	var ledger model.UserPointsLedger
	if err := db.Where("user_id = ? AND biz_type = ?", userID, service.PointsBizManual).First(&ledger).Error; err != nil {
		t.Fatal(err)
	}
	if ledger.ChangeAmount != -30 || ledger.BalanceAfter != 50 {
		t.Fatalf("unexpected ledger: %+v", ledger)
	}
}

func TestAppUserAdminAdjustPointsRejectsInsufficientBalance(t *testing.T) {
	db := appUserAdminTestDB(t)
	userID := uint(1000005)
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-adjust-insufficient", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsAccount{UserID: userID, Balance: 20}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.POST("/admin/app-users/:id/points-adjust", NewAppUserAdminHandler(db).AdjustPoints)
	req := httptest.NewRequest(http.MethodPost, "/admin/app-users/1000005/points-adjust", bytes.NewBufferString(`{"direction":"debit","amount":30,"remark":"扣减"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeFail || !strings.Contains(out.Msg, "算力余额不足") {
		t.Fatalf("unexpected response: %+v", out)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != 20 {
		t.Fatalf("balance changed after rejected debit: %+v", account)
	}
}

func TestAppUserAdminExportPointsLedgers(t *testing.T) {
	db := appUserAdminTestDB(t)
	userID := uint(1000006)
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-ledger-export", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.UserPointsLedger{
		{UserID: userID, BizType: service.PointsBizVIPGift, BizID: "VIP1001", ChangeAmount: 100, BalanceAfter: 100, Remark: "会员赠送"},
		{UserID: 9999, BizType: service.PointsBizManual, BizID: "manual", ChangeAmount: 1, BalanceAfter: 1, Remark: "其他用户"},
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.POST("/admin/app-users/:id/points-ledgers/export", NewAppUserAdminHandler(db).ExportPointsLedgers)
	req := httptest.NewRequest(http.MethodPost, "/admin/app-users/1000006/points-ledgers/export", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d", resp.Code)
	}
	if got := resp.Header().Get("Content-Type"); !strings.Contains(got, "text/csv") {
		t.Fatalf("content type = %s", got)
	}
	body := resp.Body.String()
	if !strings.Contains(body, "会员赠送") || strings.Contains(body, "其他用户") {
		t.Fatalf("unexpected csv body: %s", body)
	}
}

func TestAppUserAdminListGlobalPointsLedgersFilters(t *testing.T) {
	db := appUserAdminTestDB(t)
	if err := db.Create(&[]model.UserPointsLedger{
		{UserID: 1001, BizType: service.PointsBizManual, BizID: "manual-1", ChangeAmount: 50, BalanceAfter: 50, Remark: "客服补偿"},
		{UserID: 1002, BizType: service.PointsBizAIConsume, BizID: "task-1", ChangeAmount: -5, BalanceAfter: 20, Remark: "AI生成任务扣减"},
		{UserID: 1001, BizType: service.PointsBizInvite, BizID: "invite-1", ChangeAmount: 10, BalanceAfter: 60, Remark: "邀请奖励"},
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/admin/points-ledgers", NewAppUserAdminHandler(db).ListPointsLedgers)
	req := httptest.NewRequest(http.MethodGet, "/admin/points-ledgers?userId=1001&direction=credit&keyword=邀请", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["total"].(float64) != 1 {
		t.Fatalf("unexpected total: %#v", out.Data)
	}
	records := out.Data["records"].([]any)
	if len(records) != 1 {
		t.Fatalf("records len = %d, want 1", len(records))
	}
	row := records[0].(map[string]any)
	if row["bizType"] != service.PointsBizInvite || row["userId"].(float64) != 1001 {
		t.Fatalf("unexpected row: %#v", row)
	}
}

func TestAppUserAdminExportGlobalPointsLedgers(t *testing.T) {
	db := appUserAdminTestDB(t)
	if err := db.Create(&[]model.UserPointsLedger{
		{UserID: 1001, BizType: service.PointsBizManual, BizID: "manual-1", ChangeAmount: 50, BalanceAfter: 50, Remark: "客服补偿"},
		{UserID: 1002, BizType: service.PointsBizAIConsume, BizID: "task-1", ChangeAmount: -5, BalanceAfter: 20, Remark: "AI生成任务扣减"},
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.POST("/admin/points-ledgers/export", NewAppUserAdminHandler(db).ExportGlobalPointsLedgers)
	req := httptest.NewRequest(http.MethodPost, "/admin/points-ledgers/export?direction=debit", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d", resp.Code)
	}
	body := resp.Body.String()
	if !strings.Contains(body, "AI生成任务扣减") || strings.Contains(body, "客服补偿") {
		t.Fatalf("unexpected csv body: %s", body)
	}
}

func TestAppUserAdminPointsLedgerAnomalies(t *testing.T) {
	db := appUserAdminTestDB(t)
	if err := db.Create(&[]model.UserPointsAccount{
		{UserID: 1001, Balance: -1},
		{UserID: 1002, Balance: 80, Frozen: 5},
		{UserID: 1003, Balance: 99},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.UserPointsLedger{
		{UserID: 1002, BizType: service.PointsBizManual, BizID: "manual-big", ChangeAmount: 2000, BalanceAfter: 80, Remark: "大额补偿"},
		{UserID: 1003, BizType: service.PointsBizManual, BizID: "manual-drift", ChangeAmount: 10, BalanceAfter: 90, Remark: "余额漂移"},
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/admin/points-ledgers/anomalies", NewAppUserAdminHandler(db).PointsLedgerAnomalies)
	req := httptest.NewRequest(http.MethodGet, "/admin/points-ledgers/anomalies?threshold=1000", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["negativeAccounts"].(float64) != 1 || out.Data["frozenAccounts"].(float64) != 1 || out.Data["largeChanges"].(float64) != 1 || out.Data["ledgerBalanceDrift"].(float64) != 1 {
		t.Fatalf("unexpected anomaly summary: %#v", out.Data)
	}
	drifts := out.Data["recentBalanceDrifts"].([]any)
	if len(drifts) != 1 {
		t.Fatalf("recentBalanceDrifts len = %d, want 1", len(drifts))
	}
	drift := drifts[0].(map[string]any)
	if drift["userId"].(float64) != 1003 || drift["accountBalance"].(float64) != 99 || drift["latestLedgerBalanceAfter"].(float64) != 90 || drift["delta"].(float64) != -9 {
		t.Fatalf("unexpected drift item: %#v", drift)
	}
}

func TestAppUserAdminPointsBalanceDrifts(t *testing.T) {
	db := appUserAdminTestDB(t)
	if err := db.Create(&model.UserPointsAccount{UserID: 1007, Balance: 25}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsLedger{UserID: 1007, BizType: service.PointsBizManual, BizID: "manual-drift", ChangeAmount: 10, BalanceAfter: 30, Remark: "余额漂移"}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/admin/points-ledgers/balance-drifts", NewAppUserAdminHandler(db).PointsBalanceDrifts)
	req := httptest.NewRequest(http.MethodGet, "/admin/points-ledgers/balance-drifts?limit=5", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	var detail struct {
		Code string           `json:"code"`
		Msg  string           `json:"msg"`
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", detail.Code, detail.Msg)
	}
	if len(detail.Data) != 1 {
		t.Fatalf("items len = %d, want 1", len(detail.Data))
	}
	item := detail.Data[0]
	if item["userId"].(float64) != 1007 || item["delta"].(float64) != 5 {
		t.Fatalf("unexpected item: %#v", item)
	}
}

func TestAppUserAdminReconcilePointsBalance(t *testing.T) {
	db := appUserAdminTestDB(t)
	if err := db.Create(&model.UserPointsAccount{UserID: 1008, Balance: 25}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsLedger{UserID: 1008, BizType: service.PointsBizManual, BizID: "manual-drift", ChangeAmount: 10, BalanceAfter: 30, Remark: "余额漂移"}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.POST("/admin/points-ledgers/balance-drifts/:userId/reconcile", NewAppUserAdminHandler(db).ReconcilePointsBalance)
	req := httptest.NewRequest(http.MethodPost, "/admin/points-ledgers/balance-drifts/1008/reconcile", bytes.NewBufferString(`{"remark":"按最新流水修复"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["beforeBalance"].(float64) != 25 || out.Data["afterBalance"].(float64) != 30 || out.Data["delta"].(float64) != 5 {
		t.Fatalf("unexpected reconcile result: %#v", out.Data)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", 1008).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != 30 {
		t.Fatalf("account balance = %d, want 30", account.Balance)
	}
	var ledger model.UserPointsLedger
	if err := db.Where("user_id = ? AND biz_type = ?", 1008, service.PointsBizReconcile).First(&ledger).Error; err != nil {
		t.Fatal(err)
	}
	if ledger.ChangeAmount != 5 || ledger.BalanceAfter != 30 || !strings.Contains(ledger.Remark, "按最新流水修复") {
		t.Fatalf("unexpected reconcile ledger: %+v", ledger)
	}
}

func appUserAdminTestDB(t *testing.T) *gorm.DB {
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
		&model.UserPointsLedger{},
		&model.VIPPlan{},
		&model.VIPOrder{},
		&model.UserMembership{},
		&model.AITask{},
		&model.UserAsset{},
		&model.UserFavorite{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedAppUserAdminDetail(t *testing.T, db *gorm.DB, userID uint) {
	t.Helper()
	now := time.Now()
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-detail", Nickname: "Detail User", Status: model.AppUserStatusEnabled, LastLoginAt: &now}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsAccount{UserID: userID, Balance: 120, Frozen: 5}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsLedger{UserID: userID, BizType: "vip_gift", BizID: "VIP1001", ChangeAmount: 120, BalanceAfter: 120, Remark: "会员赠送"}).Error; err != nil {
		t.Fatal(err)
	}
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Points: 120, DurationDays: 31, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{OrderNo: "VIP1001", UserID: userID, PlanID: plan.ID, PayChannel: "mock", AmountCents: 990, Status: model.VIPOrderStatusPaid, PaidAt: &now}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserMembership{UserID: userID, Level: "vip", PlanID: plan.ID, StartedAt: now, ExpireAt: now.AddDate(0, 1, 0), Status: model.MembershipStatusActive}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AITask{UserID: userID, TaskType: model.TaskTypeImageGen, Status: model.TaskStatusSucceeded, ResultURL: "https://cdn.example.com/a.png"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AITask{UserID: userID, TaskType: model.TaskTypeTextGen, Status: model.TaskStatusFailed, ErrorMsg: "failed"}).Error; err != nil {
		t.Fatal(err)
	}
	asset := model.UserAsset{UserID: userID, AssetType: model.AssetTypeImage, SourceType: model.AssetSourceAITask, SourceID: 1, Title: "作品", URL: "https://cdn.example.com/a.png", Visibility: model.AssetVisibilityPrivate}
	if err := db.Create(&asset).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserFavorite{UserID: userID, TargetType: model.FavoriteTargetAsset, TargetID: asset.ID}).Error; err != nil {
		t.Fatal(err)
	}
}
