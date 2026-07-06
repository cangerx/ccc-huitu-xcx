package service

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
)

const FeedbackSubscribeRetryInterval = 15 * time.Minute

func StartFeedbackSubscribeRetryWorker(ctx context.Context, db *gorm.DB, cfg config.WechatMiniAppConfig, settingSvc *SettingService) {
	worker := &feedbackSubscribeRetryWorker{
		engagementSvc: NewEngagementServiceWithConfig(db, cfg, settingSvc),
		interval:      FeedbackSubscribeRetryInterval,
		now:           time.Now,
	}
	go worker.run(ctx)
}

type feedbackSubscribeRetryWorker struct {
	engagementSvc *EngagementService
	interval      time.Duration
	now           func() time.Time
}

func (w *feedbackSubscribeRetryWorker) run(ctx context.Context) {
	w.retryOnce(ctx)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.retryOnce(ctx)
		}
	}
}

func (w *feedbackSubscribeRetryWorker) retryOnce(ctx context.Context) {
	before := w.now().Add(-10 * time.Minute)
	result, err := w.engagementSvc.RetryFeedbackSubscribeMessages(ctx, FeedbackSubscribeRetryInput{
		Limit:  20,
		Before: before,
	})
	if err != nil {
		log.Printf("feedback subscribe retry failed: %v", err)
		return
	}
	if result.Retried == 0 {
		return
	}
	log.Printf("feedback subscribe retry scanned=%d retried=%d sent=%d failed=%d skipped=%d before=%s",
		result.Scanned,
		result.Retried,
		result.Sent,
		result.Failed,
		result.Skipped,
		before.Format(time.RFC3339),
	)
}
