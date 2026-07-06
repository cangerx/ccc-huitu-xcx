package service

import (
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

func TestAuditLogCleanupDeletesOnlyExpiredRecords(t *testing.T) {
	db := auditLogServiceTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	oldLog := seedServiceAuditLogAt(t, db, "old", now.AddDate(0, 0, -40))
	recentLog := seedServiceAuditLogAt(t, db, "recent", now.AddDate(0, 0, -3))

	result, err := NewAuditLogService(db).Cleanup(30, now)
	if err != nil {
		t.Fatal(err)
	}
	if result.Deleted != 1 || result.RetentionDays != 30 {
		t.Fatalf("unexpected result: %+v", result)
	}
	assertAuditLogMissing(t, db, oldLog.ID)
	assertAuditLogExists(t, db, recentLog.ID)
}

func TestAuditRetentionDaysFromSettings(t *testing.T) {
	db := auditLogServiceTestDB(t)
	setting := NewSettingService(db)
	if err := setting.Save(SettingGroupSystem, struct {
		AuditRetentionDays int `json:"auditRetentionDays"`
	}{AuditRetentionDays: 45}, 1, "tester"); err != nil {
		t.Fatal(err)
	}

	if got := AuditRetentionDaysFromSettings(setting); got != 45 {
		t.Fatalf("retention days = %d, want 45", got)
	}
}

func TestAuditRetentionDaysFromSettingsEnforcesMinimum(t *testing.T) {
	db := auditLogServiceTestDB(t)
	setting := NewSettingService(db)
	if err := setting.Save(SettingGroupSystem, struct {
		AuditRetentionDays int `json:"auditRetentionDays"`
	}{AuditRetentionDays: 3}, 1, "tester"); err != nil {
		t.Fatal(err)
	}

	if got := AuditRetentionDaysFromSettings(setting); got != MinAuditRetentionDays {
		t.Fatalf("retention days = %d, want %d", got, MinAuditRetentionDays)
	}
}

func auditLogServiceTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.AdminAuditLog{}, &model.SystemSetting{}, &model.SystemSettingAudit{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedServiceAuditLogAt(t *testing.T, db *gorm.DB, name string, createdAt time.Time) model.AdminAuditLog {
	t.Helper()
	log := model.AdminAuditLog{
		AdminUserID:   1,
		AdminUserName: name,
		Action:        "POST",
		ResourceType:  "admin/test",
		RequestPath:   "/admin/test",
		RequestMethod: "POST",
		CreatedAt:     createdAt,
	}
	if err := db.Create(&log).Error; err != nil {
		t.Fatal(err)
	}
	return log
}

func assertAuditLogExists(t *testing.T, db *gorm.DB, id uint) {
	t.Helper()
	var count int64
	if err := db.Model(&model.AdminAuditLog{}).Where("id = ?", id).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("audit log %d should exist", id)
	}
}

func assertAuditLogMissing(t *testing.T, db *gorm.DB, id uint) {
	t.Helper()
	var count int64
	if err := db.Model(&model.AdminAuditLog{}).Where("id = ?", id).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("audit log %d should be deleted", id)
	}
}
