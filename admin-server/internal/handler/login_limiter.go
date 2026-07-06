package handler

import (
	"strings"
	"sync"
	"time"
)

const (
	defaultAdminLoginMaxFailures = 5
	defaultAdminLoginLockout     = 15 * time.Minute
)

type loginLimiter struct {
	mu          sync.Mutex
	maxFailures int
	lockout     time.Duration
	now         func() time.Time
	entries     map[string]loginAttempt
}

type loginAttempt struct {
	failures int
	lockedAt time.Time
}

func newLoginLimiter(maxFailures int, lockout time.Duration) *loginLimiter {
	if maxFailures <= 0 {
		maxFailures = defaultAdminLoginMaxFailures
	}
	if lockout <= 0 {
		lockout = defaultAdminLoginLockout
	}
	return &loginLimiter{
		maxFailures: maxFailures,
		lockout:     lockout,
		now:         time.Now,
		entries:     map[string]loginAttempt{},
	}
}

var defaultAdminLoginLimiter = newLoginLimiter(defaultAdminLoginMaxFailures, defaultAdminLoginLockout)

func (l *loginLimiter) allow(key string) bool {
	key = normalizeLoginLimiterKey(key)
	if key == "" {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.entries[key]
	if !ok || entry.lockedAt.IsZero() {
		return true
	}
	if l.now().Sub(entry.lockedAt) >= l.lockout {
		delete(l.entries, key)
		return true
	}
	return false
}

func (l *loginLimiter) recordFailure(key string) {
	key = normalizeLoginLimiterKey(key)
	if key == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	entry := l.entries[key]
	entry.failures++
	if entry.failures >= l.maxFailures && entry.lockedAt.IsZero() {
		entry.lockedAt = l.now()
	}
	l.entries[key] = entry
}

func (l *loginLimiter) reset(key string) {
	key = normalizeLoginLimiterKey(key)
	if key == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

func normalizeLoginLimiterKey(key string) string {
	return strings.ToLower(strings.TrimSpace(key))
}
