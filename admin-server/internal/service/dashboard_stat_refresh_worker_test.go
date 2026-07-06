package service

import (
	"testing"
	"time"

	"ai-xcx-admin/internal/model"
)

func TestDashboardStatRefreshWorkerRefreshesHistoryOnly(t *testing.T) {
	db := dashboardStatTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	yesterday := now.AddDate(0, 0, -1)
	if err := db.Create(&model.AppUser{
		OpenID:    "history-openid",
		Status:    model.AppUserStatusEnabled,
		CreatedAt: beginningOfDay(yesterday).Add(time.Hour),
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AppUser{
		OpenID:    "today-openid",
		Status:    model.AppUserStatusEnabled,
		CreatedAt: beginningOfDay(now).Add(time.Hour),
	}).Error; err != nil {
		t.Fatal(err)
	}

	worker := &dashboardStatRefreshWorker{
		statSvc:  NewDashboardStatService(db),
		interval: time.Hour,
		now:      func() time.Time { return now },
	}
	worker.refreshOnce()

	var history model.DashboardDailyStat
	if err := db.Where("stat_date = ?", beginningOfDay(yesterday)).First(&history).Error; err != nil {
		t.Fatal(err)
	}
	if history.NewUsers != 1 {
		t.Fatalf("history new users = %d, want 1", history.NewUsers)
	}
	var todayCount int64
	if err := db.Model(&model.DashboardDailyStat{}).Where("stat_date = ?", beginningOfDay(now)).Count(&todayCount).Error; err != nil {
		t.Fatal(err)
	}
	if todayCount != 0 {
		t.Fatalf("expected today to stay realtime and uncached, got %d cached rows", todayCount)
	}
}
