package handler

import (
	"strings"
	"sync"
	"time"
)

type loginAttempt struct {
	failures    int
	lastFailure time.Time
	lockedUntil time.Time
}

// LoginRateLimiter tracks failed login attempts in memory.
type LoginRateLimiter struct {
	mu          sync.Mutex
	attempts    map[string]loginAttempt
	maxFailures int
	window      time.Duration
	lockout     time.Duration
}

// NewLoginRateLimiter creates an in-memory login failure limiter.
func NewLoginRateLimiter(maxFailures int, window, lockout time.Duration) *LoginRateLimiter {
	if maxFailures < 1 {
		maxFailures = 1
	}
	if window <= 0 {
		window = 15 * time.Minute
	}
	if lockout <= 0 {
		lockout = window
	}
	return &LoginRateLimiter{
		attempts:    make(map[string]loginAttempt),
		maxFailures: maxFailures,
		window:      window,
		lockout:     lockout,
	}
}

// Allow reports whether another login attempt is allowed and, if blocked, how
// long the caller should wait before retrying.
func (l *LoginRateLimiter) Allow(ip, username string) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	key := loginLimitKey(ip, username)
	attempt, ok := l.attempts[key]
	if !ok {
		return 0, true
	}

	now := time.Now()
	if !attempt.lockedUntil.IsZero() && now.Before(attempt.lockedUntil) {
		return time.Until(attempt.lockedUntil), false
	}

	if now.Sub(attempt.lastFailure) > l.window {
		delete(l.attempts, key)
	}

	return 0, true
}

// RecordFailure records a failed login attempt.
func (l *LoginRateLimiter) RecordFailure(ip, username string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	key := loginLimitKey(ip, username)
	now := time.Now()
	attempt := l.attempts[key]
	if now.Sub(attempt.lastFailure) > l.window {
		attempt.failures = 0
	}
	attempt.failures++
	attempt.lastFailure = now
	if attempt.failures >= l.maxFailures {
		attempt.lockedUntil = now.Add(l.lockout)
	}
	l.attempts[key] = attempt
}

// Reset clears recorded failures after a successful login.
func (l *LoginRateLimiter) Reset(ip, username string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, loginLimitKey(ip, username))
}

func loginLimitKey(ip, username string) string {
	return strings.TrimSpace(ip) + "|" + strings.ToLower(strings.TrimSpace(username))
}
