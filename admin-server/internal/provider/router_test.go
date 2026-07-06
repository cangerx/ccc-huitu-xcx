package provider

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

func TestRouterPenalizesRecentFailRate(t *testing.T) {
	db := providerRouterTestDB(t)
	if err := db.Create(&[]model.AIProvider{
		{
			ID:             1,
			Name:           "cheap-flaky",
			Capability:     model.TaskTypeTextGen,
			ChannelType:    model.ChannelRelay,
			CostPerCall:    1,
			Priority:       1,
			Enabled:        true,
			HealthStatus:   model.HealthHealthy,
			RecentFailRate: 1,
		},
		{
			ID:             2,
			Name:           "slightly-expensive-stable",
			Capability:     model.TaskTypeTextGen,
			ChannelType:    model.ChannelOfficial,
			CostPerCall:    1.5,
			Priority:       2,
			Enabled:        true,
			HealthStatus:   model.HealthHealthy,
			RecentFailRate: 0,
		},
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := NewRouter(db, func(cfg model.AIProvider) AIProvider {
		return routerFakeProvider{name: cfg.Name}
	})
	candidates, err := router.Candidates(model.TaskTypeTextGen)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 2 {
		t.Fatalf("candidates len = %d, want 2", len(candidates))
	}
	if candidates[0].Config.ID != 2 || candidates[1].Config.ID != 1 {
		t.Fatalf("expected stable provider first, got %d then %d", candidates[0].Config.ID, candidates[1].Config.ID)
	}
}

func TestRouterSkipsRateLimitedProvider(t *testing.T) {
	db := providerRouterTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	if err := db.Create(&[]model.AIProvider{
		{
			ID:           1,
			Name:         "cheap-limited",
			Capability:   model.TaskTypeTextGen,
			ChannelType:  model.ChannelRelay,
			CostPerCall:  1,
			Priority:     1,
			Enabled:      true,
			HealthStatus: model.HealthHealthy,
			RateLimitQPS: 1,
		},
		{
			ID:           2,
			Name:         "backup",
			Capability:   model.TaskTypeTextGen,
			ChannelType:  model.ChannelOfficial,
			CostPerCall:  2,
			Priority:     2,
			Enabled:      true,
			HealthStatus: model.HealthHealthy,
			RateLimitQPS: 1,
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProviderCallLog{
		ProviderID: 1,
		Success:    true,
		CreatedAt:  now.Add(-500 * time.Millisecond),
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := NewRouter(db, func(cfg model.AIProvider) AIProvider {
		return routerFakeProvider{name: cfg.Name}
	})
	router.now = func() time.Time { return now }
	candidates, err := router.Candidates(model.TaskTypeTextGen)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 1 || candidates[0].Config.ID != 2 {
		t.Fatalf("expected only backup provider, got %+v", candidateIDs(candidates))
	}
}

func TestRouterRateLimitQPSZeroMeansUnlimited(t *testing.T) {
	db := providerRouterTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	if err := db.Create(&model.AIProvider{
		ID:           1,
		Name:         "unlimited",
		Capability:   model.TaskTypeTextGen,
		ChannelType:  model.ChannelRelay,
		CostPerCall:  1,
		Enabled:      true,
		HealthStatus: model.HealthHealthy,
		RateLimitQPS: 0,
	}).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := db.Create(&model.ProviderCallLog{
			ProviderID: 1,
			Success:    true,
			CreatedAt:  now.Add(-time.Duration(i) * 100 * time.Millisecond),
		}).Error; err != nil {
			t.Fatal(err)
		}
	}

	router := NewRouter(db, func(cfg model.AIProvider) AIProvider {
		return routerFakeProvider{name: cfg.Name}
	})
	router.now = func() time.Time { return now }
	candidates, err := router.Candidates(model.TaskTypeTextGen)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 1 || candidates[0].Config.ID != 1 {
		t.Fatalf("expected unlimited provider, got %+v", candidateIDs(candidates))
	}
}

func TestRouterReturnsRateLimitedErrorWhenAllCandidatesLimited(t *testing.T) {
	db := providerRouterTestDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	if err := db.Create(&model.AIProvider{
		ID:           1,
		Name:         "limited",
		Capability:   model.TaskTypeTextGen,
		ChannelType:  model.ChannelRelay,
		CostPerCall:  1,
		Enabled:      true,
		HealthStatus: model.HealthHealthy,
		RateLimitQPS: 0.5,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProviderCallLog{
		ProviderID: 1,
		Success:    true,
		CreatedAt:  now.Add(-1500 * time.Millisecond),
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := NewRouter(db, func(cfg model.AIProvider) AIProvider {
		return routerFakeProvider{name: cfg.Name}
	})
	router.now = func() time.Time { return now }
	_, err := router.Candidates(model.TaskTypeTextGen)
	if !errors.Is(err, ErrProvidersRateLimited) {
		t.Fatalf("expected rate limited error, got %v", err)
	}
}

func providerRouterTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.AIProvider{}, &model.ProviderCallLog{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func candidateIDs(candidates []Candidate) []uint {
	ids := make([]uint, 0, len(candidates))
	for _, candidate := range candidates {
		ids = append(ids, candidate.Config.ID)
	}
	return ids
}

type routerFakeProvider struct {
	name string
}

func (p routerFakeProvider) Name() string {
	return p.name
}

func (routerFakeProvider) Submit(context.Context, TaskParams) (string, error) {
	return "fake-task", nil
}

func (routerFakeProvider) QueryResult(context.Context, string) (TaskResult, error) {
	return TaskResult{Status: "succeeded"}, nil
}
