package service

import (
	"errors"
	"math"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-xcx-admin/internal/model"
)

type DashboardStatService struct {
	db  *gorm.DB
	now func() time.Time
}

const (
	DashboardTrendDefaultDays = 7
	DashboardTrendMaxDays     = 60
)

type DashboardTrendItem struct {
	Date              string  `json:"date"`
	NewUsers          int64   `json:"newUsers"`
	PaidOrders        int64   `json:"paidOrders"`
	RevenueCents      int64   `json:"revenueCents"`
	GrossRevenueCents int64   `json:"grossRevenueCents"`
	RefundCents       int64   `json:"refundCents"`
	AITasks           int64   `json:"aiTasks"`
	AISuccessTasks    int64   `json:"aiSuccessTasks"`
	ProviderCost      float64 `json:"providerCost"`
}

func NewDashboardStatService(db *gorm.DB) *DashboardStatService {
	return &DashboardStatService{db: db, now: time.Now}
}

func (s *DashboardStatService) Trends(days int) ([]DashboardTrendItem, error) {
	days = NormalizeDashboardTrendDays(days)
	now := s.now()
	today := beginningOfDay(now)
	start := today.AddDate(0, 0, -(days - 1))
	items := make([]DashboardTrendItem, 0, days)
	for i := 0; i < days; i++ {
		day := start.AddDate(0, 0, i)
		var stat model.DashboardDailyStat
		if day.Before(today) {
			cached, err := s.GetOrBuild(day)
			if err != nil {
				return nil, err
			}
			stat = *cached
		} else {
			calc, err := s.Calculate(day)
			if err != nil {
				return nil, err
			}
			stat = *calc
		}
		items = append(items, dashboardTrendFromStat(stat))
	}
	return items, nil
}

func NormalizeDashboardTrendDays(days int) int {
	if days < 1 || days > DashboardTrendMaxDays {
		return DashboardTrendDefaultDays
	}
	return days
}

func (s *DashboardStatService) GetOrBuild(day time.Time) (*model.DashboardDailyStat, error) {
	statDate := beginningOfDay(day)
	var stat model.DashboardDailyStat
	if err := s.db.Where("stat_date = ?", statDate).First(&stat).Error; err == nil {
		return &stat, nil
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return s.RefreshDay(statDate)
}

func (s *DashboardStatService) RefreshRange(start time.Time, days int) ([]model.DashboardDailyStat, error) {
	if days < 1 {
		days = 1
	}
	if days > 366 {
		days = 366
	}
	start = beginningOfDay(start)
	stats := make([]model.DashboardDailyStat, 0, days)
	for i := 0; i < days; i++ {
		stat, err := s.RefreshDay(start.AddDate(0, 0, i))
		if err != nil {
			return nil, err
		}
		stats = append(stats, *stat)
	}
	return stats, nil
}

func (s *DashboardStatService) RefreshDay(day time.Time) (*model.DashboardDailyStat, error) {
	stat, err := s.Calculate(day)
	if err != nil {
		return nil, err
	}
	if err := s.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "stat_date"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"new_users",
			"paid_orders",
			"revenue_cents",
			"gross_revenue_cents",
			"refund_cents",
			"ai_tasks",
			"ai_success_tasks",
			"ai_failed_tasks",
			"provider_cost",
			"avg_latency_ms",
			"feedback_new",
			"calculated_at",
			"updated_at",
		}),
	}).Create(stat).Error; err != nil {
		return nil, err
	}
	var saved model.DashboardDailyStat
	if err := s.db.Where("stat_date = ?", stat.StatDate).First(&saved).Error; err != nil {
		return nil, err
	}
	return &saved, nil
}

func (s *DashboardStatService) Calculate(day time.Time) (*model.DashboardDailyStat, error) {
	begin := beginningOfDay(day)
	end := begin.AddDate(0, 0, 1)
	stat := &model.DashboardDailyStat{
		StatDate:     begin,
		CalculatedAt: s.now(),
	}
	if err := s.db.Model(&model.AppUser{}).
		Where("created_at >= ? AND created_at < ?", begin, end).
		Count(&stat.NewUsers).Error; err != nil {
		return nil, err
	}
	if err := s.db.Model(&model.VIPOrder{}).
		Where("status = ? AND paid_at >= ? AND paid_at < ?", model.VIPOrderStatusPaid, begin, end).
		Count(&stat.PaidOrders).Error; err != nil {
		return nil, err
	}
	grossRevenue, refundCents, revenueCents, err := ScanDashboardVIPRevenue(s.db.Model(&model.VIPOrder{}).
		Where("status = ? AND paid_at >= ? AND paid_at < ?", model.VIPOrderStatusPaid, begin, end))
	if err != nil {
		return nil, err
	}
	stat.GrossRevenueCents = grossRevenue
	stat.RefundCents = refundCents
	stat.RevenueCents = revenueCents
	if err := s.db.Model(&model.AITask{}).
		Where("created_at >= ? AND created_at < ?", begin, end).
		Count(&stat.AITasks).Error; err != nil {
		return nil, err
	}
	if err := s.db.Model(&model.AITask{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", model.TaskStatusSucceeded, begin, end).
		Count(&stat.AISuccessTasks).Error; err != nil {
		return nil, err
	}
	if err := s.db.Model(&model.AITask{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", model.TaskStatusFailed, begin, end).
		Count(&stat.AIFailedTasks).Error; err != nil {
		return nil, err
	}
	if err := s.db.Model(&model.ProviderCallLog{}).
		Where("created_at >= ? AND created_at < ?", begin, end).
		Select("COALESCE(SUM(actual_cost), 0)").
		Scan(&stat.ProviderCost).Error; err != nil {
		return nil, err
	}
	avgLatency, err := ScanDashboardAvgLatencyMS(s.db.Model(&model.ProviderCallLog{}).Where("created_at >= ? AND created_at < ?", begin, end))
	if err != nil {
		return nil, err
	}
	stat.AvgLatencyMS = avgLatency
	if err := s.db.Model(&model.UserFeedback{}).
		Where("created_at >= ? AND created_at < ?", begin, end).
		Count(&stat.FeedbackNew).Error; err != nil {
		return nil, err
	}
	return stat, nil
}

func dashboardTrendFromStat(stat model.DashboardDailyStat) DashboardTrendItem {
	return DashboardTrendItem{
		Date:              stat.StatDate.Format("2006-01-02"),
		NewUsers:          stat.NewUsers,
		PaidOrders:        stat.PaidOrders,
		RevenueCents:      stat.RevenueCents,
		GrossRevenueCents: stat.GrossRevenueCents,
		RefundCents:       stat.RefundCents,
		AITasks:           stat.AITasks,
		AISuccessTasks:    stat.AISuccessTasks,
		ProviderCost:      stat.ProviderCost,
	}
}

func beginningOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func ScanDashboardAvgLatencyMS(query *gorm.DB) (int64, error) {
	var avg float64
	if err := query.Select("COALESCE(AVG(latency_ms), 0)").Scan(&avg).Error; err != nil {
		return 0, err
	}
	return int64(math.Round(avg)), nil
}

func ScanDashboardVIPRevenue(query *gorm.DB) (grossRevenueCents int64, refundCents int64, revenueCents int64, err error) {
	var row struct {
		GrossRevenueCents int64
		RefundCents       int64
	}
	err = query.Select(
		"COALESCE(SUM(amount_cents), 0) AS gross_revenue_cents, COALESCE(SUM(CASE WHEN refund_status = ? THEN refund_amount ELSE 0 END), 0) AS refund_cents",
		model.VIPRefundStatusRefunded,
	).Scan(&row).Error
	if err != nil {
		return 0, 0, 0, err
	}
	grossRevenueCents = row.GrossRevenueCents
	refundCents = row.RefundCents
	revenueCents = grossRevenueCents - refundCents
	return grossRevenueCents, refundCents, revenueCents, nil
}
