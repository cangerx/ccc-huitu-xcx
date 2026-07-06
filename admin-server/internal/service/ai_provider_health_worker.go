package service

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"
)

const AIProviderHealthCheckInterval = 30 * time.Minute

func StartAIProviderHealthCheckWorker(ctx context.Context, db *gorm.DB, factory AIProviderFactory) {
	worker := &aiProviderHealthCheckWorker{
		providerSvc: NewAIProviderService(db, factory),
		interval:    AIProviderHealthCheckInterval,
	}
	go worker.run(ctx)
}

type aiProviderHealthCheckWorker struct {
	providerSvc *AIProviderService
	interval    time.Duration
}

func (w *aiProviderHealthCheckWorker) run(ctx context.Context) {
	w.checkOnce()
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.checkOnce()
		}
	}
}

func (w *aiProviderHealthCheckWorker) checkOnce() {
	result, err := w.providerSvc.HealthCheckEnabledProviders()
	if err != nil {
		log.Printf("ai provider health check failed: %v", err)
		return
	}
	if result.Checked == 0 {
		return
	}
	if result.Failed > 0 {
		log.Printf("ai provider health check checked=%d succeeded=%d failed=%d failedProviders=%v", result.Checked, result.Succeeded, result.Failed, result.FailedProviders)
		return
	}
	log.Printf("ai provider health check checked=%d succeeded=%d", result.Checked, result.Succeeded)
}
