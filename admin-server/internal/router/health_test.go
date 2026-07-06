package router

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
)

func TestHealthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	registerHealthRoutesWithRedisPing(r, db, config.RedisConfig{Addr: "127.0.0.1:6379"}, func(context.Context, config.RedisConfig) error {
		return nil
	})

	for _, path := range []string{"/healthz", "/readyz"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		resp := httptest.NewRecorder()
		r.ServeHTTP(resp, req)
		if resp.Code != http.StatusOK {
			t.Fatalf("%s status = %d body = %s", path, resp.Code, resp.Body.String())
		}
	}
}

func TestReadyzFailsWhenRedisUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	registerHealthRoutesWithRedisPing(r, db, config.RedisConfig{Addr: "127.0.0.1:6379"}, func(context.Context, config.RedisConfig) error {
		return errors.New("redis down")
	})

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)
	if resp.Code != http.StatusServiceUnavailable {
		t.Fatalf("readyz status = %d body = %s", resp.Code, resp.Body.String())
	}
}

func TestReadyzFailsWhenRedisAddrMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	registerHealthRoutesWithRedisPing(r, db, config.RedisConfig{}, func(context.Context, config.RedisConfig) error {
		return nil
	})

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)
	if resp.Code != http.StatusServiceUnavailable {
		t.Fatalf("readyz status = %d body = %s", resp.Code, resp.Body.String())
	}
}
