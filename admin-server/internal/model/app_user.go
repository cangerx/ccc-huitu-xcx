package model

import "time"

const (
	AppUserStatusEnabled  = "1"
	AppUserStatusDisabled = "2"

	AppAuthProviderWechat = "wechat"
	AppAuthProviderMock   = "mock"
)

// AppUser 是小程序 C 端用户账号域，不参与后台 RBAC。
type AppUser struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	OpenID      string     `gorm:"column:openid;uniqueIndex;size:128" json:"openid"`
	UnionID     string     `gorm:"column:unionid;index;size:128" json:"unionid"`
	Phone       string     `gorm:"size:32;index" json:"phone"`
	Nickname    string     `gorm:"size:64" json:"nickname"`
	Avatar      string     `gorm:"size:255" json:"avatar"`
	Gender      string     `gorm:"size:8" json:"gender"`
	Status      string     `gorm:"size:8;default:1;index" json:"status"`
	LastLoginAt *time.Time `json:"lastLoginAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

func (AppUser) TableName() string {
	return "app_user"
}

type AppUserAuth struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	UserID             uint      `gorm:"index;not null" json:"userId"`
	Provider           string    `gorm:"uniqueIndex:idx_app_auth_provider;size:32;not null" json:"provider"`
	ProviderUserID     string    `gorm:"uniqueIndex:idx_app_auth_provider;size:128;not null" json:"providerUserId"`
	CredentialSnapshot string    `gorm:"type:text" json:"credentialSnapshot"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

func (AppUserAuth) TableName() string {
	return "app_user_auth"
}
