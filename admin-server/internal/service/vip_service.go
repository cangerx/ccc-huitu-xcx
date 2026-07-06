package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/payment"
)

const PointsBizVIPGift = "vip_gift"

const DefaultVIPOrderExpireHours = 2

var (
	ErrVIPPlanNotFound         = errors.New("会员套餐不存在")
	ErrVIPOrderNotFound        = errors.New("会员订单不存在")
	ErrVIPOrderClosed          = errors.New("会员订单已关闭")
	ErrVIPOrderAmountMismatch  = errors.New("会员订单金额不匹配")
	ErrVIPOrderChannelMismatch = errors.New("会员订单支付渠道不匹配")
	ErrVIPMockPayDisabled      = errors.New("模拟支付已禁用")
	ErrVIPOrderAlreadyPaid     = errors.New("会员订单已支付")
	ErrVIPOrderNotPaid         = errors.New("会员订单未支付")
	ErrVIPOrderAlreadyRefunded = errors.New("会员订单已退款")
	ErrVIPRefundNotStarted     = errors.New("会员订单未发起退款")
)

type VIPService struct {
	db           *gorm.DB
	pointsSvc    *PointsService
	payRegistry  *payment.Registry
	allowMockPay bool
}

type VIPServiceOption func(*VIPService)

func WithVIPMockPay(allow bool) VIPServiceOption {
	return func(s *VIPService) {
		s.allowMockPay = allow
	}
}

func NewVIPService(db *gorm.DB, payRegistry *payment.Registry, options ...VIPServiceOption) *VIPService {
	var registry *payment.Registry
	if registry == nil {
		registry = payRegistry
	}
	if registry == nil {
		registry = payment.NewRegistry(payment.Config{})
	}
	svc := &VIPService{db: db, pointsSvc: NewPointsService(db), payRegistry: registry, allowMockPay: true}
	for _, option := range options {
		if option != nil {
			option(svc)
		}
	}
	return svc
}

func (s *VIPService) PayProvider(channel string) (payment.Provider, error) {
	if s.payRegistry == nil {
		return nil, payment.ErrProviderNotFound
	}
	return s.payRegistry.Get(channel)
}

type CreateVIPOrderInput struct {
	UserID     uint
	PlanID     uint
	PayChannel string
}

type VIPPayResult struct {
	Order      model.VIPOrder          `json:"order"`
	Membership model.UserMembership    `json:"membership"`
	Points     model.UserPointsAccount `json:"points"`
}

type VIPOrderDetail struct {
	Order      model.VIPOrder           `json:"order"`
	Membership *model.UserMembership    `json:"membership,omitempty"`
	Points     *model.UserPointsAccount `json:"points,omitempty"`
}

type CreateVIPOrderResult struct {
	Order     model.VIPOrder    `json:"order"`
	PayParams payment.PayParams `json:"payParams"`
}

type VIPOrderPaymentSyncResult struct {
	Order      model.VIPOrder            `json:"order"`
	Query      *payment.QueryOrderResult `json:"query,omitempty"`
	Applied    bool                      `json:"applied"`
	Membership *model.UserMembership     `json:"membership,omitempty"`
	Points     *model.UserPointsAccount  `json:"points,omitempty"`
}

type VIPOrderPaymentReconcileInput struct {
	Limit      int
	PayChannel string
	Before     time.Time
}

type VIPOrderPaymentReconcileItem struct {
	OrderNo     string                    `json:"orderNo"`
	PayChannel  string                    `json:"payChannel"`
	UserID      uint                      `json:"userId"`
	AmountCents int64                     `json:"amountCents"`
	Query       *payment.QueryOrderResult `json:"query,omitempty"`
	Applied     bool                      `json:"applied"`
	Error       string                    `json:"error,omitempty"`
}

type VIPOrderPaymentReconcileResult struct {
	Checked   int                            `json:"checked"`
	Applied   int                            `json:"applied"`
	Unpaid    int                            `json:"unpaid"`
	Failed    int                            `json:"failed"`
	Limit     int                            `json:"limit"`
	Before    *time.Time                     `json:"before,omitempty"`
	Records   []VIPOrderPaymentReconcileItem `json:"records"`
	StartedAt time.Time                      `json:"startedAt"`
	EndedAt   time.Time                      `json:"endedAt"`
}

type VIPOrderRefundInput struct {
	OrderNo string
	Reason  string
}

type VIPOrderRefundResult struct {
	Order  model.VIPOrder        `json:"order"`
	Refund *payment.RefundResult `json:"refund,omitempty"`
}

type VIPOrderRefundSyncResult struct {
	Order   model.VIPOrder        `json:"order"`
	Refund  *payment.RefundResult `json:"refund,omitempty"`
	Applied bool                  `json:"applied"`
}

func (s *VIPService) CreateOrder(ctx context.Context, in CreateVIPOrderInput) (*CreateVIPOrderResult, error) {
	var user model.AppUser
	if err := s.db.First(&user, in.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAppUserNotFound
		}
		return nil, err
	}
	if user.Status == model.AppUserStatusDisabled {
		return nil, ErrAppUserDisabled
	}

	var plan model.VIPPlan
	if err := s.db.Where("id = ? AND status = ?", in.PlanID, model.ContentStatusEnabled).First(&plan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVIPPlanNotFound
		}
		return nil, err
	}

	channel := in.PayChannel
	if channel == "" {
		channel = payment.ChannelMock
	}
	channel = strings.ToLower(strings.TrimSpace(channel))
	if channel == payment.ChannelMock && !s.allowMockPay {
		return nil, ErrVIPMockPayDisabled
	}
	if _, err := s.payRegistry.Get(channel); err != nil {
		return nil, err
	}

	order := model.VIPOrder{
		OrderNo:      makeOrderNo(in.UserID),
		UserID:       in.UserID,
		PlanID:       plan.ID,
		PayChannel:   channel,
		AmountCents:  plan.PriceCents,
		Status:       model.VIPOrderStatusPending,
		RefundStatus: model.VIPRefundStatusNone,
	}
	if err := s.db.Create(&order).Error; err != nil {
		return nil, err
	}
	order.Plan = &plan

	payParams, err := s.payRegistry.Prepay(ctx, channel, payment.PrepayRequest{
		OrderNo:     order.OrderNo,
		AmountCents: order.AmountCents,
		Description: plan.Name,
		UserID:      in.UserID,
		OpenID:      user.OpenID,
	})
	if err != nil {
		return nil, err
	}

	return &CreateVIPOrderResult{Order: order, PayParams: payParams}, nil
}

func (s *VIPService) GetOrder(userID uint, orderNo string) (*model.VIPOrder, error) {
	var order model.VIPOrder
	err := s.db.Preload("Plan").Where("user_id = ? AND order_no = ?", userID, orderNo).First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVIPOrderNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (s *VIPService) GetOrderDetail(userID uint, orderNo string) (*VIPOrderDetail, error) {
	order, err := s.GetOrder(userID, orderNo)
	if err != nil {
		return nil, err
	}
	detail := &VIPOrderDetail{Order: *order}
	if order.Status != model.VIPOrderStatusPaid {
		return detail, nil
	}

	var membership model.UserMembership
	if err := s.db.Preload("Plan").Where("user_id = ?", userID).First(&membership).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if membership.UserID != 0 {
		detail.Membership = &membership
	}
	account, err := s.pointsSvc.GetAccount(userID)
	if err != nil {
		return nil, err
	}
	detail.Points = account
	return detail, nil
}

func (s *VIPService) MockPay(userID uint, orderNo string) (*VIPPayResult, error) {
	if !s.allowMockPay {
		return nil, ErrVIPMockPayDisabled
	}
	return s.completePayment(completePaymentInput{
		UserID:         userID,
		OrderNo:        orderNo,
		PayChannel:     payment.ChannelMock,
		TransactionID:  "mock_" + orderNo,
		AllowAnyUserID: false,
	})
}

func (s *VIPService) CompletePaymentByNotify(notify payment.Notification) (*VIPPayResult, error) {
	return s.completePayment(completePaymentInput{
		OrderNo:        notify.OrderNo,
		PayChannel:     notify.Channel,
		TransactionID:  notify.TransactionID,
		PayerAccount:   notify.PayerAccount,
		AmountCents:    notify.AmountCents,
		PaidAt:         notify.PaidAt,
		AllowAnyUserID: true,
	})
}

func (s *VIPService) SyncOrderPayment(ctx context.Context, orderNo string) (*VIPOrderPaymentSyncResult, error) {
	var order model.VIPOrder
	if err := s.db.Preload("Plan").Where("order_no = ?", strings.TrimSpace(orderNo)).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVIPOrderNotFound
		}
		return nil, err
	}
	result := &VIPOrderPaymentSyncResult{Order: order}
	if order.Status == model.VIPOrderStatusPaid {
		return result, nil
	}
	if order.Status == model.VIPOrderStatusClosed {
		return nil, ErrVIPOrderClosed
	}
	query, err := s.payRegistry.QueryOrder(ctx, order.PayChannel, payment.QueryOrderRequest{OrderNo: order.OrderNo})
	if err != nil {
		return nil, err
	}
	result.Query = query
	if query == nil || !query.Paid {
		return result, nil
	}
	if !strings.EqualFold(strings.TrimSpace(query.OrderNo), order.OrderNo) {
		return nil, ErrVIPOrderChannelMismatch
	}
	if query.AmountCents <= 0 || query.AmountCents != order.AmountCents {
		return nil, ErrVIPOrderAmountMismatch
	}
	payResult, err := s.CompletePaymentByNotify(payment.Notification{
		Channel:       query.Channel,
		OrderNo:       query.OrderNo,
		TransactionID: query.TransactionID,
		PayerAccount:  query.PayerAccount,
		AmountCents:   query.AmountCents,
		PaidAt:        query.PaidAt,
		RawBody:       query.RawBody,
	})
	if err != nil {
		return nil, err
	}
	result.Order = payResult.Order
	result.Membership = &payResult.Membership
	result.Points = &payResult.Points
	result.Applied = true
	return result, nil
}

func (s *VIPService) ReconcilePendingOrderPayments(ctx context.Context, in VIPOrderPaymentReconcileInput) (*VIPOrderPaymentReconcileResult, error) {
	limit := in.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	query := s.db.Model(&model.VIPOrder{}).Where("status = ?", model.VIPOrderStatusPending)
	if channel := strings.TrimSpace(in.PayChannel); channel != "" {
		query = query.Where("pay_channel = ?", channel)
	}
	if !in.Before.IsZero() {
		query = query.Where("created_at <= ?", in.Before)
	}
	var orders []model.VIPOrder
	if err := query.Order("id asc").Limit(limit).Find(&orders).Error; err != nil {
		return nil, err
	}

	result := &VIPOrderPaymentReconcileResult{
		Limit:     limit,
		Records:   make([]VIPOrderPaymentReconcileItem, 0, len(orders)),
		StartedAt: time.Now(),
	}
	if !in.Before.IsZero() {
		before := in.Before
		result.Before = &before
	}
	for _, order := range orders {
		item := VIPOrderPaymentReconcileItem{
			OrderNo:     order.OrderNo,
			PayChannel:  order.PayChannel,
			UserID:      order.UserID,
			AmountCents: order.AmountCents,
		}
		syncResult, err := s.SyncOrderPayment(ctx, order.OrderNo)
		result.Checked++
		if syncResult != nil {
			item.Query = syncResult.Query
			item.Applied = syncResult.Applied
		}
		if err != nil {
			item.Error = err.Error()
			result.Failed++
			result.Records = append(result.Records, item)
			continue
		}
		if item.Applied {
			result.Applied++
		} else {
			result.Unpaid++
		}
		result.Records = append(result.Records, item)
	}
	result.EndedAt = time.Now()
	return result, nil
}

type completePaymentInput struct {
	UserID         uint
	OrderNo        string
	PayChannel     string
	TransactionID  string
	PayerAccount   string
	AmountCents    int64
	PaidAt         time.Time
	AllowAnyUserID bool
}

func (s *VIPService) completePayment(in completePaymentInput) (*VIPPayResult, error) {
	result := &VIPPayResult{}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var order model.VIPOrder
		query := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_no = ?", in.OrderNo)
		if !in.AllowAnyUserID {
			query = query.Where("user_id = ?", in.UserID)
		}
		err := query.First(&order).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrVIPOrderNotFound
			}
			return err
		}
		if order.Status == model.VIPOrderStatusClosed {
			return ErrVIPOrderClosed
		}
		if in.PayChannel != "" && !strings.EqualFold(order.PayChannel, in.PayChannel) {
			return ErrVIPOrderChannelMismatch
		}
		if in.AmountCents > 0 && order.AmountCents != in.AmountCents {
			return ErrVIPOrderAmountMismatch
		}
		if in.UserID == 0 {
			in.UserID = order.UserID
		}

		var plan model.VIPPlan
		if err := tx.First(&plan, order.PlanID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrVIPPlanNotFound
			}
			return err
		}

		var membership model.UserMembership
		now := time.Now()
		if order.Status == model.VIPOrderStatusPaid {
			if in.TransactionID != "" && order.TransactionID != "" && order.TransactionID != in.TransactionID {
				return ErrVIPOrderChannelMismatch
			}
			payerAccount := normalizePayerAccount(in.PayerAccount)
			if payerAccount != "" {
				if order.PayerAccount != "" && order.PayerAccount != payerAccount {
					return ErrVIPOrderChannelMismatch
				}
				if order.PayerAccount == "" {
					if err := tx.Model(&model.VIPOrder{}).Where("id = ?", order.ID).Update("payer_account", payerAccount).Error; err != nil {
						return err
					}
					order.PayerAccount = payerAccount
				}
			}
			if err := tx.Where("user_id = ?", in.UserID).First(&membership).Error; err != nil {
				return err
			}
			account, err := s.pointsSvc.GetAccount(in.UserID)
			if err != nil {
				return err
			}
			order.Plan = &plan
			result.Order = order
			result.Membership = membership
			result.Points = *account
			return nil
		}

		startAt := now
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", in.UserID).First(&membership).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err == nil && membership.Status == model.MembershipStatusActive && membership.ExpireAt.After(now) {
			startAt = membership.ExpireAt
		}
		durationDays := plan.DurationDays
		if durationDays <= 0 {
			durationDays = 31
		}
		expireAt := startAt.AddDate(0, 0, durationDays)

		membership = model.UserMembership{
			UserID:    in.UserID,
			Level:     plan.MemberType,
			PlanID:    plan.ID,
			StartedAt: startAt,
			ExpireAt:  expireAt,
			Status:    model.MembershipStatusActive,
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.Assignments(map[string]any{
				"level":      membership.Level,
				"plan_id":    membership.PlanID,
				"started_at": membership.StartedAt,
				"expire_at":  membership.ExpireAt,
				"status":     membership.Status,
				"updated_at": now,
			}),
		}).Create(&membership).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", in.UserID).First(&membership).Error; err != nil {
			return err
		}

		paidAt := in.PaidAt
		if paidAt.IsZero() {
			paidAt = now
		}
		transactionID := in.TransactionID
		if transactionID == "" {
			transactionID = in.PayChannel + "_" + order.OrderNo
		}
		payerAccount := normalizePayerAccount(in.PayerAccount)
		if err := tx.Model(&model.VIPOrder{}).Where("id = ?", order.ID).Updates(map[string]any{
			"status":         model.VIPOrderStatusPaid,
			"transaction_id": transactionID,
			"payer_account":  payerAccount,
			"paid_at":        &paidAt,
		}).Error; err != nil {
			return err
		}
		order.Status = model.VIPOrderStatusPaid
		order.TransactionID = transactionID
		order.PayerAccount = payerAccount
		order.PaidAt = &paidAt
		order.Plan = &plan

		account, err := s.pointsSvc.Credit(tx, in.UserID, plan.Points, PointsBizVIPGift, order.OrderNo, "会员套餐赠送算力")
		if err != nil {
			return err
		}

		result.Order = order
		result.Membership = membership
		result.Points = *account
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *VIPService) RefundOrderPayment(ctx context.Context, in VIPOrderRefundInput) (*VIPOrderRefundResult, error) {
	orderNo := strings.TrimSpace(in.OrderNo)
	if orderNo == "" {
		return nil, ErrVIPOrderNotFound
	}
	reason := truncateRefundReason(in.Reason)
	if reason == "" {
		reason = "后台发起退款"
	}

	var refundReq payment.RefundRequest
	result := &VIPOrderRefundResult{}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order model.VIPOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_no = ?", orderNo).First(&order).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrVIPOrderNotFound
			}
			return err
		}
		if order.Status != model.VIPOrderStatusPaid {
			return ErrVIPOrderNotPaid
		}
		if normalizeVIPRefundStatus(order.RefundStatus) == model.VIPRefundStatusRefunded {
			return ErrVIPOrderAlreadyRefunded
		}
		if order.AmountCents <= 0 {
			return ErrVIPOrderAmountMismatch
		}
		refundNo := strings.TrimSpace(order.RefundNo)
		if refundNo == "" {
			refundNo = makeRefundNo(order.OrderNo)
		}
		updates := map[string]any{
			"refund_status": model.VIPRefundStatusPending,
			"refund_no":     refundNo,
			"refund_amount": order.AmountCents,
			"refund_reason": reason,
		}
		if err := tx.Model(&model.VIPOrder{}).Where("id = ?", order.ID).Updates(updates).Error; err != nil {
			return err
		}
		order.RefundStatus = model.VIPRefundStatusPending
		order.RefundNo = refundNo
		order.RefundAmount = order.AmountCents
		order.RefundReason = reason
		result.Order = order
		refundReq = payment.RefundRequest{
			OrderNo:       order.OrderNo,
			RefundNo:      refundNo,
			TransactionID: order.TransactionID,
			AmountCents:   order.AmountCents,
			TotalCents:    order.AmountCents,
			Reason:        reason,
		}
		return nil
	}); err != nil {
		return nil, err
	}

	refund, err := s.payRegistry.Refund(ctx, result.Order.PayChannel, refundReq)
	if err != nil {
		if markErr := s.markOrderRefundFailed(ctx, result.Order.ID); markErr != nil {
			return nil, fmt.Errorf("%w; 标记退款失败: %v", err, markErr)
		}
		return nil, err
	}
	if refund == nil {
		if markErr := s.markOrderRefundFailed(ctx, result.Order.ID); markErr != nil {
			return nil, markErr
		}
		return nil, errors.New("支付渠道未返回退款结果")
	}

	order, err := s.applyOrderRefundResult(ctx, result.Order.ID, refund, refundReq.AmountCents)
	if err != nil {
		return nil, err
	}
	result.Order = *order
	result.Refund = refund
	return result, nil
}

func (s *VIPService) SyncOrderRefund(ctx context.Context, orderNo string) (*VIPOrderRefundSyncResult, error) {
	var order model.VIPOrder
	if err := s.db.WithContext(ctx).Where("order_no = ?", strings.TrimSpace(orderNo)).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVIPOrderNotFound
		}
		return nil, err
	}
	if strings.TrimSpace(order.RefundNo) == "" || normalizeVIPRefundStatus(order.RefundStatus) == model.VIPRefundStatusNone {
		return nil, ErrVIPRefundNotStarted
	}
	result := &VIPOrderRefundSyncResult{Order: order}
	refund, err := s.payRegistry.QueryRefund(ctx, order.PayChannel, payment.QueryRefundRequest{
		OrderNo:  order.OrderNo,
		RefundNo: order.RefundNo,
	})
	if err != nil {
		return nil, err
	}
	result.Refund = refund
	if refund == nil {
		return result, nil
	}
	updated, err := s.applyOrderRefundResult(ctx, order.ID, refund, order.RefundAmount)
	if err != nil {
		return nil, err
	}
	result.Order = *updated
	result.Applied = true
	return result, nil
}

func (s *VIPService) applyOrderRefundResult(ctx context.Context, orderID uint, refund *payment.RefundResult, fallbackAmount int64) (*model.VIPOrder, error) {
	if refund == nil {
		return nil, errors.New("支付渠道未返回退款结果")
	}
	refundStatus := normalizeProviderRefundStatus(refund.RefundStatus)
	refundAmount := refund.AmountCents
	if refundAmount <= 0 {
		refundAmount = fallbackAmount
	}
	var refundedAt *time.Time
	if refundStatus == model.VIPRefundStatusRefunded {
		at := refund.RefundedAt
		if at.IsZero() {
			at = time.Now()
		}
		refundedAt = &at
		refund.RefundedAt = at
	}
	updates := map[string]any{
		"refund_status": refundStatus,
		"refund_id":     strings.TrimSpace(refund.RefundID),
		"refund_amount": refundAmount,
		"refunded_at":   refundedAt,
	}
	if err := s.db.WithContext(ctx).Model(&model.VIPOrder{}).Where("id = ?", orderID).Updates(updates).Error; err != nil {
		return nil, err
	}
	var order model.VIPOrder
	if err := s.db.WithContext(ctx).Preload("Plan").First(&order, orderID).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *VIPService) markOrderRefundFailed(ctx context.Context, orderID uint) error {
	return s.db.WithContext(ctx).Model(&model.VIPOrder{}).Where("id = ? AND refund_status <> ?", orderID, model.VIPRefundStatusRefunded).
		Update("refund_status", model.VIPRefundStatusFailed).Error
}

type VIPOrderListFilter struct {
	OrderNo      string
	UserID       uint
	PlanID       uint
	PayChannel   string
	Status       string
	RefundStatus string
}

func (s *VIPService) ListOrders(current, size int, filter VIPOrderListFilter) ([]model.VIPOrder, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}
	query := s.applyOrderFilter(s.db.Model(&model.VIPOrder{}), filter)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var records []model.VIPOrder
	err := query.Preload("Plan").Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error
	return records, total, err
}

func (s *VIPService) ExportOrders(filter VIPOrderListFilter, limit int) ([]model.VIPOrder, error) {
	if limit < 1 {
		limit = 1000
	}
	var records []model.VIPOrder
	err := s.applyOrderFilter(s.db.Model(&model.VIPOrder{}), filter).
		Preload("Plan").
		Order("id desc").
		Limit(limit).
		Find(&records).Error
	return records, err
}

type VIPOrderCloseExpiredResult struct {
	Closed      int64     `json:"closed"`
	ExpireHours int       `json:"expireHours"`
	Before      time.Time `json:"before"`
}

func (s *VIPService) CloseExpiredOrders(expireHours int, now time.Time) (*VIPOrderCloseExpiredResult, error) {
	if expireHours <= 0 {
		expireHours = DefaultVIPOrderExpireHours
	}
	cutoff := now.Add(-time.Duration(expireHours) * time.Hour)
	result := s.db.Model(&model.VIPOrder{}).
		Where("status = ? AND created_at < ?", model.VIPOrderStatusPending, cutoff).
		Update("status", model.VIPOrderStatusClosed)
	if result.Error != nil {
		return nil, result.Error
	}
	return &VIPOrderCloseExpiredResult{
		Closed:      result.RowsAffected,
		ExpireHours: expireHours,
		Before:      cutoff,
	}, nil
}

type MembershipExpireSyncResult struct {
	Expired int64     `json:"expired"`
	Before  time.Time `json:"before"`
}

func (s *VIPService) SyncExpiredMemberships(now time.Time) (*MembershipExpireSyncResult, error) {
	result := s.db.Model(&model.UserMembership{}).
		Where("status = ? AND expire_at <= ?", model.MembershipStatusActive, now).
		Update("status", model.MembershipStatusExpired)
	if result.Error != nil {
		return nil, result.Error
	}
	return &MembershipExpireSyncResult{
		Expired: result.RowsAffected,
		Before:  now,
	}, nil
}

func (s *VIPService) HasActiveMembership(userID uint, now time.Time) (bool, error) {
	membership, err := s.ActiveMembership(userID, now)
	if err != nil {
		return false, err
	}
	return membership != nil, nil
}

func (s *VIPService) ActiveMembership(userID uint, now time.Time) (*model.UserMembership, error) {
	var membership model.UserMembership
	err := s.db.Where("user_id = ? AND status = ? AND expire_at > ?", userID, model.MembershipStatusActive, now).
		Order("expire_at desc, id desc").
		First(&membership).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &membership, nil
}

func (s *VIPService) HasMembershipLevel(userID uint, requiredMemberType string, now time.Time) (bool, error) {
	membership, err := s.ActiveMembership(userID, now)
	if err != nil {
		return false, err
	}
	if membership == nil {
		return false, nil
	}
	return memberTypeAllows(membership.Level, requiredMemberType), nil
}

var memberTypeRank = map[string]int{
	"basic":   1,
	"vip":     2,
	"premium": 3,
	"svip":    4,
}

func memberTypeAllows(current, required string) bool {
	current = normalizeMemberType(current)
	required = normalizeMemberType(required)
	if required == "" {
		return current != ""
	}
	if current == "" {
		return false
	}
	currentRank, currentKnown := memberTypeRank[current]
	requiredRank, requiredKnown := memberTypeRank[required]
	if currentKnown && requiredKnown {
		return currentRank >= requiredRank
	}
	return current == required
}

func normalizeMemberType(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func normalizePayerAccount(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "")
	value = strings.ReplaceAll(value, "\t", "")
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	if len(value) > 128 {
		return value[:128]
	}
	return value
}

func (s *VIPService) applyOrderFilter(query *gorm.DB, filter VIPOrderListFilter) *gorm.DB {
	if filter.OrderNo != "" {
		query = query.Where("order_no LIKE ?", "%"+strings.TrimSpace(filter.OrderNo)+"%")
	}
	if filter.UserID > 0 {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.PlanID > 0 {
		query = query.Where("plan_id = ?", filter.PlanID)
	}
	if filter.PayChannel != "" {
		query = query.Where("pay_channel = ?", strings.TrimSpace(filter.PayChannel))
	}
	if filter.Status != "" {
		query = query.Where("status = ?", strings.TrimSpace(filter.Status))
	}
	if filter.RefundStatus != "" {
		query = query.Where("refund_status = ?", strings.TrimSpace(filter.RefundStatus))
	}
	return query
}

type MembershipListFilter struct {
	UserID uint
	Level  string
	PlanID uint
	Status string
}

func (s *VIPService) ListMemberships(current, size int, filter MembershipListFilter) ([]model.UserMembership, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}
	query := s.db.Model(&model.UserMembership{})
	if filter.UserID > 0 {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.Level != "" {
		query = query.Where("level = ?", filter.Level)
	}
	if filter.PlanID > 0 {
		query = query.Where("plan_id = ?", filter.PlanID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var records []model.UserMembership
	err := query.Preload("Plan").Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error
	return records, total, err
}

func makeOrderNo(userID uint) string {
	return fmt.Sprintf("VIP%d%d", time.Now().UnixNano(), userID)
}

func makeRefundNo(orderNo string) string {
	orderNo = strings.TrimSpace(orderNo)
	if len(orderNo) > 60 {
		orderNo = orderNo[len(orderNo)-60:]
	}
	return "RF" + orderNo
}

func normalizeVIPRefundStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "", model.VIPRefundStatusNone:
		return model.VIPRefundStatusNone
	case model.VIPRefundStatusPending:
		return model.VIPRefundStatusPending
	case model.VIPRefundStatusRefunded:
		return model.VIPRefundStatusRefunded
	case model.VIPRefundStatusFailed:
		return model.VIPRefundStatusFailed
	default:
		return strings.ToLower(strings.TrimSpace(status))
	}
}

func normalizeProviderRefundStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case model.VIPRefundStatusRefunded, "success", "succeeded":
		return model.VIPRefundStatusRefunded
	case model.VIPRefundStatusFailed, "closed", "fail":
		return model.VIPRefundStatusFailed
	default:
		return model.VIPRefundStatusPending
	}
}

func truncateRefundReason(reason string) string {
	reason = strings.TrimSpace(reason)
	if len(reason) > 255 {
		return reason[:255]
	}
	return reason
}
