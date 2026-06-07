package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/onedrive-image-hosting/internal/model"
)

func TestErrorUpgradesLegacyOKStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	Error(c, http.StatusOK, http.StatusUnauthorized, "nope")

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected HTTP 401, got %d", w.Code)
	}

	var resp model.Resp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Code != http.StatusUnauthorized || resp.Message != "nope" {
		t.Fatalf("unexpected response body: %#v", resp)
	}
}

func TestErrorPreservesExplicitStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	Error(c, http.StatusBadGateway, http.StatusServiceUnavailable, "upstream")

	if w.Code != http.StatusBadGateway {
		t.Fatalf("expected explicit HTTP 502, got %d", w.Code)
	}
}
