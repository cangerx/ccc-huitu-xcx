package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCORSMiddlewareAllowsConfiguredOrigin(t *testing.T) {
	r := corsTestEngine([]string{"https://admin.ai-xcx.com"})
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "https://admin.ai-xcx.com")
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", resp.Code, resp.Body.String())
	}
	if resp.Header().Get("Access-Control-Allow-Origin") != "https://admin.ai-xcx.com" {
		t.Fatalf("unexpected allow origin: %q", resp.Header().Get("Access-Control-Allow-Origin"))
	}
	if resp.Header().Get("Vary") != "Origin" {
		t.Fatalf("expected Vary Origin, got %q", resp.Header().Get("Vary"))
	}
}

func TestCORSMiddlewareRejectsUnconfiguredPreflightOrigin(t *testing.T) {
	r := corsTestEngine([]string{"https://admin.ai-xcx.com"})
	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected forbidden preflight, got status=%d body=%s", resp.Code, resp.Body.String())
	}
	if resp.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("unexpected allow origin: %q", resp.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestCORSMiddlewareDefaultsToAllowAllForDevelopment(t *testing.T) {
	r := corsTestEngine(nil)
	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "http://localhost:9527")
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusNoContent {
		t.Fatalf("expected no content preflight, got status=%d body=%s", resp.Code, resp.Body.String())
	}
	if resp.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected wildcard allow origin, got %q", resp.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestNormalizeAllowedOrigins(t *testing.T) {
	got := normalizeAllowedOrigins([]string{"", " https://admin.ai-xcx.com/ ", "*"})
	if len(got) != 2 || !got["https://admin.ai-xcx.com"] || !got["*"] {
		t.Fatalf("unexpected normalized origins: %#v", got)
	}
}

func corsTestEngine(origins []string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(corsMiddleware(origins))
	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})
	return r
}
