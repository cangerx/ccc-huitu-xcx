package model

import "time"

const (
	AssetTypeText  = "text"
	AssetTypeImage = "image"
	AssetTypeVideo = "video"
	AssetTypeAudio = "audio"

	AssetSourceAITask      = "ai_task"
	AssetSourceAITaskSuite = "ai_task_suite"
	AssetSourceUpload      = "upload"

	AssetVisibilityPrivate = "private"

	AssetAuditPending  = "pending"
	AssetAuditApproved = "approved"
	AssetAuditRejected = "rejected"

	FavoriteTargetAsset = "asset"
)

type UserAsset struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	UserID      uint       `gorm:"index;not null" json:"userId"`
	AssetType   string     `gorm:"size:32;index" json:"assetType"`
	SourceType  string     `gorm:"uniqueIndex:idx_asset_source;size:32;index" json:"sourceType"`
	SourceID    uint       `gorm:"uniqueIndex:idx_asset_source;index" json:"sourceId"`
	Title       string     `gorm:"size:255" json:"title"`
	URL         string     `gorm:"type:text" json:"url"`
	ThumbURL    string     `gorm:"type:text" json:"thumbUrl"`
	Metadata    string     `gorm:"type:text" json:"metadata"`
	Visibility  string     `gorm:"size:16;default:private" json:"visibility"`
	AuditStatus string     `gorm:"size:16;default:pending;index" json:"auditStatus"`
	AuditRemark string     `gorm:"size:255" json:"auditRemark"`
	AuditedAt   *time.Time `json:"auditedAt"`
	AuditedBy   uint       `json:"auditedBy"`
	DeletedAt   *time.Time `gorm:"index" json:"deletedAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`

	FavoriteID uint `gorm:"-" json:"favoriteId,omitempty"`
}

func (UserAsset) TableName() string {
	return "user_asset"
}

type UserFavorite struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"uniqueIndex:idx_user_fav_target;not null" json:"userId"`
	TargetType string    `gorm:"uniqueIndex:idx_user_fav_target;size:32;not null" json:"targetType"`
	TargetID   uint      `gorm:"uniqueIndex:idx_user_fav_target;not null" json:"targetId"`
	CreatedAt  time.Time `json:"createdAt"`

	Asset *UserAsset `gorm:"-" json:"asset,omitempty"`
}

func (UserFavorite) TableName() string {
	return "user_favorite"
}
