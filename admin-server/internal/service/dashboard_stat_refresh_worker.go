package service

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"
)

const DashboardStatRefreshInterval = 24 * time.Hour

func StartDashboardStatRefreshWorker(ctx context.Context, db *gorm.DB) {
	worker := &dashboardStatRefreshWorker{
		statSvc:  NewDashboardStatService(db),
		interval: DashboardStatRefreshInterval,
		now:      time.Now,
	}
	go worker.run(ctx)
}

type dashboardStatRefreshWorker struct {
	statSvc  *DashboardStatService
	interval time.Duration
	now      func() time.Time
}

func (w *dashboardStatRefreshWorker) run(ctx context.Context) {
	w.refreshOnce()
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.refreshOnce()
		}
	}
}

func (w *dashboardStatRefreshWorker) refreshOnce() {
	now := w.now()
	today := beginningOfDay(now)
	start := today.AddDate(0, 0, -(DashboardTrendMaxDays - 1))
	days := DashboardTrendMaxDays - 1
	if days < 1 {
		return
	}
	w.statSvc.now = w.now
	stats, err := w.statSvc.RefreshRange(start, days)
	if err != nil {
		log.Printf("dashboard stat refresh failed: %v", err)
		return
	}
	log.Printf("dashboard stat refresh days=%d start=%s end=%s", len(stats), start.Format("2006-01-02"), today.AddDate(0, 0, -1).Format("2006-01-02"))
}
