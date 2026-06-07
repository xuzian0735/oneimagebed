package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/onedrive-image-hosting/internal/config"
)

func TestBuildCORSConfigDisablesWildcardCredentials(t *testing.T) {
	cfg := buildCORSConfig(config.CorsCfg{
		AllowOrigins:     []string{"*"},
		AllowCredentials: true,
	})

	if cfg.AllowCredentials {
		t.Fatal("wildcard origins must not allow credentials")
	}
	if len(cfg.AllowOrigins) != 1 || cfg.AllowOrigins[0] != "*" {
		t.Fatalf("unexpected allow origins: %#v", cfg.AllowOrigins)
	}
}

func TestBuildCORSConfigPreservesExplicitCredentials(t *testing.T) {
	cfg := buildCORSConfig(config.CorsCfg{
		AllowOrigins:     []string{"https://example.com"},
		AllowCredentials: true,
	})

	if !cfg.AllowCredentials {
		t.Fatal("explicit origins should preserve credentials when configured")
	}
}

func TestBuildCORSConfigDefaults(t *testing.T) {
	cfg := buildCORSConfig(config.CorsCfg{})

	if len(cfg.AllowOrigins) != 1 || cfg.AllowOrigins[0] != "*" {
		t.Fatalf("unexpected default allow origins: %#v", cfg.AllowOrigins)
	}
	if cfg.AllowCredentials {
		t.Fatal("default CORS config must not allow credentials")
	}
	if len(cfg.AllowMethods) == 0 {
		t.Fatal("default allow methods should not be empty")
	}
	if len(cfg.AllowHeaders) == 0 {
		t.Fatal("default allow headers should not be empty")
	}
}

func TestSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(securityHeaders())
	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	r.ServeHTTP(w, req)

	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("unexpected X-Content-Type-Options: %q", got)
	}
	if got := w.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("unexpected X-Frame-Options: %q", got)
	}
	if got := w.Header().Get("Referrer-Policy"); got != "no-referrer" {
		t.Fatalf("unexpected Referrer-Policy: %q", got)
	}
	if got := w.Header().Get("Content-Security-Policy"); got == "" {
		t.Fatal("expected Content-Security-Policy header")
	}
}
