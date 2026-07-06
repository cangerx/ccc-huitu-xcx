package service

import (
	"testing"
	"time"

	"ai-xcx-admin/internal/model"
)

func TestMembershipExpireSyncWorkerExpiresPastDueMemberships(t *testing.T) {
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
		ExpireAt:  now.Add(-time.Second),
		Status:    model.MembershipStatusActive,
	}).Error; err != nil {
		t.Fatal(err)
	}

	worker := &membershipExpireSyncWorker{
		vipSvc:   NewVIPService(db, nil),
		interval: time.Hour,
		now:      func() time.Time { return now },
	}
	worker.syncOnce()

	assertMembershipStatus(t, db, 1001, model.MembershipStatusExpired)
}
