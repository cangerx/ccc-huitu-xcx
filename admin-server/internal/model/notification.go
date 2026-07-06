package model

import "time"

const (
	NotificationTypeFeedbackReply = "feedback_reply"

	NotificationExternalChannelWechatSubscribe = "wechat_subscribe"

	NotificationExternalStatusSent    = "sent"
	NotificationExternalStatusFailed  = "failed"
	NotificationExternalStatusSkipped = "skipped"
)

type UserNotification struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	UserID          uint       `gorm:"index;not null" json:"userId"`
	Type            string     `gorm:"size:32;index;not null" json:"type"`
	Title           string     `gorm:"size:128;not null" json:"title"`
	Content         string     `gorm:"type:text" json:"content"`
	Link            string     `gorm:"size:255" json:"link"`
	SourceType      string     `gorm:"size:32;index" json:"sourceType"`
	SourceID        uint       `gorm:"index" json:"sourceId"`
	ReadAt          *time.Time `gorm:"index" json:"readAt"`
	ExternalChannel string     `gorm:"size:32;index" json:"externalChannel"`
	ExternalStatus  string     `gorm:"size:16;index" json:"externalStatus"`
	ExternalError   string     `gorm:"size:255" json:"externalError"`
	ExternalSentAt  *time.Time `json:"externalSentAt"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

func (UserNotification) TableName() string {
	return "user_notification"
}
