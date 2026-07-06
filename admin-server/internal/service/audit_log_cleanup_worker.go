package service

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"
)

const AuditLogCleanupInterval = 24 * time.Hour

func StartAuditLogCleanupWorker(ctx context.Context, db *gorm.DB, settingSvc *SettingService) {
	worker := &auditLogCleanupWorker{
		auditSvc:   NewAuditLogService(db),
		settingSvc: settingSvc,
		interval:   AuditLogCleanupInterval,
		now:        time.Now,
	}
	go worker.run(ctx)
}

type auditLogCleanupWorker struct {
	auditSvc   *AuditLogService
	settingSvc *SettingService
	interval   time.Duration
	now        func() time.Time
}

func (w *auditLogCleanupWorker) run(ctx context.Context) {
	w.cleanupOnce()
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.cleanupOnce()
		}
	}
}

func (w *auditLogCleanupWorker) cleanupOnce() {
	retentionDays := AuditRetentionDaysFromSettings(w.settingSvc)
	result, err := w.auditSvc.Cleanup(retentionDays, w.now())
	if err != nil {
		log.Printf("audit log auto cleanup failed: %v", err)
		return
	}
	if result.Deleted > 0 {
		log.Printf("audit log auto cleanup deleted=%d retentionDays=%d before=%s", result.Deleted, result.RetentionDays, result.Before.Format(time.RFC3339))
	}
}
