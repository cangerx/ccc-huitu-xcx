package model

import "time"

const (
	FeedbackStatusPending = "pending"
	FeedbackStatusHandled = "handled"

	InviteRewardPending = "pending"
	InviteRewardGranted = "granted"
	InviteRewardBlocked = "blocked"
)

type UserFeedback struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"index;not null" json:"userId"`
	Content   string     `gorm:"type:text;not null" json:"content"`
	Images    string     `gorm:"type:text" json:"images"`
	Contact   string     `gorm:"size:128" json:"contact"`
	Status    string     `gorm:"size:16;index" json:"status"`
	Reply     string     `gorm:"type:text" json:"reply"`
	HandledBy uint       `json:"handledBy"`
	HandledAt *time.Time `json:"handledAt"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

func (UserFeedback) TableName() string {
	return "user_feedback"
}

type InviteRelation struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	InviterID         uint      `gorm:"index;not null" json:"inviterId"`
	InviteeID         uint      `gorm:"uniqueIndex;not null" json:"inviteeId"`
	InviteCode        string    `gorm:"size:32;index;not null" json:"inviteCode"`
	BindIP            string    `gorm:"column:bind_ip;size:64;index" json:"bindIp"`
	DeviceFingerprint string    `gorm:"column:device_fingerprint;size:128;index" json:"deviceFingerprint"`
	RewardStatus      string    `gorm:"size:16;index" json:"rewardStatus"`
	RewardBlockReason string    `gorm:"size:128" json:"rewardBlockReason"`
	CreatedAt         time.Time `json:"createdAt"`
}

func (InviteRelation) TableName() string {
	return "invite_relation"
}

type InviteRewardRule struct {
	ID                         uint      `gorm:"primaryKey" json:"id"`
	Name                       string    `gorm:"uniqueIndex;size:64;not null" json:"name"`
	RewardPoints               int64     `gorm:"default:0" json:"rewardPoints"`
	BindWindowDays             int       `gorm:"column:bind_window_days;default:7" json:"bindWindowDays"`
	DailyRewardLimit           int       `gorm:"column:daily_reward_limit;default:20" json:"dailyRewardLimit"`
	DailyIPRewardLimit         int       `gorm:"column:daily_ip_reward_limit;default:5" json:"dailyIpRewardLimit"`
	DailyDeviceRewardLimit     int       `gorm:"column:daily_device_reward_limit;default:3" json:"dailyDeviceRewardLimit"`
	DailyPayerAccountLimit     int       `gorm:"column:daily_payer_account_limit;default:2" json:"dailyPayerAccountLimit"`
	BlockedIPs                 string    `gorm:"column:blocked_ips;type:text" json:"blockedIps"`
	BlockedUserIDs             string    `gorm:"column:blocked_user_ids;type:text" json:"blockedUserIds"`
	BlockedPhones              string    `gorm:"column:blocked_phones;type:text" json:"blockedPhones"`
	BlockedDeviceFingerprints  string    `gorm:"column:blocked_device_fingerprints;type:text" json:"blockedDeviceFingerprints"`
	BlockedPayerAccounts       string    `gorm:"column:blocked_payer_accounts;type:text" json:"blockedPayerAccounts"`
	BlockSamePhone             bool      `gorm:"column:block_same_phone;default:true" json:"blockSamePhone"`
	BlockSamePayerAccount      bool      `gorm:"column:block_same_payer_account;default:true" json:"blockSamePayerAccount"`
	RequireInviterPaidVIPOrder bool      `gorm:"column:require_inviter_paid_vip_order;default:false" json:"requireInviterPaidVipOrder"`
	Enabled                    bool      `gorm:"default:true" json:"enabled"`
	CreatedAt                  time.Time `json:"createdAt"`
	UpdatedAt                  time.Time `json:"updatedAt"`
}

func (InviteRewardRule) TableName() string {
	return "invite_reward_rule"
}
