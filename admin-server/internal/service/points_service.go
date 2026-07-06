package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

const (
	PointsBizAIConsume = "ai_consume"
	PointsBizAIRefund  = "ai_refund"
	PointsBizInvite    = "invite_reward"
	PointsBizManual    = "manual_adjust"
	PointsBizReconcile = "account_reconcile"
)

var ErrInvalidPointsChange = errors.New("无效的算力变动")

type PointsService struct {
	db *gorm.DB
}

type PointsLedgerFilter struct {
	UserID    uint
	BizType   string
	BizID     string
	Direction string
	Keyword   string
	StartAt   *time.Time
	EndAt     *time.Time
}

type PointsLedgerAnomalySummary struct {
	NegativeAccounts     int64                    `json:"negativeAccounts"`
	FrozenAccounts       int64                    `json:"frozenAccounts"`
	LedgerBalanceDrift   int64                    `json:"ledgerBalanceDrift"`
	LargeChanges         int64                    `json:"largeChanges"`
	LargeChangeThreshold int64                    `json:"largeChangeThreshold"`
	RecentLargeLedgers   []model.UserPointsLedger `json:"recentLargeLedgers"`
	RecentBalanceDrifts  []PointsBalanceDriftItem `json:"recentBalanceDrifts"`
}

type PointsBalanceDriftItem struct {
	UserID                   uint      `json:"userId"`
	AccountBalance           int64     `json:"accountBalance"`
	LatestLedgerID           uint      `json:"latestLedgerId"`
	LatestLedgerBalanceAfter int64     `json:"latestLedgerBalanceAfter"`
	Delta                    int64     `json:"delta"`
	LatestLedgerAt           time.Time `json:"latestLedgerAt"`
	Suggestion               string    `json:"suggestion"`
}

type PointsBalanceReconcileResult struct {
	UserID        uint                   `json:"userId"`
	BeforeBalance int64                  `json:"beforeBalance"`
	AfterBalance  int64                  `json:"afterBalance"`
	Delta         int64                  `json:"delta"`
	Ledger        model.UserPointsLedger `json:"ledger"`
}

func NewPointsService(db *gorm.DB) *PointsService {
	return &PointsService{db: db}
}

func (s *PointsService) GetAccount(userID uint) (*model.UserPointsAccount, error) {
	return s.ensureAccount(s.db, userID)
}

func (s *PointsService) ListLedger(userID uint, current, size int) ([]model.UserPointsLedger, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}

	query := s.db.Model(&model.UserPointsLedger{}).Where("user_id = ?", userID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []model.UserPointsLedger
	err := query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error
	return records, total, err
}

func (s *PointsService) ExportLedger(userID uint, limit int) ([]model.UserPointsLedger, error) {
	if limit < 1 {
		limit = 1000
	}
	var records []model.UserPointsLedger
	err := s.db.Where("user_id = ?", userID).Order("id desc").Limit(limit).Find(&records).Error
	return records, err
}

func (s *PointsService) ListLedgers(filter PointsLedgerFilter, current, size int) ([]model.UserPointsLedger, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}
	query := s.applyLedgerFilter(s.db.Model(&model.UserPointsLedger{}), filter)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var records []model.UserPointsLedger
	err := query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error
	return records, total, err
}

func (s *PointsService) ExportLedgers(filter PointsLedgerFilter, limit int) ([]model.UserPointsLedger, error) {
	if limit < 1 {
		limit = 1000
	}
	var records []model.UserPointsLedger
	err := s.applyLedgerFilter(s.db.Model(&model.UserPointsLedger{}), filter).
		Order("id desc").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (s *PointsService) AnomalySummary(threshold int64) (PointsLedgerAnomalySummary, error) {
	if threshold <= 0 {
		threshold = 1000
	}
	out := PointsLedgerAnomalySummary{
		LargeChangeThreshold: threshold,
		RecentLargeLedgers:   make([]model.UserPointsLedger, 0),
		RecentBalanceDrifts:  make([]PointsBalanceDriftItem, 0),
	}
	if err := s.db.Model(&model.UserPointsAccount{}).Where("balance < 0").Count(&out.NegativeAccounts).Error; err != nil {
		return out, err
	}
	if err := s.db.Model(&model.UserPointsAccount{}).Where("frozen > 0").Count(&out.FrozenAccounts).Error; err != nil {
		return out, err
	}
	if err := s.db.Model(&model.UserPointsLedger{}).Where("change_amount >= ? OR change_amount <= ?", threshold, -threshold).Count(&out.LargeChanges).Error; err != nil {
		return out, err
	}
	if err := s.db.Model(&model.UserPointsLedger{}).
		Where("change_amount >= ? OR change_amount <= ?", threshold, -threshold).
		Order("id desc").
		Limit(10).
		Find(&out.RecentLargeLedgers).Error; err != nil {
		return out, err
	}

	type pair struct {
		UserID       uint
		Balance      int64
		BalanceAfter int64
	}
	var pairs []pair
	err := s.db.Table("user_points_account AS a").
		Select("a.user_id AS user_id, a.balance AS balance, COALESCE(l.balance_after, 0) AS balance_after").
		Joins("LEFT JOIN user_points_ledger AS l ON l.id = (SELECT MAX(id) FROM user_points_ledger WHERE user_id = a.user_id)").
		Where("l.id IS NOT NULL AND a.balance <> l.balance_after").
		Scan(&pairs).Error
	if err != nil {
		return out, err
	}
	out.LedgerBalanceDrift = int64(len(pairs))
	drifts, err := s.ListBalanceDrifts(10)
	if err != nil {
		return out, err
	}
	out.RecentBalanceDrifts = drifts
	return out, nil
}

func (s *PointsService) ListBalanceDrifts(limit int) ([]PointsBalanceDriftItem, error) {
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	type row struct {
		UserID                   uint
		AccountBalance           int64
		LatestLedgerID           uint
		LatestLedgerBalanceAfter int64
		LatestLedgerAt           time.Time
	}
	var rows []row
	err := s.db.Table("user_points_account AS a").
		Select("a.user_id AS user_id, a.balance AS account_balance, l.id AS latest_ledger_id, l.balance_after AS latest_ledger_balance_after, l.created_at AS latest_ledger_at").
		Joins("JOIN user_points_ledger AS l ON l.id = (SELECT MAX(id) FROM user_points_ledger WHERE user_id = a.user_id)").
		Where("a.balance <> l.balance_after").
		Order("a.user_id asc").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	items := make([]PointsBalanceDriftItem, 0, len(rows))
	for _, row := range rows {
		delta := row.LatestLedgerBalanceAfter - row.AccountBalance
		items = append(items, PointsBalanceDriftItem{
			UserID:                   row.UserID,
			AccountBalance:           row.AccountBalance,
			LatestLedgerID:           row.LatestLedgerID,
			LatestLedgerBalanceAfter: row.LatestLedgerBalanceAfter,
			Delta:                    delta,
			LatestLedgerAt:           row.LatestLedgerAt,
			Suggestion:               fmt.Sprintf("建议将账户余额从%d校准为最新流水余额%d", row.AccountBalance, row.LatestLedgerBalanceAfter),
		})
	}
	return items, nil
}

func (s *PointsService) ReconcileBalanceToLatestLedger(userID uint, remark string) (*PointsBalanceReconcileResult, error) {
	if userID == 0 {
		return nil, ErrUserNotFound
	}
	remark = strings.TrimSpace(remark)
	if remark == "" {
		remark = "账户余额与最新流水不一致，按最新流水余额校准"
	}
	result := &PointsBalanceReconcileResult{UserID: userID}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var account model.UserPointsAccount
		if err := tx.Where("user_id = ?", userID).First(&account).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserNotFound
			}
			return err
		}
		var latest model.UserPointsLedger
		if err := tx.Where("user_id = ?", userID).Order("id desc").First(&latest).Error; err != nil {
			return err
		}
		delta := latest.BalanceAfter - account.Balance
		result.BeforeBalance = account.Balance
		result.AfterBalance = latest.BalanceAfter
		result.Delta = delta
		if delta == 0 {
			result.Ledger = latest
			return nil
		}
		res := tx.Model(&model.UserPointsAccount{}).
			Where("user_id = ? AND balance = ?", userID, account.Balance).
			UpdateColumn("balance", latest.BalanceAfter)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrInvalidPointsChange
		}
		if err := tx.Model(&model.UserPointsAccount{}).
			Where("user_id = ?", userID).
			UpdateColumn("updated_at", time.Now()).Error; err != nil {
			return err
		}
		ledger := model.UserPointsLedger{
			UserID:       userID,
			BizType:      PointsBizReconcile,
			BizID:        fmt.Sprintf("reconcile:%d:%d", userID, time.Now().UnixNano()),
			ChangeAmount: delta,
			BalanceAfter: latest.BalanceAfter,
			Remark:       remark,
		}
		if err := tx.Create(&ledger).Error; err != nil {
			return err
		}
		result.Ledger = ledger
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *PointsService) Debit(tx *gorm.DB, userID uint, amount int64, bizType, bizID, remark string) (*model.UserPointsAccount, error) {
	if amount < 0 {
		return nil, ErrInvalidPointsChange
	}
	if amount == 0 {
		return s.ensureAccount(tx, userID)
	}
	return s.change(tx, userID, -amount, bizType, bizID, remark)
}

func (s *PointsService) applyLedgerFilter(query *gorm.DB, filter PointsLedgerFilter) *gorm.DB {
	if filter.UserID > 0 {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if bizType := strings.TrimSpace(filter.BizType); bizType != "" {
		query = query.Where("biz_type = ?", bizType)
	}
	if bizID := strings.TrimSpace(filter.BizID); bizID != "" {
		query = query.Where("biz_id LIKE ?", "%"+bizID+"%")
	}
	switch strings.TrimSpace(filter.Direction) {
	case "credit":
		query = query.Where("change_amount > 0")
	case "debit":
		query = query.Where("change_amount < 0")
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		kw := "%" + keyword + "%"
		query = query.Where("biz_id LIKE ? OR remark LIKE ?", kw, kw)
	}
	if filter.StartAt != nil {
		query = query.Where("created_at >= ?", *filter.StartAt)
	}
	if filter.EndAt != nil {
		query = query.Where("created_at < ?", *filter.EndAt)
	}
	return query
}

func (s *PointsService) Credit(tx *gorm.DB, userID uint, amount int64, bizType, bizID, remark string) (*model.UserPointsAccount, error) {
	if amount < 0 {
		return nil, ErrInvalidPointsChange
	}
	if amount == 0 {
		return s.ensureAccount(tx, userID)
	}
	return s.change(tx, userID, amount, bizType, bizID, remark)
}

func (s *PointsService) ensureAccount(tx *gorm.DB, userID uint) (*model.UserPointsAccount, error) {
	var account model.UserPointsAccount
	err := tx.Where("user_id = ?", userID).First(&account).Error
	if err == nil {
		return &account, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	var user model.User
	if err := tx.Select("id", "points").First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			var appUser model.AppUser
			if appErr := tx.Select("id").First(&appUser, userID).Error; appErr != nil {
				if errors.Is(appErr, gorm.ErrRecordNotFound) {
					return nil, ErrUserNotFound
				}
				return nil, appErr
			}
			account = model.UserPointsAccount{
				UserID:  userID,
				Balance: 0,
				Frozen:  0,
			}
			if err := tx.Create(&account).Error; err != nil {
				return nil, err
			}
			return &account, nil
		}
		return nil, err
	}

	account = model.UserPointsAccount{
		UserID:  userID,
		Balance: user.Points,
		Frozen:  0,
	}
	if err := tx.Create(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

func (s *PointsService) change(tx *gorm.DB, userID uint, amount int64, bizType, bizID, remark string) (*model.UserPointsAccount, error) {
	if _, err := s.ensureAccount(tx, userID); err != nil {
		return nil, err
	}

	query := tx.Model(&model.UserPointsAccount{}).Where("user_id = ?", userID)
	if amount < 0 {
		query = query.Where("balance >= ?", -amount)
	}
	res := query.UpdateColumn("balance", gorm.Expr("balance + ?", amount))
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrInsufficientPoints
	}

	var account model.UserPointsAccount
	if err := tx.Where("user_id = ?", userID).First(&account).Error; err != nil {
		return nil, err
	}

	if err := tx.Model(&model.User{}).Where("id = ?", userID).
		UpdateColumn("points", account.Balance).Error; err != nil {
		return nil, err
	}

	ledger := model.UserPointsLedger{
		UserID:       userID,
		BizType:      bizType,
		BizID:        bizID,
		ChangeAmount: amount,
		BalanceAfter: account.Balance,
		Remark:       remark,
	}
	if ledger.BizID == "" {
		ledger.BizID = strconv.FormatUint(uint64(userID), 10)
	}
	if err := tx.Create(&ledger).Error; err != nil {
		return nil, err
	}

	return &account, nil
}
