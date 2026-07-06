package service

import (
	"testing"
	"time"
)

func TestAuditLogCleanupWorkerUsesSettingRetention(t *testing.T) {
	db := auditLogServiceTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	oldLog := seedServiceAuditLogAt(t, db, "old", now.AddDate(0, 0, -12))
	recentLog := seedServiceAuditLogAt(t, db, "recent", now.AddDate(0, 0, -5))
	setting := NewSettingService(db)
	if err := setting.Save(SettingGroupSystem, struct {
		AuditRetentionDays int `json:"auditRetentionDays"`
	}{AuditRetentionDays: 10}, 1, "tester"); err != nil {
		t.Fatal(err)
	}

	worker := &auditLogCleanupWorker{
		auditSvc:   NewAuditLogService(db),
		settingSvc: setting,
		interval:   time.Hour,
		now:        func() time.Time { return now },
	}
	worker.cleanupOnce()

	assertAuditLogMissing(t, db, oldLog.ID)
	assertAuditLogExists(t, db, recentLog.ID)
}
