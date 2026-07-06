package service

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/payment"
)

type vipOrderQueryTestProvider struct {
	result  *payment.QueryOrderResult
	err     error
	results map[string]*payment.QueryOrderResult
	errors  map[string]error
	refund  *payment.RefundResult
	refunds []payment.RefundRequest
}

func (p vipOrderQueryTestProvider) Channel() string {
	return "querytest"
}

func (p vipOrderQueryTestProvider) Prepay(context.Context, payment.PrepayRequest) (payment.PayParams, error) {
	return payment.PayParams{}, nil
}

func (p vipOrderQueryTestProvider) ParseNotify(*http.Request) (*payment.Notification, error) {
	return nil, payment.ErrInvalidNotify
}

func (p vipOrderQueryTestProvider) QueryOrder(_ context.Context, req payment.QueryOrderRequest) (*payment.QueryOrderResult, error) {
	if p.errors != nil {
		if err, ok := p.errors[req.OrderNo]; ok {
			return nil, err
		}
	}
	if p.results != nil {
		if result, ok := p.results[req.OrderNo]; ok {
			return result, nil
		}
	}
	return p.result, p.err
}

type vipOrderRefundTestProvider struct {
	result      *payment.RefundResult
	queryResult *payment.RefundResult
	err         error
	queryErr    error
	requests    *[]payment.RefundRequest
	queries     *[]payment.QueryRefundRequest
}

func (p vipOrderRefundTestProvider) Channel() string {
	return "refundtest"
}

func (p vipOrderRefundTestProvider) Prepay(context.Context, payment.PrepayRequest) (payment.PayParams, error) {
	return payment.PayParams{}, nil
}

func (p vipOrderRefundTestProvider) ParseNotify(*http.Request) (*payment.Notification, error) {
	return nil, payment.ErrInvalidNotify
}

func (p vipOrderRefundTestProvider) Refund(_ context.Context, req payment.RefundRequest) (*payment.RefundResult, error) {
	if p.requests != nil {
		*p.requests = append(*p.requests, req)
	}
	if p.err != nil {
		return nil, p.err
	}
	return p.result, nil
}

func (p vipOrderRefundTestProvider) QueryRefund(_ context.Context, req payment.QueryRefundRequest) (*payment.RefundResult, error) {
	if p.queries != nil {
		*p.queries = append(*p.queries, req)
	}
	if p.queryErr != nil {
		return nil, p.queryErr
	}
	return p.queryResult, nil
}

func TestVIPGetOrderDetailIncludesMembershipAndPointsWhenPaid(t *testing.T) {
	db := vipTestDB(t)
	now := time.Now()
	userID := uint(1000001)
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-1", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Points: 100, DurationDays: 31, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{
		OrderNo:       "VIPTESTPAID",
		UserID:        userID,
		PlanID:        plan.ID,
		PayChannel:    "wechat",
		AmountCents:   plan.PriceCents,
		Status:        model.VIPOrderStatusPaid,
		TransactionID: "wx-tx-1",
		PaidAt:        &now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserMembership{
		UserID:    userID,
		Level:     "vip",
		PlanID:    plan.ID,
		StartedAt: now,
		ExpireAt:  now.AddDate(0, 0, 31),
		Status:    model.MembershipStatusActive,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsAccount{UserID: userID, Balance: 100, Frozen: 0}).Error; err != nil {
		t.Fatal(err)
	}

	detail, err := NewVIPService(db, nil).GetOrderDetail(userID, "VIPTESTPAID")
	if err != nil {
		t.Fatalf("GetOrderDetail() error = %v", err)
	}
	if detail.Order.OrderNo != "VIPTESTPAID" || detail.Order.Plan == nil {
		t.Fatalf("unexpected order detail: %+v", detail.Order)
	}
	if detail.Membership == nil || detail.Membership.Level != "vip" {
		t.Fatalf("membership missing: %+v", detail.Membership)
	}
	if detail.Points == nil || detail.Points.Balance != 100 {
		t.Fatalf("points missing: %+v", detail.Points)
	}
}

func TestVIPGetOrderDetailOmitsBenefitsWhenPending(t *testing.T) {
	db := vipTestDB(t)
	userID := uint(1000001)
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-1", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{
		OrderNo:     "VIPTESTPENDING",
		UserID:      userID,
		PlanID:      plan.ID,
		PayChannel:  "wechat",
		AmountCents: plan.PriceCents,
		Status:      model.VIPOrderStatusPending,
	}).Error; err != nil {
		t.Fatal(err)
	}

	detail, err := NewVIPService(db, nil).GetOrderDetail(userID, "VIPTESTPENDING")
	if err != nil {
		t.Fatalf("GetOrderDetail() error = %v", err)
	}
	if detail.Order.OrderNo != "VIPTESTPENDING" || detail.Order.Plan == nil {
		t.Fatalf("unexpected order detail: %+v", detail.Order)
	}
	if detail.Membership != nil || detail.Points != nil {
		t.Fatalf("pending order should not include benefits: %+v", detail)
	}
}

func TestVIPCreateOrderRejectsMockPayWhenDisabled(t *testing.T) {
	db := vipTestDB(t)
	seedVIPPayTestData(t, db)
	svc := NewVIPService(db, payment.NewRegistry(payment.Config{}), WithVIPMockPay(false))
	_, err := svc.CreateOrder(context.Background(), CreateVIPOrderInput{
		UserID: 1000001,
		PlanID: 1,
	})
	if !errors.Is(err, ErrVIPMockPayDisabled) {
		t.Fatalf("expected mock pay disabled error, got %v", err)
	}
}

func TestVIPMockPayRejectsWhenDisabled(t *testing.T) {
	db := vipTestDB(t)
	seedVIPPayTestData(t, db)
	if err := db.Create(&model.VIPOrder{
		OrderNo:     "VIPMOCKPENDING",
		UserID:      1000001,
		PlanID:      1,
		PayChannel:  payment.ChannelMock,
		AmountCents: 990,
		Status:      model.VIPOrderStatusPending,
	}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewVIPService(db, payment.NewRegistry(payment.Config{}), WithVIPMockPay(false))
	_, err := svc.MockPay(1000001, "VIPMOCKPENDING")
	if !errors.Is(err, ErrVIPMockPayDisabled) {
		t.Fatalf("expected mock pay disabled error, got %v", err)
	}
}

func TestVIPExportOrdersFiltersAndPreloadsPlan(t *testing.T) {
	db := vipTestDB(t)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	orders := []model.VIPOrder{
		{OrderNo: "VIPPAID001", UserID: 1001, PlanID: plan.ID, PayChannel: "wechat", AmountCents: 990, Status: model.VIPOrderStatusPaid},
		{OrderNo: "VIPPENDING001", UserID: 1002, PlanID: plan.ID, PayChannel: "wechat", AmountCents: 990, Status: model.VIPOrderStatusPending},
		{OrderNo: "VIPPAID002", UserID: 1003, PlanID: plan.ID, PayChannel: "alipay", AmountCents: 990, Status: model.VIPOrderStatusPaid},
	}
	if err := db.Create(&orders).Error; err != nil {
		t.Fatal(err)
	}

	records, err := NewVIPService(db, nil).ExportOrders(VIPOrderListFilter{
		PayChannel: "wechat",
		Status:     model.VIPOrderStatusPaid,
	}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].OrderNo != "VIPPAID001" {
		t.Fatalf("unexpected records: %+v", records)
	}
	if records[0].Plan == nil || records[0].Plan.Name != "月卡" {
		t.Fatalf("plan not preloaded: %+v", records[0].Plan)
	}
}

func TestVIPCloseExpiredOrdersOnlyClosesOldPendingOrders(t *testing.T) {
	db := vipTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	orders := []model.VIPOrder{
		{OrderNo: "VIPOLDPENDING", UserID: 1001, PlanID: plan.ID, PayChannel: "wechat", AmountCents: 990, Status: model.VIPOrderStatusPending, CreatedAt: now.Add(-3 * time.Hour)},
		{OrderNo: "VIPRECENTPENDING", UserID: 1002, PlanID: plan.ID, PayChannel: "wechat", AmountCents: 990, Status: model.VIPOrderStatusPending, CreatedAt: now.Add(-30 * time.Minute)},
		{OrderNo: "VIPOLDPAID", UserID: 1003, PlanID: plan.ID, PayChannel: "wechat", AmountCents: 990, Status: model.VIPOrderStatusPaid, CreatedAt: now.Add(-3 * time.Hour)},
	}
	if err := db.Create(&orders).Error; err != nil {
		t.Fatal(err)
	}

	result, err := NewVIPService(db, nil).CloseExpiredOrders(2, now)
	if err != nil {
		t.Fatal(err)
	}
	if result.Closed != 1 || result.ExpireHours != 2 {
		t.Fatalf("unexpected close result: %+v", result)
	}
	assertVIPOrderStatus(t, db, "VIPOLDPENDING", model.VIPOrderStatusClosed)
	assertVIPOrderStatus(t, db, "VIPRECENTPENDING", model.VIPOrderStatusPending)
	assertVIPOrderStatus(t, db, "VIPOLDPAID", model.VIPOrderStatusPaid)
}

func TestVIPCloseExpiredOrdersUsesDefaultExpireHours(t *testing.T) {
	db := vipTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{
		OrderNo:     "VIPDEFAULTEXPIRED",
		UserID:      1001,
		PlanID:      plan.ID,
		PayChannel:  "wechat",
		AmountCents: 990,
		Status:      model.VIPOrderStatusPending,
		CreatedAt:   now.Add(-3 * time.Hour),
	}).Error; err != nil {
		t.Fatal(err)
	}

	result, err := NewVIPService(db, nil).CloseExpiredOrders(0, now)
	if err != nil {
		t.Fatal(err)
	}
	if result.Closed != 1 || result.ExpireHours != DefaultVIPOrderExpireHours {
		t.Fatalf("unexpected close result: %+v", result)
	}
}

func TestVIPSyncExpiredMembershipsOnlyExpiresActivePastDue(t *testing.T) {
	db := vipTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	memberships := []model.UserMembership{
		{UserID: 1001, Level: "vip", PlanID: plan.ID, StartedAt: now.AddDate(0, 0, -31), ExpireAt: now.Add(-time.Second), Status: model.MembershipStatusActive},
		{UserID: 1002, Level: "vip", PlanID: plan.ID, StartedAt: now, ExpireAt: now.Add(time.Hour), Status: model.MembershipStatusActive},
		{UserID: 1003, Level: "vip", PlanID: plan.ID, StartedAt: now.AddDate(0, 0, -40), ExpireAt: now.AddDate(0, 0, -9), Status: model.MembershipStatusExpired},
	}
	if err := db.Create(&memberships).Error; err != nil {
		t.Fatal(err)
	}

	result, err := NewVIPService(db, nil).SyncExpiredMemberships(now)
	if err != nil {
		t.Fatal(err)
	}
	if result.Expired != 1 || !result.Before.Equal(now) {
		t.Fatalf("unexpected sync result: %+v", result)
	}
	assertMembershipStatus(t, db, 1001, model.MembershipStatusExpired)
	assertMembershipStatus(t, db, 1002, model.MembershipStatusActive)
	assertMembershipStatus(t, db, 1003, model.MembershipStatusExpired)
}

func TestVIPSyncExpiredMembershipsExpiresAtCutoff(t *testing.T) {
	db := vipTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserMembership{
		UserID:    1001,
		Level:     "vip",
		PlanID:    plan.ID,
		StartedAt: now.AddDate(0, 0, -31),
		ExpireAt:  now,
		Status:    model.MembershipStatusActive,
	}).Error; err != nil {
		t.Fatal(err)
	}

	result, err := NewVIPService(db, nil).SyncExpiredMemberships(now)
	if err != nil {
		t.Fatal(err)
	}
	if result.Expired != 1 {
		t.Fatalf("expired = %d, want 1", result.Expired)
	}
	assertMembershipStatus(t, db, 1001, model.MembershipStatusExpired)
}

func TestVIPSyncOrderPaymentAppliesPaidQueryResult(t *testing.T) {
	db := vipTestDB(t)
	userID := uint(1000001)
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-1", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Points: 100, DurationDays: 31, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	paidAt := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	order := model.VIPOrder{
		OrderNo:     "VIPQUERYPAID",
		UserID:      userID,
		PlanID:      plan.ID,
		PayChannel:  "querytest",
		AmountCents: plan.PriceCents,
		Status:      model.VIPOrderStatusPending,
	}
	if err := db.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	registry := payment.NewRegistry(payment.Config{})
	registry.Register(vipOrderQueryTestProvider{result: &payment.QueryOrderResult{
		Channel:       "querytest",
		OrderNo:       order.OrderNo,
		TransactionID: "tx-query-1",
		PayerAccount:  " Payer-OpenID-1 ",
		AmountCents:   order.AmountCents,
		TradeStatus:   "SUCCESS",
		Paid:          true,
		PaidAt:        paidAt,
	}})

	result, err := NewVIPService(db, registry).SyncOrderPayment(context.Background(), order.OrderNo)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Applied || result.Query == nil || result.Membership == nil || result.Points == nil {
		t.Fatalf("unexpected sync result: %+v", result)
	}
	assertVIPOrderStatus(t, db, order.OrderNo, model.VIPOrderStatusPaid)
	assertMembershipStatus(t, db, userID, model.MembershipStatusActive)
	var saved model.VIPOrder
	if err := db.Where("order_no = ?", order.OrderNo).First(&saved).Error; err != nil {
		t.Fatal(err)
	}
	if saved.TransactionID != "tx-query-1" || saved.PaidAt == nil || !saved.PaidAt.Equal(paidAt) {
		t.Fatalf("unexpected saved order: %+v", saved)
	}
	if saved.PayerAccount != "payer-openid-1" {
		t.Fatalf("payer account = %q", saved.PayerAccount)
	}
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != plan.Points {
		t.Fatalf("balance = %d, want %d", account.Balance, plan.Points)
	}
}

func TestVIPSyncOrderPaymentLeavesPendingWhenQueryNotPaid(t *testing.T) {
	db := vipTestDB(t)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Points: 100, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	order := model.VIPOrder{OrderNo: "VIPQUERYPENDING", UserID: 1001, PlanID: plan.ID, PayChannel: "querytest", AmountCents: plan.PriceCents, Status: model.VIPOrderStatusPending}
	if err := db.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	registry := payment.NewRegistry(payment.Config{})
	registry.Register(vipOrderQueryTestProvider{result: &payment.QueryOrderResult{
		Channel:     "querytest",
		OrderNo:     order.OrderNo,
		TradeStatus: "NOTPAY",
		Paid:        false,
	}})

	result, err := NewVIPService(db, registry).SyncOrderPayment(context.Background(), order.OrderNo)
	if err != nil {
		t.Fatal(err)
	}
	if result.Applied || result.Query == nil {
		t.Fatalf("unexpected sync result: %+v", result)
	}
	assertVIPOrderStatus(t, db, order.OrderNo, model.VIPOrderStatusPending)
}

func TestVIPSyncOrderPaymentRejectsAmountMismatch(t *testing.T) {
	db := vipTestDB(t)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Points: 100, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	order := model.VIPOrder{OrderNo: "VIPQUERYBADAMOUNT", UserID: 1001, PlanID: plan.ID, PayChannel: "querytest", AmountCents: plan.PriceCents, Status: model.VIPOrderStatusPending}
	if err := db.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	registry := payment.NewRegistry(payment.Config{})
	registry.Register(vipOrderQueryTestProvider{result: &payment.QueryOrderResult{
		Channel:       "querytest",
		OrderNo:       order.OrderNo,
		TransactionID: "tx-query-1",
		AmountCents:   order.AmountCents + 1,
		TradeStatus:   "SUCCESS",
		Paid:          true,
	}})

	_, err := NewVIPService(db, registry).SyncOrderPayment(context.Background(), order.OrderNo)
	if !errors.Is(err, ErrVIPOrderAmountMismatch) {
		t.Fatalf("expected amount mismatch, got %v", err)
	}
	assertVIPOrderStatus(t, db, order.OrderNo, model.VIPOrderStatusPending)
}

func TestVIPReconcilePendingOrderPaymentsContinuesAfterPerOrderErrors(t *testing.T) {
	db := vipTestDB(t)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Points: 100, DurationDays: 31, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	for _, userID := range []uint{1001, 1002, 1003} {
		if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-reconcile-" + strconv.FormatUint(uint64(userID), 10), Status: model.AppUserStatusEnabled}).Error; err != nil {
			t.Fatal(err)
		}
	}
	orders := []model.VIPOrder{
		{OrderNo: "VIPRECONPAID", UserID: 1001, PlanID: plan.ID, PayChannel: "querytest", AmountCents: plan.PriceCents, Status: model.VIPOrderStatusPending},
		{OrderNo: "VIPRECONUNPAID", UserID: 1002, PlanID: plan.ID, PayChannel: "querytest", AmountCents: plan.PriceCents, Status: model.VIPOrderStatusPending},
		{OrderNo: "VIPRECONERR", UserID: 1003, PlanID: plan.ID, PayChannel: "querytest", AmountCents: plan.PriceCents, Status: model.VIPOrderStatusPending},
		{OrderNo: "VIPRECONPAIDOLD", UserID: 1003, PlanID: plan.ID, PayChannel: "querytest", AmountCents: plan.PriceCents, Status: model.VIPOrderStatusPaid},
	}
	if err := db.Create(&orders).Error; err != nil {
		t.Fatal(err)
	}
	paidAt := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	registry := payment.NewRegistry(payment.Config{})
	registry.Register(vipOrderQueryTestProvider{
		results: map[string]*payment.QueryOrderResult{
			"VIPRECONPAID": {
				Channel:       "querytest",
				OrderNo:       "VIPRECONPAID",
				TransactionID: "tx-reconcile-1",
				AmountCents:   plan.PriceCents,
				TradeStatus:   "SUCCESS",
				Paid:          true,
				PaidAt:        paidAt,
			},
			"VIPRECONUNPAID": {
				Channel:     "querytest",
				OrderNo:     "VIPRECONUNPAID",
				TradeStatus: "NOTPAY",
				Paid:        false,
			},
		},
		errors: map[string]error{
			"VIPRECONERR": errors.New("provider query failed"),
		},
	})

	result, err := NewVIPService(db, registry).ReconcilePendingOrderPayments(context.Background(), VIPOrderPaymentReconcileInput{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if result.Checked != 3 || result.Applied != 1 || result.Unpaid != 1 || result.Failed != 1 {
		t.Fatalf("unexpected reconcile result: %+v", result)
	}
	if len(result.Records) != 3 {
		t.Fatalf("records len = %d, want 3", len(result.Records))
	}
	assertVIPOrderStatus(t, db, "VIPRECONPAID", model.VIPOrderStatusPaid)
	assertVIPOrderStatus(t, db, "VIPRECONUNPAID", model.VIPOrderStatusPending)
	assertVIPOrderStatus(t, db, "VIPRECONERR", model.VIPOrderStatusPending)
	assertVIPOrderStatus(t, db, "VIPRECONPAIDOLD", model.VIPOrderStatusPaid)
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", 1001).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != plan.Points {
		t.Fatalf("balance = %d, want %d", account.Balance, plan.Points)
	}
}

func TestVIPRefundOrderPaymentMarksRefundedWithoutRevokingBenefits(t *testing.T) {
	db := vipTestDB(t)
	userID := uint(1001)
	if err := db.Create(&model.AppUser{ID: userID, OpenID: "openid-refund-1", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Points: 100, DurationDays: 31, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	order := model.VIPOrder{
		OrderNo:       "VIPREFUNDPAID",
		UserID:        userID,
		PlanID:        plan.ID,
		PayChannel:    "refundtest",
		AmountCents:   plan.PriceCents,
		Status:        model.VIPOrderStatusPaid,
		TransactionID: "tx-refund-1",
		PaidAt:        &now,
	}
	if err := db.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserMembership{UserID: userID, Level: "vip", PlanID: plan.ID, StartedAt: now, ExpireAt: now.AddDate(0, 0, 31), Status: model.MembershipStatusActive}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsAccount{UserID: userID, Balance: 100}).Error; err != nil {
		t.Fatal(err)
	}
	refundedAt := time.Date(2026, 7, 5, 13, 0, 0, 0, time.UTC)
	requests := []payment.RefundRequest{}
	registry := payment.NewRegistry(payment.Config{})
	registry.Register(vipOrderRefundTestProvider{
		requests: &requests,
		result: &payment.RefundResult{
			Channel:      "refundtest",
			OrderNo:      order.OrderNo,
			RefundNo:     makeRefundNo(order.OrderNo),
			RefundID:     "platform-refund-1",
			RefundStatus: payment.RefundStatusRefunded,
			AmountCents:  order.AmountCents,
			RefundedAt:   refundedAt,
		},
	})

	result, err := NewVIPService(db, registry).RefundOrderPayment(context.Background(), VIPOrderRefundInput{
		OrderNo: order.OrderNo,
		Reason:  "客服确认退款",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Order.RefundStatus != model.VIPRefundStatusRefunded || result.Order.Status != model.VIPOrderStatusPaid {
		t.Fatalf("unexpected order refund result: %+v", result.Order)
	}
	if len(requests) != 1 || requests[0].RefundNo != "RFVIPREFUNDPAID" || requests[0].AmountCents != order.AmountCents || requests[0].Reason != "客服确认退款" {
		t.Fatalf("unexpected refund request: %+v", requests)
	}
	assertMembershipStatus(t, db, userID, model.MembershipStatusActive)
	var account model.UserPointsAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Balance != 100 {
		t.Fatalf("balance = %d, want 100", account.Balance)
	}
}

func TestVIPRefundOrderPaymentReusesRefundNoAfterFailure(t *testing.T) {
	db := vipTestDB(t)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	order := model.VIPOrder{
		OrderNo:       "VIPREFUNDRETRY",
		UserID:        1001,
		PlanID:        plan.ID,
		PayChannel:    "refundtest",
		AmountCents:   plan.PriceCents,
		Status:        model.VIPOrderStatusPaid,
		TransactionID: "tx-refund-retry",
	}
	if err := db.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	requests := []payment.RefundRequest{}
	registry := payment.NewRegistry(payment.Config{})
	registry.Register(vipOrderRefundTestProvider{requests: &requests, err: errors.New("temporary provider error")})

	_, err := NewVIPService(db, registry).RefundOrderPayment(context.Background(), VIPOrderRefundInput{
		OrderNo: order.OrderNo,
		Reason:  "第一次失败",
	})
	if err == nil {
		t.Fatal("expected provider error")
	}
	var saved model.VIPOrder
	if err := db.Where("order_no = ?", order.OrderNo).First(&saved).Error; err != nil {
		t.Fatal(err)
	}
	if saved.RefundStatus != model.VIPRefundStatusFailed || saved.RefundNo != "RFVIPREFUNDRETRY" {
		t.Fatalf("unexpected failed refund order: %+v", saved)
	}

	_, err = NewVIPService(db, registry).RefundOrderPayment(context.Background(), VIPOrderRefundInput{
		OrderNo: order.OrderNo,
		Reason:  "第二次失败",
	})
	if err == nil {
		t.Fatal("expected provider error")
	}
	if len(requests) != 2 || requests[0].RefundNo != requests[1].RefundNo {
		t.Fatalf("refund no should be stable across retries: %+v", requests)
	}
}

func TestVIPRefundOrderPaymentRejectsInvalidOrders(t *testing.T) {
	db := vipTestDB(t)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{
		OrderNo:     "VIPREFUNDPENDING",
		UserID:      1001,
		PlanID:      plan.ID,
		PayChannel:  "refundtest",
		AmountCents: plan.PriceCents,
		Status:      model.VIPOrderStatusPending,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{
		OrderNo:      "VIPREFUNDDONE",
		UserID:       1002,
		PlanID:       plan.ID,
		PayChannel:   "refundtest",
		AmountCents:  plan.PriceCents,
		Status:       model.VIPOrderStatusPaid,
		RefundStatus: model.VIPRefundStatusRefunded,
		RefundNo:     "RFVIPREFUNDDONE",
	}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewVIPService(db, payment.NewRegistry(payment.Config{}))
	if _, err := svc.RefundOrderPayment(context.Background(), VIPOrderRefundInput{OrderNo: "VIPREFUNDPENDING"}); !errors.Is(err, ErrVIPOrderNotPaid) {
		t.Fatalf("expected not paid error, got %v", err)
	}
	if _, err := svc.RefundOrderPayment(context.Background(), VIPOrderRefundInput{OrderNo: "VIPREFUNDDONE"}); !errors.Is(err, ErrVIPOrderAlreadyRefunded) {
		t.Fatalf("expected already refunded error, got %v", err)
	}
}

func TestVIPSyncOrderRefundUpdatesPlatformRefundStatus(t *testing.T) {
	db := vipTestDB(t)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	order := model.VIPOrder{
		OrderNo:      "VIPREFUNDSYNC",
		UserID:       1001,
		PlanID:       plan.ID,
		PayChannel:   "refundtest",
		AmountCents:  plan.PriceCents,
		Status:       model.VIPOrderStatusPaid,
		RefundStatus: model.VIPRefundStatusPending,
		RefundNo:     "RFVIPREFUNDSYNC",
		RefundAmount: plan.PriceCents,
	}
	if err := db.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	refundedAt := time.Date(2026, 7, 5, 13, 0, 0, 0, time.UTC)
	queries := []payment.QueryRefundRequest{}
	registry := payment.NewRegistry(payment.Config{})
	registry.Register(vipOrderRefundTestProvider{
		queries: &queries,
		queryResult: &payment.RefundResult{
			Channel:      "refundtest",
			OrderNo:      order.OrderNo,
			RefundNo:     order.RefundNo,
			RefundID:     "platform-refund-sync",
			RefundStatus: payment.RefundStatusRefunded,
			AmountCents:  order.AmountCents,
			RefundedAt:   refundedAt,
		},
	})

	result, err := NewVIPService(db, registry).SyncOrderRefund(context.Background(), order.OrderNo)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Applied || result.Refund == nil || result.Order.RefundStatus != model.VIPRefundStatusRefunded || result.Order.RefundID != "platform-refund-sync" {
		t.Fatalf("unexpected sync result: %+v", result)
	}
	if len(queries) != 1 || queries[0].OrderNo != order.OrderNo || queries[0].RefundNo != order.RefundNo {
		t.Fatalf("unexpected refund query requests: %+v", queries)
	}
	var saved model.VIPOrder
	if err := db.Where("order_no = ?", order.OrderNo).First(&saved).Error; err != nil {
		t.Fatal(err)
	}
	if saved.RefundStatus != model.VIPRefundStatusRefunded || saved.RefundedAt == nil || !saved.RefundedAt.Equal(refundedAt) {
		t.Fatalf("unexpected saved refund order: %+v", saved)
	}
}

func TestVIPSyncOrderRefundRejectsOrdersWithoutRefundNo(t *testing.T) {
	db := vipTestDB(t)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{
		OrderNo:     "VIPNOREFUND",
		UserID:      1001,
		PlanID:      plan.ID,
		PayChannel:  "refundtest",
		AmountCents: plan.PriceCents,
		Status:      model.VIPOrderStatusPaid,
	}).Error; err != nil {
		t.Fatal(err)
	}

	_, err := NewVIPService(db, payment.NewRegistry(payment.Config{})).SyncOrderRefund(context.Background(), "VIPNOREFUND")
	if !errors.Is(err, ErrVIPRefundNotStarted) {
		t.Fatalf("expected refund not started error, got %v", err)
	}
}

func TestVIPHasActiveMembershipRequiresActiveFutureExpiry(t *testing.T) {
	db := vipTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	memberships := []model.UserMembership{
		{UserID: 1001, Level: "vip", PlanID: plan.ID, StartedAt: now, ExpireAt: now.Add(time.Hour), Status: model.MembershipStatusActive},
		{UserID: 1002, Level: "vip", PlanID: plan.ID, StartedAt: now.AddDate(0, 0, -31), ExpireAt: now.Add(-time.Second), Status: model.MembershipStatusActive},
		{UserID: 1003, Level: "vip", PlanID: plan.ID, StartedAt: now, ExpireAt: now.Add(time.Hour), Status: model.MembershipStatusExpired},
	}
	if err := db.Create(&memberships).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewVIPService(db, nil)

	ok, err := svc.HasActiveMembership(1001, now)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("user 1001 should have active membership")
	}
	for _, userID := range []uint{1002, 1003, 1004} {
		ok, err := svc.HasActiveMembership(userID, now)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			t.Fatalf("user %d should not have active membership", userID)
		}
	}
}

func TestVIPHasMembershipLevelUsesOrderedKnownLevels(t *testing.T) {
	db := vipTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	plan := model.VIPPlan{ID: 1, PlanKey: "premium", Name: "高级会员", MemberType: "premium", PriceCents: 1990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserMembership{
		UserID:    1001,
		Level:     "premium",
		PlanID:    plan.ID,
		StartedAt: now.AddDate(0, 0, -1),
		ExpireAt:  now.Add(time.Hour),
		Status:    model.MembershipStatusActive,
	}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewVIPService(db, nil)

	for _, required := range []string{"", "basic", "vip", "premium"} {
		ok, err := svc.HasMembershipLevel(1001, required, now)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("premium membership should satisfy %q", required)
		}
	}
	ok, err := svc.HasMembershipLevel(1001, "svip", now)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("premium membership should not satisfy svip")
	}
}

func TestVIPHasMembershipLevelRequiresExactMatchForUnknownLevels(t *testing.T) {
	db := vipTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	plan := model.VIPPlan{ID: 1, PlanKey: "partner", Name: "合作会员", MemberType: "partner", PriceCents: 1990, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserMembership{
		UserID:    1001,
		Level:     "partner",
		PlanID:    plan.ID,
		StartedAt: now.AddDate(0, 0, -1),
		ExpireAt:  now.Add(time.Hour),
		Status:    model.MembershipStatusActive,
	}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewVIPService(db, nil)

	ok, err := svc.HasMembershipLevel(1001, "partner", now)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("unknown level should satisfy exact same required level")
	}
	ok, err = svc.HasMembershipLevel(1001, "vip", now)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("unknown level should not satisfy a different known level")
	}
}

func seedVIPPayTestData(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := db.Create(&model.AppUser{ID: 1000001, OpenID: "openid-1", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	plan := model.VIPPlan{ID: 1, PlanKey: "monthly", Name: "月卡", MemberType: "vip", PriceCents: 990, Points: 100, DurationDays: 31, Status: model.ContentStatusEnabled}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
}

func vipTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.AppUser{},
		&model.VIPPlan{},
		&model.VIPOrder{},
		&model.UserMembership{},
		&model.UserPointsAccount{},
		&model.UserPointsLedger{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func assertVIPOrderStatus(t *testing.T, db *gorm.DB, orderNo, status string) {
	t.Helper()
	var order model.VIPOrder
	if err := db.Where("order_no = ?", orderNo).First(&order).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != status {
		t.Fatalf("%s status = %s, want %s", orderNo, order.Status, status)
	}
}

func assertMembershipStatus(t *testing.T, db *gorm.DB, userID uint, status string) {
	t.Helper()
	var membership model.UserMembership
	if err := db.Where("user_id = ?", userID).First(&membership).Error; err != nil {
		t.Fatal(err)
	}
	if membership.Status != status {
		t.Fatalf("user %d membership status = %s, want %s", userID, membership.Status, status)
	}
}
