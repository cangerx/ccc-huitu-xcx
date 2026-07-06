package model

import "time"

type AdminAuditLog struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	AdminUserID   uint      `gorm:"index" json:"adminUserId"`
	AdminUserName string    `gorm:"size:64;index" json:"adminUserName"`
	Action        string    `gorm:"size:32;index" json:"action"`
	ResourceType  string    `gorm:"size:64;index" json:"resourceType"`
	ResourceID    string    `gorm:"size:64" json:"resourceId"`
	RequestPath   string    `gorm:"size:255;index" json:"requestPath"`
	RequestMethod string    `gorm:"size:16;index" json:"requestMethod"`
	RequestBody   string    `gorm:"type:text" json:"requestBody"`
	IP            string    `gorm:"size:64" json:"ip"`
	UserAgent     string    `gorm:"size:255" json:"userAgent"`
	CreatedAt     time.Time `json:"createdAt"`
}

func (AdminAuditLog) TableName() string {
	return "admin_audit_log"
}
