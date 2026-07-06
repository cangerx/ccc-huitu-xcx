package model

import "time"

const (
	VIPOrderStatusPending = "pending"
	VIPOrderStatusPaid    = "paid"
	VIPOrderStatusClosed  = "closed"

	VIPRefundStatusNone     = "none"
	VIPRefundStatusPending  = "pending"
	VIPRefundStatusRefunded = "refunded"
	VIPRefundStatusFailed   = "failed"

	MembershipStatusActive  = "active"
	MembershipStatusExpired = "expired"
)

// VIPOrder 记录 C 端会员购买订单。
type VIPOrder struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	OrderNo       string     `gorm:"uniqueIndex;size:64;not null" json:"orderNo"`
	UserID        uint       `gorm:"index;not null" json:"userId"`
	PlanID        uint       `gorm:"index;not null" json:"planId"`
	PayChannel    string     `gorm:"size:32" json:"payChannel"`
	AmountCents   int64      `gorm:"default:0" json:"amountCents"`
	Status        string     `gorm:"size:16;index" json:"status"`
	TransactionID string     `gorm:"size:128" json:"transactionId"`
	PayerAccount  string     `gorm:"size:128;index" json:"payerAccount"`
	RefundStatus  string     `gorm:"size:16;default:none;index" json:"refundStatus"`
	RefundNo      string     `gorm:"size:64;index" json:"refundNo"`
	RefundID      string     `gorm:"size:128" json:"refundId"`
	RefundAmount  int64      `gorm:"default:0" json:"refundAmountCents"`
	RefundReason  string     `gorm:"size:255" json:"refundReason"`
	PaidAt        *time.Time `json:"paidAt"`
	RefundedAt    *time.Time `json:"refundedAt"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`

	Plan *VIPPlan `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
}

func (VIPOrder) TableName() string {
	return "vip_order"
}

// UserMembership 是用户当前会员权益。每个用户保留一条最新权益记录。
type UserMembership struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"uniqueIndex;not null" json:"userId"`
	Level     string    `gorm:"size:32;index" json:"level"`
	PlanID    uint      `gorm:"index" json:"planId"`
	StartedAt time.Time `json:"startedAt"`
	ExpireAt  time.Time `gorm:"index" json:"expireAt"`
	Status    string    `gorm:"size:16;index" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Plan *VIPPlan `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
}

func (UserMembership) TableName() string {
	return "user_membership"
}
