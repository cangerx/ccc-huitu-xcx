package service

import (
	"time"

	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

const (
	DefaultAuditRetentionDays = 180
	MinAuditRetentionDays     = 7
)

type AuditLogService struct {
	db *gorm.DB
}

func NewAuditLogService(db *gorm.DB) *AuditLogService {
	return &AuditLogService{db: db}
}

type AuditLogCleanupResult struct {
	Deleted       int64     `json:"deleted"`
	RetentionDays int       `json:"retentionDays"`
	Before        time.Time `json:"before"`
}

func (s *AuditLogService) Cleanup(retentionDays int, now time.Time) (*AuditLogCleanupResult, error) {
	retentionDays = NormalizeAuditRetentionDays(retentionDays)
	cutoff := now.AddDate(0, 0, -retentionDays)
	result := s.db.Where("created_at < ?", cutoff).Delete(&model.AdminAuditLog{})
	if result.Error != nil {
		return nil, result.Error
	}
	return &AuditLogCleanupResult{
		Deleted:       result.RowsAffected,
		RetentionDays: retentionDays,
		Before:        cutoff,
	}, nil
}

func NormalizeAuditRetentionDays(days int) int {
	if days <= 0 {
		return DefaultAuditRetentionDays
	}
	if days < MinAuditRetentionDays {
		return MinAuditRetentionDays
	}
	return days
}

func AuditRetentionDaysFromSettings(settingSvc *SettingService) int {
	payload := struct {
		AuditRetentionDays int `json:"auditRetentionDays"`
	}{AuditRetentionDays: DefaultAuditRetentionDays}
	if settingSvc == nil {
		return payload.AuditRetentionDays
	}
	_, _ = settingSvc.Get(SettingGroupSystem, &payload)
	return NormalizeAuditRetentionDays(payload.AuditRetentionDays)
}
