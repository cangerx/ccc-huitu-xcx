package model

import "time"

type SystemSetting struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	GroupKey    string    `gorm:"size:64;uniqueIndex:idx_setting_key" json:"groupKey"`
	SettingKey  string    `gorm:"size:128;uniqueIndex:idx_setting_key" json:"settingKey"`
	ValueJSON   string    `gorm:"type:longtext" json:"valueJson"`
	Encrypted   bool      `gorm:"default:false" json:"encrypted"`
	Description string    `gorm:"size:255" json:"description"`
	UpdatedBy   string    `gorm:"size:64" json:"updatedBy"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (SystemSetting) TableName() string {
	return "sys_setting"
}

type SystemSettingAudit struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	GroupKey       string    `gorm:"size:64;index" json:"groupKey"`
	SettingKey     string    `gorm:"size:128;index" json:"settingKey"`
	OldValueMasked string    `gorm:"type:longtext" json:"oldValueMasked"`
	NewValueMasked string    `gorm:"type:longtext" json:"newValueMasked"`
	OperatorID     uint      `gorm:"index" json:"operatorId"`
	OperatorName   string    `gorm:"size:64" json:"operatorName"`
	CreatedAt      time.Time `json:"createdAt"`
}

func (SystemSettingAudit) TableName() string {
	return "sys_setting_audit"
}
