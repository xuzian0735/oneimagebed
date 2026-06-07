package handler

import (
	"testing"
	"time"
)

func TestLoginRateLimiterLocksAfterFailures(t *testing.T) {
	limiter := NewLoginRateLimiter(2, time.Minute, time.Minute)

	if _, ok := limiter.Allow("127.0.0.1", "Admin"); !ok {
		t.Fatal("first attempt should be allowed")
	}
	limiter.RecordFailure("127.0.0.1", "Admin")
	if _, ok := limiter.Allow("127.0.0.1", "admin"); !ok {
		t.Fatal("second attempt should be allowed before lockout")
	}
	limiter.RecordFailure("127.0.0.1", "admin")

	retryAfter, ok := limiter.Allow("127.0.0.1", "ADMIN")
	if ok {
		t.Fatal("attempt should be blocked after reaching failure limit")
	}
	if retryAfter <= 0 {
		t.Fatalf("expected positive retry delay, got %s", retryAfter)
	}
}

func TestLoginRateLimiterResetClearsFailures(t *testing.T) {
	limiter := NewLoginRateLimiter(1, time.Minute, time.Minute)

	limiter.RecordFailure("127.0.0.1", "admin")
	if _, ok := limiter.Allow("127.0.0.1", "admin"); ok {
		t.Fatal("attempt should be blocked")
	}

	limiter.Reset("127.0.0.1", "admin")
	if _, ok := limiter.Allow("127.0.0.1", "admin"); !ok {
		t.Fatal("attempt should be allowed after reset")
	}
}
