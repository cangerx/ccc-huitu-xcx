package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
)

type fakeWechatSubscribeSender struct {
	calls []WechatSubscribeMessageInput
	err   error
}

func (s *fakeWechatSubscribeSender) Send(ctx context.Context, in WechatSubscribeMessageInput) error {
	s.calls = append(s.calls, in)
	return s.err
}

func TestEngagementExportInvitesOrdersByLatestAndLimits(t *testing.T) {
	db := engagementServiceTestDB(t)
	records := []model.InviteRelation{
		{InviterID: 1001, InviteeID: 2001, InviteCode: "AI001001", RewardStatus: model.InviteRewardGranted},
		{InviterID: 1002, InviteeID: 2002, InviteCode: "AI001002", RewardStatus: model.InviteRewardPending},
		{InviterID: 1003, InviteeID: 2003, InviteCode: "AI001003", RewardStatus: model.InviteRewardGranted},
	}
	if err := db.Create(&records).Error; err != nil {
		t.Fatal(err)
	}

	exported, err := NewEngagementService(db).ExportInvites(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(exported) != 2 {
		t.Fatalf("len = %d, want 2", len(exported))
	}
	if exported[0].InviteCode != "AI001003" || exported[1].InviteCode != "AI001002" {
		t.Fatalf("unexpected order: %+v", exported)
	}
}

func TestBindInviteGrantsRewardForEligibleNewUser(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{Name: "默认邀请奖励", RewardPoints: 30, Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}

	relation, err := NewEngagementService(db).BindInvite(1000002, "AI1000001")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardGranted {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	var ledgerCount int64
	if err := db.Model(&model.UserPointsLedger{}).
		Where("user_id = ? AND biz_type = ?", 1000001, PointsBizInvite).
		Count(&ledgerCount).Error; err != nil {
		t.Fatal(err)
	}
	if ledgerCount != 1 {
		t.Fatalf("ledger count = %d, want 1", ledgerCount)
	}
	if relation.BindIP != "" {
		t.Fatalf("bind ip = %q, want empty", relation.BindIP)
	}
}

func TestBindInviteWithIPSavesBindIP(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{Name: "默认邀请奖励", RewardPoints: 30, Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}

	relation, err := NewEngagementService(db).BindInviteWithIP(1000002, "AI1000001", " 203.0.113.9 ")
	if err != nil {
		t.Fatal(err)
	}
	if relation.BindIP != "203.0.113.9" {
		t.Fatalf("bind ip = %q", relation.BindIP)
	}
}

func TestBindInviteBlocksRewardWhenInviterHasNoPaidOrder(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{
		Name:                       "默认邀请奖励",
		RewardPoints:               30,
		BindWindowDays:             defaultInviteRewardBindWindowDays,
		DailyRewardLimit:           defaultInviteRewardDailyLimit,
		BlockSamePhone:             true,
		RequireInviterPaidVIPOrder: true,
		Enabled:                    true,
	}).Error; err != nil {
		t.Fatal(err)
	}

	relation, err := NewEngagementService(db).BindInvite(1000002, "AI1000001")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "邀请人无已支付会员订单" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteGrantsRewardWhenInviterHasPaidOrder(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{
		Name:                       "默认邀请奖励",
		RewardPoints:               30,
		BindWindowDays:             defaultInviteRewardBindWindowDays,
		DailyRewardLimit:           defaultInviteRewardDailyLimit,
		BlockSamePhone:             true,
		RequireInviterPaidVIPOrder: true,
		Enabled:                    true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{
		OrderNo:     "VIPINVITERPAID",
		UserID:      1000001,
		PlanID:      1,
		PayChannel:  "mock",
		AmountCents: 990,
		Status:      model.VIPOrderStatusPaid,
	}).Error; err != nil {
		t.Fatal(err)
	}

	relation, err := NewEngagementService(db).BindInvite(1000002, "AI1000001")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardGranted {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	var ledgerCount int64
	if err := db.Model(&model.UserPointsLedger{}).
		Where("user_id = ? AND biz_type = ?", 1000001, PointsBizInvite).
		Count(&ledgerCount).Error; err != nil {
		t.Fatal(err)
	}
	if ledgerCount != 1 {
		t.Fatalf("ledger count = %d, want 1", ledgerCount)
	}
}

func TestBindInviteBlocksRewardForSamePhone(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000001", now)
	if err := db.Create(&model.InviteRewardRule{Name: "默认邀请奖励", RewardPoints: 30, Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}

	relation, err := NewEngagementService(db).BindInvite(1000002, "AI1000001")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "邀请人与被邀请人手机号相同" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteBlocksRewardForOldInvitee(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now.AddDate(0, 0, -8))
	if err := db.Create(&model.InviteRewardRule{Name: "默认邀请奖励", RewardPoints: 30, Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}

	relation, err := NewEngagementService(db).BindInvite(1000002, "AI1000001")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "被邀请人注册超过7天" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteBlocksRewardAfterDailyLimit(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{Name: "默认邀请奖励", RewardPoints: 30, Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < defaultInviteRewardDailyLimit; i += 1 {
		relation := model.InviteRelation{
			InviterID:    1000001,
			InviteeID:    uint(2000000 + i),
			InviteCode:   "AI1000001",
			RewardStatus: model.InviteRewardGranted,
			CreatedAt:    now,
		}
		if err := db.Create(&relation).Error; err != nil {
			t.Fatal(err)
		}
	}

	relation, err := NewEngagementService(db).BindInvite(1000002, "AI1000001")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "邀请人当日奖励已达上限" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteBlocksRewardForBlockedIP(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{
		Name:               "默认邀请奖励",
		RewardPoints:       30,
		BindWindowDays:     defaultInviteRewardBindWindowDays,
		DailyRewardLimit:   defaultInviteRewardDailyLimit,
		DailyIPRewardLimit: defaultInviteRewardDailyIPLimit,
		BlockedIPs:         "203.0.113.9\n198.51.100.8",
		BlockSamePhone:     true,
		Enabled:            true,
	}).Error; err != nil {
		t.Fatal(err)
	}

	relation, err := NewEngagementService(db).BindInviteWithIP(1000002, "AI1000001", "203.0.113.9")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "绑定IP命中黑名单" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteBlocksRewardForBlockedUserID(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{
		Name:             "默认邀请奖励",
		RewardPoints:     30,
		BlockedUserIDs:   "1000002, 1000002\ninvalid",
		BlockSamePhone:   true,
		BindWindowDays:   defaultInviteRewardBindWindowDays,
		DailyRewardLimit: defaultInviteRewardDailyLimit,
		Enabled:          true,
	}).Error; err != nil {
		t.Fatal(err)
	}

	relation, err := NewEngagementService(db).BindInvite(1000002, "AI1000001")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "被邀请人命中用户黑名单" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteBlocksRewardForBlockedPhone(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "138-0000-0001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{
		Name:             "默认邀请奖励",
		RewardPoints:     30,
		BlockedPhones:    "13800000001\n13900000000",
		BlockSamePhone:   true,
		BindWindowDays:   defaultInviteRewardBindWindowDays,
		DailyRewardLimit: defaultInviteRewardDailyLimit,
		Enabled:          true,
	}).Error; err != nil {
		t.Fatal(err)
	}

	relation, err := NewEngagementService(db).BindInvite(1000002, "AI1000001")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "邀请人手机号命中黑名单" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteBlocksRewardForSamePayerAccount(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{
		Name:                   "默认邀请奖励",
		RewardPoints:           30,
		BindWindowDays:         defaultInviteRewardBindWindowDays,
		DailyRewardLimit:       defaultInviteRewardDailyLimit,
		DailyPayerAccountLimit: defaultInviteRewardDailyPayerLimit,
		BlockSamePhone:         true,
		BlockSamePayerAccount:  true,
		Enabled:                true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedPaidVIPOrderWithPayer(t, db, "VIPINVITERPAYER", 1000001, "payer-shared")
	seedPaidVIPOrderWithPayer(t, db, "VIPINVITEEPAYER", 1000002, " PAYER-SHARED ")

	relation, err := NewEngagementService(db).BindInvite(1000002, "AI1000001")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "邀请人与被邀请人支付账号相同" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteBlocksRewardForBlockedPayerAccount(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{
		Name:                   "默认邀请奖励",
		RewardPoints:           30,
		BindWindowDays:         defaultInviteRewardBindWindowDays,
		DailyRewardLimit:       defaultInviteRewardDailyLimit,
		DailyPayerAccountLimit: defaultInviteRewardDailyPayerLimit,
		BlockedPayerAccounts:   "payer-blocked\nother-payer",
		BlockSamePhone:         true,
		BlockSamePayerAccount:  true,
		Enabled:                true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedPaidVIPOrderWithPayer(t, db, "VIPINVITEEPAYER", 1000002, " PAYER-BLOCKED ")

	relation, err := NewEngagementService(db).BindInvite(1000002, "AI1000001")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "被邀请人支付账号命中黑名单" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteBlocksRewardAfterDailyPayerAccountLimit(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{
		Name:                   "默认邀请奖励",
		RewardPoints:           30,
		BindWindowDays:         defaultInviteRewardBindWindowDays,
		DailyRewardLimit:       defaultInviteRewardDailyLimit,
		DailyPayerAccountLimit: 2,
		BlockSamePhone:         true,
		BlockSamePayerAccount:  true,
		Enabled:                true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i += 1 {
		inviteeID := uint(2000000 + i)
		seedInviteUser(t, db, inviteeID, "openid-existing-"+string(rune('0'+i)), "", now)
		relation := model.InviteRelation{
			InviterID:    uint(3000000 + i),
			InviteeID:    inviteeID,
			InviteCode:   "AI3000000",
			RewardStatus: model.InviteRewardGranted,
			CreatedAt:    now,
		}
		if err := db.Create(&relation).Error; err != nil {
			t.Fatal(err)
		}
		seedPaidVIPOrderWithPayer(t, db, "VIPDAILYPAYER"+time.Duration(i).String(), inviteeID, "payer-daily-limit")
	}
	seedPaidVIPOrderWithPayer(t, db, "VIPINVITEEPAYER", 1000002, "payer-daily-limit")

	relation, err := NewEngagementService(db).BindInvite(1000002, "AI1000001")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "支付账号当日奖励已达上限" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteBlocksRewardAfterDailyIPLimit(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{
		Name:               "默认邀请奖励",
		RewardPoints:       30,
		BindWindowDays:     defaultInviteRewardBindWindowDays,
		DailyRewardLimit:   defaultInviteRewardDailyLimit,
		DailyIPRewardLimit: 2,
		BlockSamePhone:     true,
		Enabled:            true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i += 1 {
		relation := model.InviteRelation{
			InviterID:    uint(3000000 + i),
			InviteeID:    uint(4000000 + i),
			InviteCode:   "AI3000000",
			BindIP:       "203.0.113.9",
			RewardStatus: model.InviteRewardGranted,
			CreatedAt:    now,
		}
		if err := db.Create(&relation).Error; err != nil {
			t.Fatal(err)
		}
	}

	relation, err := NewEngagementService(db).BindInviteWithIP(1000002, "AI1000001", "203.0.113.9")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "绑定IP当日奖励已达上限" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteBlocksRewardForBlockedDeviceFingerprint(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{
		Name:                      "默认邀请奖励",
		RewardPoints:              30,
		BindWindowDays:            defaultInviteRewardBindWindowDays,
		DailyRewardLimit:          defaultInviteRewardDailyLimit,
		DailyDeviceRewardLimit:    defaultInviteRewardDailyDeviceLimit,
		BlockedDeviceFingerprints: "device-abc\nother-device",
		BlockSamePhone:            true,
		Enabled:                   true,
	}).Error; err != nil {
		t.Fatal(err)
	}

	relation, err := NewEngagementService(db).BindInviteWithRisk(1000002, "AI1000001", "203.0.113.9", " Device-ABC ")
	if err != nil {
		t.Fatal(err)
	}
	if relation.DeviceFingerprint != "device-abc" {
		t.Fatalf("device fingerprint = %q", relation.DeviceFingerprint)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "设备指纹命中黑名单" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestBindInviteBlocksRewardAfterDailyDeviceLimit(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	seedInviteUser(t, db, 1000001, "openid-inviter", "13800000001", now.Add(-24*time.Hour))
	seedInviteUser(t, db, 1000002, "openid-invitee", "13800000002", now)
	if err := db.Create(&model.InviteRewardRule{
		Name:                   "默认邀请奖励",
		RewardPoints:           30,
		BindWindowDays:         defaultInviteRewardBindWindowDays,
		DailyRewardLimit:       defaultInviteRewardDailyLimit,
		DailyDeviceRewardLimit: 2,
		BlockSamePhone:         true,
		Enabled:                true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i += 1 {
		relation := model.InviteRelation{
			InviterID:         uint(3000000 + i),
			InviteeID:         uint(4000000 + i),
			InviteCode:        "AI3000000",
			DeviceFingerprint: "device-daily-limit",
			RewardStatus:      model.InviteRewardGranted,
			CreatedAt:         now,
		}
		if err := db.Create(&relation).Error; err != nil {
			t.Fatal(err)
		}
	}

	relation, err := NewEngagementService(db).BindInviteWithRisk(1000002, "AI1000001", "203.0.113.9", "device-daily-limit")
	if err != nil {
		t.Fatal(err)
	}
	if relation.RewardStatus != model.InviteRewardBlocked {
		t.Fatalf("reward status = %s", relation.RewardStatus)
	}
	if relation.RewardBlockReason != "设备当日奖励已达上限" {
		t.Fatalf("block reason = %q", relation.RewardBlockReason)
	}
	assertNoInviteRewardLedger(t, db, 1000001)
}

func TestEngagementUpdateRewardRulePersistsRiskControls(t *testing.T) {
	db := engagementServiceTestDB(t)
	rule := model.InviteRewardRule{Name: "默认邀请奖励", RewardPoints: 30, Enabled: true}
	if err := db.Create(&rule).Error; err != nil {
		t.Fatal(err)
	}

	err := NewEngagementService(db).UpdateRewardRule(rule.ID, UpdateInviteRewardRuleInput{
		RewardPoints:               50,
		BindWindowDays:             3,
		DailyRewardLimit:           5,
		DailyIPRewardLimit:         2,
		DailyDeviceRewardLimit:     4,
		DailyPayerAccountLimit:     6,
		BlockedIPs:                 "203.0.113.9, 203.0.113.9\n198.51.100.8",
		BlockedUserIDs:             "1001,abc,1002,1001",
		BlockedPhones:              "138-0000-0001, 13800000002,13800000001",
		BlockedDeviceFingerprints:  "Device-A, device-a\ndevice-b",
		BlockedPayerAccounts:       "Payer-A, payer-a\npayer-b",
		BlockSamePhone:             false,
		BlockSamePayerAccount:      false,
		RequireInviterPaidVIPOrder: true,
		Enabled:                    false,
	})
	if err != nil {
		t.Fatal(err)
	}
	var saved model.InviteRewardRule
	if err := db.First(&saved, rule.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.RewardPoints != 50 || saved.BindWindowDays != 3 || saved.DailyRewardLimit != 5 ||
		saved.DailyIPRewardLimit != 2 || saved.DailyDeviceRewardLimit != 4 || saved.DailyPayerAccountLimit != 6 ||
		saved.BlockedIPs != "203.0.113.9\n198.51.100.8" ||
		saved.BlockedUserIDs != "1001\n1002" || saved.BlockedPhones != "13800000001\n13800000002" ||
		saved.BlockedDeviceFingerprints != "device-a\ndevice-b" || saved.BlockedPayerAccounts != "payer-a\npayer-b" ||
		saved.BlockSamePhone || saved.BlockSamePayerAccount || !saved.RequireInviterPaidVIPOrder || saved.Enabled {
		t.Fatalf("unexpected saved rule: %+v", saved)
	}
}

func TestEngagementSeedDefaultRewardRuleBackfillsRiskDefaults(t *testing.T) {
	db := engagementServiceTestDB(t)
	if err := db.Create(&model.InviteRewardRule{Name: "默认邀请奖励", RewardPoints: 30, Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}

	if err := NewEngagementService(db).SeedDefaultRewardRule(); err != nil {
		t.Fatal(err)
	}
	var saved model.InviteRewardRule
	if err := db.Where("name = ?", "默认邀请奖励").First(&saved).Error; err != nil {
		t.Fatal(err)
	}
	if saved.BindWindowDays != defaultInviteRewardBindWindowDays || saved.DailyRewardLimit != defaultInviteRewardDailyLimit ||
		saved.DailyIPRewardLimit != defaultInviteRewardDailyIPLimit || saved.DailyDeviceRewardLimit != defaultInviteRewardDailyDeviceLimit ||
		saved.DailyPayerAccountLimit != defaultInviteRewardDailyPayerLimit {
		t.Fatalf("unexpected defaults: %+v", saved)
	}
}

func TestHandleFeedbackSendsWechatSubscribeMessage(t *testing.T) {
	db := engagementServiceTestDB(t)
	if err := db.Create(&model.AppUser{ID: 1000001, OpenID: "openid-feedback", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserFeedback{ID: 1, UserID: 1000001, Content: "生成结果异常", Status: model.FeedbackStatusPending}).Error; err != nil {
		t.Fatal(err)
	}
	sender := &fakeWechatSubscribeSender{}
	svc := NewEngagementServiceWithConfig(db, testSubscribeWechatConfig(), nil)
	svc.subscribeFactory = func(cfg config.WechatMiniAppConfig) wechatSubscribeSender {
		if cfg.FeedbackReplyTemplateID != "tmpl-feedback" {
			t.Fatalf("template id = %q", cfg.FeedbackReplyTemplateID)
		}
		return sender
	}

	if err := svc.HandleFeedback(1, 9, "已定位问题并修复"); err != nil {
		t.Fatal(err)
	}

	if len(sender.calls) != 1 {
		t.Fatalf("send calls = %d", len(sender.calls))
	}
	call := sender.calls[0]
	if call.ToUser != "openid-feedback" || call.Page != "/pages/feedback/feedback" ||
		call.Data["thing1"].Value != "生成结果异常" || call.Data["thing2"].Value != "已定位问题并修复" {
		t.Fatalf("unexpected send input: %+v", call)
	}
	var notification model.UserNotification
	if err := db.Where("source_type = ? AND source_id = ?", "feedback", 1).First(&notification).Error; err != nil {
		t.Fatal(err)
	}
	if notification.ExternalChannel != model.NotificationExternalChannelWechatSubscribe ||
		notification.ExternalStatus != model.NotificationExternalStatusSent ||
		notification.ExternalError != "" ||
		notification.ExternalSentAt == nil {
		t.Fatalf("unexpected notification delivery status: %+v", notification)
	}
}

func TestHandleFeedbackRecordsSubscribeFailureWithoutFailing(t *testing.T) {
	db := engagementServiceTestDB(t)
	if err := db.Create(&model.AppUser{ID: 1000001, OpenID: "openid-feedback", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserFeedback{ID: 1, UserID: 1000001, Content: "生成结果异常", Status: model.FeedbackStatusPending}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewEngagementServiceWithConfig(db, testSubscribeWechatConfig(), nil)
	svc.subscribeFactory = func(cfg config.WechatMiniAppConfig) wechatSubscribeSender {
		return &fakeWechatSubscribeSender{err: errors.New("wechat refused")}
	}

	if err := svc.HandleFeedback(1, 9, "已处理"); err != nil {
		t.Fatal(err)
	}

	var notification model.UserNotification
	if err := db.Where("source_type = ? AND source_id = ?", "feedback", 1).First(&notification).Error; err != nil {
		t.Fatal(err)
	}
	if notification.ExternalStatus != model.NotificationExternalStatusFailed ||
		notification.ExternalError != "wechat refused" ||
		notification.ExternalSentAt != nil {
		t.Fatalf("unexpected notification delivery status: %+v", notification)
	}
	var feedback model.UserFeedback
	if err := db.First(&feedback, 1).Error; err != nil {
		t.Fatal(err)
	}
	if feedback.Status != model.FeedbackStatusHandled {
		t.Fatalf("feedback status = %s", feedback.Status)
	}
}

func TestHandleFeedbackSkipsSubscribeMessageWhenDisabled(t *testing.T) {
	db := engagementServiceTestDB(t)
	if err := db.Create(&model.AppUser{ID: 1000001, OpenID: "openid-feedback", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserFeedback{ID: 1, UserID: 1000001, Content: "生成结果异常", Status: model.FeedbackStatusPending}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewEngagementServiceWithConfig(db, config.WechatMiniAppConfig{EnableSubscribeMessage: false}, nil)
	svc.subscribeFactory = func(cfg config.WechatMiniAppConfig) wechatSubscribeSender {
		t.Fatal("subscribe sender should not be called")
		return nil
	}

	if err := svc.HandleFeedback(1, 9, "已处理"); err != nil {
		t.Fatal(err)
	}

	var notification model.UserNotification
	if err := db.Where("source_type = ? AND source_id = ?", "feedback", 1).First(&notification).Error; err != nil {
		t.Fatal(err)
	}
	if notification.ExternalStatus != model.NotificationExternalStatusSkipped ||
		notification.ExternalError != "订阅消息未开启" ||
		notification.ExternalSentAt != nil {
		t.Fatalf("unexpected notification delivery status: %+v", notification)
	}
}

func TestRetryFeedbackSubscribeMessagesRetriesFailedNotification(t *testing.T) {
	db := engagementServiceTestDB(t)
	if err := db.Create(&model.AppUser{ID: 1000001, OpenID: "openid-feedback", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	handledAt := time.Now().Add(-time.Hour)
	if err := db.Create(&model.UserFeedback{ID: 1, UserID: 1000001, Content: "生成结果异常", Status: model.FeedbackStatusHandled, Reply: "已处理", HandledAt: &handledAt}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserNotification{
		ID:              10,
		UserID:          1000001,
		Type:            model.NotificationTypeFeedbackReply,
		Title:           "你的反馈有新回复",
		Content:         "已处理",
		Link:            "/pages/feedback/feedback",
		SourceType:      "feedback",
		SourceID:        1,
		ExternalChannel: model.NotificationExternalChannelWechatSubscribe,
		ExternalStatus:  model.NotificationExternalStatusFailed,
		ExternalError:   "temporary failure",
		UpdatedAt:       time.Now().Add(-time.Hour),
	}).Error; err != nil {
		t.Fatal(err)
	}
	sender := &fakeWechatSubscribeSender{}
	svc := NewEngagementServiceWithConfig(db, testSubscribeWechatConfig(), nil)
	svc.subscribeFactory = func(cfg config.WechatMiniAppConfig) wechatSubscribeSender {
		return sender
	}

	result, err := svc.RetryFeedbackSubscribeMessages(context.Background(), FeedbackSubscribeRetryInput{Limit: 10, Before: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if result.Scanned != 1 || result.Retried != 1 || result.Sent != 1 || result.Failed != 0 || result.Skipped != 0 {
		t.Fatalf("unexpected retry result: %+v", result)
	}
	if len(sender.calls) != 1 || sender.calls[0].ToUser != "openid-feedback" {
		t.Fatalf("unexpected send calls: %+v", sender.calls)
	}
	var notification model.UserNotification
	if err := db.First(&notification, 10).Error; err != nil {
		t.Fatal(err)
	}
	if notification.ExternalStatus != model.NotificationExternalStatusSent || notification.ExternalError != "" || notification.ExternalSentAt == nil {
		t.Fatalf("unexpected notification after retry: %+v", notification)
	}
}

func TestRetryFeedbackSubscribeMessagesSkipsUserRefusal(t *testing.T) {
	db := engagementServiceTestDB(t)
	if err := db.Create(&model.AppUser{ID: 1000001, OpenID: "openid-feedback", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserFeedback{ID: 1, UserID: 1000001, Content: "生成结果异常", Status: model.FeedbackStatusHandled, Reply: "已处理"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserNotification{
		ID:             10,
		UserID:         1000001,
		Type:           model.NotificationTypeFeedbackReply,
		Title:          "你的反馈有新回复",
		Content:        "已处理",
		SourceType:     "feedback",
		SourceID:       1,
		ExternalStatus: model.NotificationExternalStatusFailed,
		UpdatedAt:      time.Now().Add(-time.Hour),
	}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewEngagementServiceWithConfig(db, testSubscribeWechatConfig(), nil)
	svc.subscribeFactory = func(cfg config.WechatMiniAppConfig) wechatSubscribeSender {
		return &fakeWechatSubscribeSender{err: errors.New("微信订阅消息发送失败: errcode=43101 errmsg=user refuse to accept the msg")}
	}

	result, err := svc.RetryFeedbackSubscribeMessages(context.Background(), FeedbackSubscribeRetryInput{Limit: 10, Before: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if result.Scanned != 1 || result.Retried != 1 || result.Sent != 0 || result.Failed != 0 || result.Skipped != 1 {
		t.Fatalf("unexpected retry result: %+v", result)
	}
	var notification model.UserNotification
	if err := db.First(&notification, 10).Error; err != nil {
		t.Fatal(err)
	}
	if notification.ExternalStatus != model.NotificationExternalStatusSkipped ||
		!strings.Contains(notification.ExternalError, "用户未授权订阅或已拒收") {
		t.Fatalf("unexpected notification after retry: %+v", notification)
	}
}

func TestRetryFeedbackSubscribeMessagesDoesNotRewriteFailuresWhenDisabled(t *testing.T) {
	db := engagementServiceTestDB(t)
	if err := db.Create(&model.UserNotification{
		ID:             10,
		UserID:         1000001,
		Type:           model.NotificationTypeFeedbackReply,
		Title:          "你的反馈有新回复",
		Content:        "已处理",
		SourceType:     "feedback",
		SourceID:       1,
		ExternalStatus: model.NotificationExternalStatusFailed,
		ExternalError:  "temporary failure",
		UpdatedAt:      time.Now().Add(-time.Hour),
	}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewEngagementServiceWithConfig(db, config.WechatMiniAppConfig{EnableSubscribeMessage: false}, nil)
	svc.subscribeFactory = func(cfg config.WechatMiniAppConfig) wechatSubscribeSender {
		t.Fatal("subscribe sender should not be called")
		return nil
	}

	result, err := svc.RetryFeedbackSubscribeMessages(context.Background(), FeedbackSubscribeRetryInput{Limit: 10, Before: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if result.Scanned != 0 || result.Retried != 0 {
		t.Fatalf("unexpected retry result: %+v", result)
	}
	var notification model.UserNotification
	if err := db.First(&notification, 10).Error; err != nil {
		t.Fatal(err)
	}
	if notification.ExternalStatus != model.NotificationExternalStatusFailed || notification.ExternalError != "temporary failure" {
		t.Fatalf("notification should stay failed: %+v", notification)
	}
}

func testSubscribeWechatConfig() config.WechatMiniAppConfig {
	return config.WechatMiniAppConfig{
		AppID:                   "appid-feedback",
		Secret:                  "secret-feedback",
		EnableSubscribeMessage:  true,
		FeedbackReplyTemplateID: "tmpl-feedback",
	}
}

func engagementServiceTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.AppUser{}, &model.UserFeedback{}, &model.UserNotification{}, &model.InviteRelation{}, &model.InviteRewardRule{}, &model.UserPointsAccount{}, &model.UserPointsLedger{}, &model.VIPOrder{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedInviteUser(t *testing.T, db *gorm.DB, id uint, openID, phone string, createdAt time.Time) {
	t.Helper()
	user := model.AppUser{
		ID:        id,
		OpenID:    openID,
		Phone:     phone,
		Status:    model.AppUserStatusEnabled,
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
}

func assertNoInviteRewardLedger(t *testing.T, db *gorm.DB, userID uint) {
	t.Helper()
	var ledgerCount int64
	if err := db.Model(&model.UserPointsLedger{}).
		Where("user_id = ? AND biz_type = ?", userID, PointsBizInvite).
		Count(&ledgerCount).Error; err != nil {
		t.Fatal(err)
	}
	if ledgerCount != 0 {
		t.Fatalf("ledger count = %d, want 0", ledgerCount)
	}
}

func seedPaidVIPOrderWithPayer(t *testing.T, db *gorm.DB, orderNo string, userID uint, payerAccount string) {
	t.Helper()
	if err := db.Create(&model.VIPOrder{
		OrderNo:      orderNo,
		UserID:       userID,
		PlanID:       1,
		PayChannel:   "mock",
		AmountCents:  990,
		Status:       model.VIPOrderStatusPaid,
		PayerAccount: normalizePayerAccount(payerAccount),
	}).Error; err != nil {
		t.Fatal(err)
	}
}
