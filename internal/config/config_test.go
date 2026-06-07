package config

import (
	"reflect"
	"testing"
)

func TestApplyEnvOverridesCORS(t *testing.T) {
	t.Setenv("IMG_CORS_ALLOW_ORIGINS", "https://a.example, https://b.example")
	t.Setenv("IMG_CORS_ALLOW_METHODS", "GET,POST")
	t.Setenv("IMG_CORS_ALLOW_HEADERS", "Authorization, Content-Type, X-Trace-ID")
	t.Setenv("IMG_CORS_ALLOW_CREDENTIALS", "true")

	cfg := DefaultConfig()
	applyEnvOverrides(cfg)

	if !reflect.DeepEqual(cfg.Cors.AllowOrigins, []string{"https://a.example", "https://b.example"}) {
		t.Fatalf("unexpected CORS origins: %#v", cfg.Cors.AllowOrigins)
	}
	if !reflect.DeepEqual(cfg.Cors.AllowMethods, []string{"GET", "POST"}) {
		t.Fatalf("unexpected CORS methods: %#v", cfg.Cors.AllowMethods)
	}
	if !reflect.DeepEqual(cfg.Cors.AllowHeaders, []string{"Authorization", "Content-Type", "X-Trace-ID"}) {
		t.Fatalf("unexpected CORS headers: %#v", cfg.Cors.AllowHeaders)
	}
	if !cfg.Cors.AllowCredentials {
		t.Fatal("expected CORS credentials override")
	}
}

func TestSplitEnvListTrimsAndDropsEmptyValues(t *testing.T) {
	got := splitEnvList(" a, ,b ,, c ")
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitEnvList() = %#v, want %#v", got, want)
	}
}
