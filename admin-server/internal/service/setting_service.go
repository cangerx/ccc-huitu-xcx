package service

import (
	"encoding/json"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"

	"ai-xcx-admin/internal/model"
)

const (
	SettingGroupMiniapp = "miniapp"
	SettingGroupPayment = "payment"
	SettingGroupSystem  = "system"
	SettingKeyConfig    = "config"
)

type SettingService struct {
	db *gorm.DB
}

func NewSettingService(db *gorm.DB) *SettingService {
	return &SettingService{db: db}
}

func (s *SettingService) Get(groupKey string, out any) (bool, error) {
	var setting model.SystemSetting
	err := s.db.Session(&gorm.Session{Logger: s.db.Logger.LogMode(logger.Silent)}).
		Where("group_key = ? AND setting_key = ?", groupKey, SettingKeyConfig).
		Take(&setting).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || isSettingTableMissing(err) {
			return false, nil
		}
		return false, err
	}
	if strings.TrimSpace(setting.ValueJSON) == "" {
		return true, nil
	}
	if err := json.Unmarshal([]byte(setting.ValueJSON), out); err != nil {
		return false, err
	}
	return true, nil
}

func isSettingTableMissing(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no such table") ||
		strings.Contains(msg, "doesn't exist") ||
		strings.Contains(msg, "unknown table")
}

func (s *SettingService) Save(groupKey string, value any, operatorID uint, operatorName string) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		var old model.SystemSetting
		err := tx.Where("group_key = ? AND setting_key = ?", groupKey, SettingKeyConfig).First(&old).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return err
		}

		setting := model.SystemSetting{
			GroupKey:    groupKey,
			SettingKey:  SettingKeyConfig,
			ValueJSON:   string(raw),
			Description: groupKey + " configuration",
			UpdatedBy:   operatorName,
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "group_key"}, {Name: "setting_key"}},
			DoUpdates: clause.AssignmentColumns([]string{"value_json", "description", "updated_by", "updated_at"}),
		}).Create(&setting).Error; err != nil {
			return err
		}

		return tx.Create(&model.SystemSettingAudit{
			GroupKey:       groupKey,
			SettingKey:     SettingKeyConfig,
			OldValueMasked: maskSettingAuditJSON(old.ValueJSON),
			NewValueMasked: maskSettingAuditJSON(string(raw)),
			OperatorID:     operatorID,
			OperatorName:   operatorName,
		}).Error
	})
}

func maskSettingAuditJSON(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	var payload any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return raw
	}
	masked := maskSettingAuditValue(payload)
	out, err := json.Marshal(masked)
	if err != nil {
		return raw
	}
	return string(out)
}

func maskSettingAuditValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(v))
		for key, item := range v {
			if isSettingSensitiveKey(key) {
				if strings.TrimSpace(toSettingString(item)) == "" {
					result[key] = ""
				} else {
					result[key] = "***"
				}
				continue
			}
			result[key] = maskSettingAuditValue(item)
		}
		return result
	case []any:
		result := make([]any, 0, len(v))
		for _, item := range v {
			result = append(result, maskSettingAuditValue(item))
		}
		return result
	default:
		return value
	}
}

func isSettingSensitiveKey(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(key), "_", ""), "-", ""))
	return strings.Contains(normalized, "secret") ||
		strings.Contains(normalized, "accesskey") ||
		strings.Contains(normalized, "keypem") ||
		strings.Contains(normalized, "apikey") ||
		strings.Contains(normalized, "apiv3key") ||
		strings.Contains(normalized, "privatekey") ||
		strings.Contains(normalized, "publickey") ||
		strings.Contains(normalized, "certificate")
}

func toSettingString(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	raw, _ := json.Marshal(value)
	return string(raw)
}
