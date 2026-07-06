package service

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"
)

const MembershipExpireSyncInterval = 24 * time.Hour

func StartMembershipExpireSyncWorker(ctx context.Context, db *gorm.DB) {
	worker := &membershipExpireSyncWorker{
		vipSvc:   NewVIPService(db, nil),
		interval: MembershipExpireSyncInterval,
		now:      time.Now,
	}
	go worker.run(ctx)
}

type membershipExpireSyncWorker struct {
	vipSvc   *VIPService
	interval time.Duration
	now      func() time.Time
}

func (w *membershipExpireSyncWorker) run(ctx context.Context) {
	w.syncOnce()
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.syncOnce()
		}
	}
}

func (w *membershipExpireSyncWorker) syncOnce() {
	result, err := w.vipSvc.SyncExpiredMemberships(w.now())
	if err != nil {
		log.Printf("membership expire sync failed: %v", err)
		return
	}
	if result.Expired > 0 {
		log.Printf("membership expire sync expired=%d before=%s", result.Expired, result.Before.Format(time.RFC3339))
	}
}
