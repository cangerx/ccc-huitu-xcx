package model

import "time"

// DashboardDailyStat stores precomputed day-level metrics for the admin dashboard.
type DashboardDailyStat struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	StatDate          time.Time `gorm:"type:date;uniqueIndex;not null" json:"statDate"`
	NewUsers          int64     `gorm:"default:0" json:"newUsers"`
	PaidOrders        int64     `gorm:"default:0" json:"paidOrders"`
	RevenueCents      int64     `gorm:"default:0" json:"revenueCents"`
	GrossRevenueCents int64     `gorm:"default:0" json:"grossRevenueCents"`
	RefundCents       int64     `gorm:"default:0" json:"refundCents"`
	AITasks           int64     `gorm:"default:0" json:"aiTasks"`
	AISuccessTasks    int64     `gorm:"default:0" json:"aiSuccessTasks"`
	AIFailedTasks     int64     `gorm:"default:0" json:"aiFailedTasks"`
	ProviderCost      float64   `gorm:"default:0" json:"providerCost"`
	AvgLatencyMS      int64     `gorm:"default:0" json:"avgLatencyMs"`
	FeedbackNew       int64     `gorm:"default:0" json:"feedbackNew"`
	CalculatedAt      time.Time `json:"calculatedAt"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

func (DashboardDailyStat) TableName() string {
	return "dashboard_daily_stat"
}
