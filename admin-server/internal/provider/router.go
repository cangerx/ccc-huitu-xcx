package provider

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

var (
	ErrNoAvailableProvider  = errors.New("no available provider")
	ErrProvidersRateLimited = errors.New("all providers are rate limited")
)

// Candidate 一个候选渠道：DB 配置 + 对应的 Provider 实现
type Candidate struct {
	Config   model.AIProvider
	Provider AIProvider
}

// Router 成本优先路由调度器。
// 排序策略：按 cost_per_call * (1 + recent_fail_rate) 升序（成本优先 + 失败率惩罚），
// 同权重时按 priority 升序作为人工可调的次要排序。失败自动转移由调用方按返回的候选列表依次尝试实现。
type Router struct {
	db      *gorm.DB
	factory func(cfg model.AIProvider) AIProvider // 把 DB 配置实例化为具体 Provider
	now     func() time.Time
}

func NewRouter(db *gorm.DB, factory func(cfg model.AIProvider) AIProvider) *Router {
	return &Router{db: db, factory: factory, now: time.Now}
}

// Candidates 返回某能力下所有可用渠道，已按成本优先策略排好序（第一个最优先）。
func (r *Router) Candidates(capability string) ([]Candidate, error) {
	var configs []model.AIProvider
	err := r.db.Where("capability = ? AND enabled = ? AND health_status != ?",
		capability, true, model.HealthDown).Find(&configs).Error
	if err != nil {
		return nil, err
	}
	if len(configs) == 0 {
		return nil, fmt.Errorf("%w for capability: %s", ErrNoAvailableProvider, capability)
	}

	available := make([]model.AIProvider, 0, len(configs))
	for _, cfg := range configs {
		limited, err := r.rateLimited(cfg)
		if err != nil {
			return nil, err
		}
		if limited {
			continue
		}
		available = append(available, cfg)
	}
	if len(available) == 0 {
		return nil, fmt.Errorf("%w for capability: %s", ErrProvidersRateLimited, capability)
	}
	configs = available

	sort.SliceStable(configs, func(i, j int) bool {
		wi := healthPenalty(configs[i].HealthStatus) + configs[i].CostPerCall*(1+configs[i].RecentFailRate)
		wj := healthPenalty(configs[j].HealthStatus) + configs[j].CostPerCall*(1+configs[j].RecentFailRate)
		if wi != wj {
			return wi < wj
		}
		return configs[i].Priority < configs[j].Priority
	})

	candidates := make([]Candidate, 0, len(configs))
	for _, cfg := range configs {
		candidates = append(candidates, Candidate{Config: cfg, Provider: r.factory(cfg)})
	}
	return candidates, nil
}

func (r *Router) rateLimited(cfg model.AIProvider) (bool, error) {
	if cfg.RateLimitQPS <= 0 {
		return false, nil
	}
	window, maxCalls := rateLimitWindow(cfg.RateLimitQPS)
	var count int64
	err := r.db.Model(&model.ProviderCallLog{}).
		Where("provider_id = ? AND created_at >= ?", cfg.ID, r.now().Add(-window)).
		Where("call_type IS NULL OR call_type = '' OR call_type != ?", model.ProviderCallTypeTaskSummary).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count >= int64(maxCalls), nil
}

func rateLimitWindow(qps float64) (time.Duration, int) {
	if qps >= 1 {
		maxCalls := int(math.Floor(qps))
		if maxCalls < 1 {
			maxCalls = 1
		}
		return time.Second, maxCalls
	}
	window := math.Ceil(float64(time.Second) / qps)
	if window > float64(24*time.Hour) {
		return 24 * time.Hour, 1
	}
	return time.Duration(window), 1
}

func healthPenalty(status string) float64 {
	switch status {
	case model.HealthHealthy:
		return 0
	case model.HealthDegraded:
		return 1000
	default:
		return 1000000
	}
}
