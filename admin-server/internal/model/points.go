package model

import "time"

// UserPointsAccount 是 C 端统一算力账户。sys_user.points 仅作为管理端兼容展示字段。
type UserPointsAccount struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"uniqueIndex;not null" json:"userId"`
	Balance   int64     `gorm:"default:0" json:"balance"`
	Frozen    int64     `gorm:"default:0" json:"frozen"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (UserPointsAccount) TableName() string {
	return "user_points_account"
}

// UserPointsLedger 记录算力充值、扣减、退款等账户变动流水。
type UserPointsLedger struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index;not null" json:"userId"`
	BizType      string    `gorm:"size:32;index" json:"bizType"`
	BizID        string    `gorm:"size:64;index" json:"bizId"`
	ChangeAmount int64     `json:"changeAmount"`
	BalanceAfter int64     `json:"balanceAfter"`
	Remark       string    `gorm:"size:255" json:"remark"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (UserPointsLedger) TableName() string {
	return "user_points_ledger"
}
