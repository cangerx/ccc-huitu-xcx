package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTrustedProxyControlsForwardedClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)

	withoutTrustedProxy := trustedProxyTestEngine(t, nil)
	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("X-Forwarded-For", "203.0.113.10")
	resp := httptest.NewRecorder()
	withoutTrustedProxy.ServeHTTP(resp, req)
	if resp.Body.String() != "127.0.0.1" {
		t.Fatalf("expected direct remote IP when proxy is not trusted, got %q", resp.Body.String())
	}

	withTrustedProxy := trustedProxyTestEngine(t, []string{"127.0.0.1"})
	req = httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("X-Forwarded-For", "203.0.113.10")
	resp = httptest.NewRecorder()
	withTrustedProxy.ServeHTTP(resp, req)
	if resp.Body.String() != "203.0.113.10" {
		t.Fatalf("expected forwarded client IP when proxy is trusted, got %q", resp.Body.String())
	}
}

func TestNormalizeTrustedProxiesDropsEmptyValues(t *testing.T) {
	got := normalizeTrustedProxies([]string{"", " 127.0.0.1 ", " ", "10.0.0.0/8"})
	if len(got) != 2 || got[0] != "127.0.0.1" || got[1] != "10.0.0.0/8" {
		t.Fatalf("unexpected normalized proxies: %#v", got)
	}
}

func trustedProxyTestEngine(t *testing.T, proxies []string) *gin.Engine {
	t.Helper()
	r := gin.New()
	if err := r.SetTrustedProxies(normalizeTrustedProxies(proxies)); err != nil {
		t.Fatal(err)
	}
	r.GET("/ip", func(c *gin.Context) {
		c.String(http.StatusOK, c.ClientIP())
	})
	return r
}
