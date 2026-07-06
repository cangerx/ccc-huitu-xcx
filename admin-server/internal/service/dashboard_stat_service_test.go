package service

import (
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

func TestDashboardStatServiceRefreshDayUpsertsDailyMetrics(t *testing.T) {
	db := dashboardStatTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	day := time.Date(2026, 7, 4, 8, 0, 0, 0, time.UTC)
	seedDashboardStatRows(t, db, day)

	svc := NewDashboardStatService(db)
	svc.now = func() time.Time { return now }
	stat, err := svc.RefreshDay(day)
	if err != nil {
		t.Fatal(err)
	}
	if stat.StatDate.Format("2006-01-02") != "2026-07-04" {
		t.Fatalf("stat date = %s", stat.StatDate)
	}
	if stat.NewUsers != 2 || stat.PaidOrders != 2 || stat.GrossRevenueCents != 2980 || stat.RefundCents != 1990 || stat.RevenueCents != 990 {
		t.Fatalf("unexpected payment/user stat: %+v", stat)
	}
	if stat.AITasks != 3 || stat.AISuccessTasks != 1 || stat.AIFailedTasks != 1 || stat.ProviderCost != 1.75 || stat.AvgLatencyMS != 150 || stat.FeedbackNew != 1 {
		t.Fatalf("unexpected ai/feed stat: %+v", stat)
	}

	if err := db.Create(&model.AppUser{OpenID: "openid-3", Status: model.AppUserStatusEnabled, CreatedAt: day.Add(5 * time.Hour)}).Error; err != nil {
		t.Fatal(err)
	}
	stat, err = svc.RefreshDay(day)
	if err != nil {
		t.Fatal(err)
	}
	if stat.NewUsers != 3 {
		t.Fatalf("expected refresh to update existing daily stat, got %+v", stat)
	}
	var count int64
	if err := db.Model(&model.DashboardDailyStat{}).Where("stat_date = ?", stat.StatDate).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one stat row after upsert, got %d", count)
	}
}

func TestDashboardStatServiceTrendsUsesCachedHistoryAndRealtimeToday(t *testing.T) {
	db := dashboardStatTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	yesterday := now.AddDate(0, 0, -1)
	if err := db.Create(&model.DashboardDailyStat{
		StatDate:          beginningOfDay(yesterday),
		NewUsers:          9,
		PaidOrders:        8,
		GrossRevenueCents: 700,
		RefundCents:       200,
		RevenueCents:      500,
		AITasks:           6,
		AISuccessTasks:    5,
		ProviderCost:      4.5,
		CalculatedAt:      now.Add(-time.Hour),
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AppUser{OpenID: "today-openid", Status: model.AppUserStatusEnabled, CreatedAt: now.Add(-time.Hour)}).Error; err != nil {
		t.Fatal(err)
	}

	svc := NewDashboardStatService(db)
	svc.now = func() time.Time { return now }
	items, err := svc.Trends(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("items len = %d", len(items))
	}
	if items[0].Date != "2026-07-04" || items[0].NewUsers != 9 || items[0].RevenueCents != 500 {
		t.Fatalf("expected cached yesterday stat, got %+v", items[0])
	}
	if items[1].Date != "2026-07-05" || items[1].NewUsers != 1 {
		t.Fatalf("expected realtime today stat, got %+v", items[1])
	}
}

func dashboardStatTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.AppUser{},
		&model.VIPOrder{},
		&model.AITask{},
		&model.ProviderCallLog{},
		&model.UserFeedback{},
		&model.DashboardDailyStat{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedDashboardStatRows(t *testing.T, db *gorm.DB, day time.Time) {
	t.Helper()
	begin := beginningOfDay(day)
	if err := db.Create(&[]model.AppUser{
		{OpenID: "openid-1", Status: model.AppUserStatusEnabled, CreatedAt: begin.Add(time.Hour)},
		{OpenID: "openid-2", Status: model.AppUserStatusEnabled, CreatedAt: begin.Add(2 * time.Hour)},
		{OpenID: "openid-out", Status: model.AppUserStatusEnabled, CreatedAt: begin.AddDate(0, 0, 1)},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.VIPOrder{
		{OrderNo: "VIP1", UserID: 1, PlanID: 1, AmountCents: 990, Status: model.VIPOrderStatusPaid, PaidAt: timePtr(begin.Add(time.Hour))},
		{OrderNo: "VIP2", UserID: 2, PlanID: 1, AmountCents: 1990, Status: model.VIPOrderStatusPaid, RefundStatus: model.VIPRefundStatusRefunded, RefundAmount: 1990, PaidAt: timePtr(begin.Add(2 * time.Hour))},
		{OrderNo: "VIP3", UserID: 3, PlanID: 1, AmountCents: 2990, Status: model.VIPOrderStatusPending},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.AITask{
		{UserID: 1, TaskType: model.TaskTypeTextGen, Status: model.TaskStatusSucceeded, CreatedAt: begin.Add(time.Hour)},
		{UserID: 1, TaskType: model.TaskTypeTextGen, Status: model.TaskStatusFailed, CreatedAt: begin.Add(2 * time.Hour)},
		{UserID: 1, TaskType: model.TaskTypeTextGen, Status: model.TaskStatusPending, CreatedAt: begin.Add(3 * time.Hour)},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.ProviderCallLog{
		{TaskID: 1, ProviderID: 1, ChannelType: model.ChannelOfficial, LatencyMS: 100, ActualCost: 0.5, Success: true, CreatedAt: begin.Add(time.Hour)},
		{TaskID: 2, ProviderID: 1, ChannelType: model.ChannelOfficial, LatencyMS: 200, ActualCost: 1.25, Success: false, CreatedAt: begin.Add(2 * time.Hour)},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserFeedback{UserID: 1, Content: "反馈", Status: model.FeedbackStatusPending, CreatedAt: begin.Add(time.Hour)}).Error; err != nil {
		t.Fatal(err)
	}
}

func timePtr(t time.Time) *time.Time {
	return &t
}
