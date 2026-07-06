package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ai-xcx-admin/internal/config"
)

func TestWechatMiniAppCode2Session(t *testing.T) {
	var gotAppID, gotSecret, gotCode string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAppID = r.URL.Query().Get("appid")
		gotSecret = r.URL.Query().Get("secret")
		gotCode = r.URL.Query().Get("js_code")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"openid":"openid-1","unionid":"union-1","session_key":"session-key"}`))
	}))
	t.Cleanup(server.Close)

	client := NewWechatMiniAppClient(config.WechatMiniAppConfig{
		AppID:           "wx-app",
		Secret:          "wx-secret",
		Code2SessionURL: server.URL,
	})
	session, err := client.Code2Session(context.Background(), "login-code")
	if err != nil {
		t.Fatalf("Code2Session() error = %v", err)
	}
	if gotAppID != "wx-app" || gotSecret != "wx-secret" || gotCode != "login-code" {
		t.Fatalf("unexpected query appid=%q secret=%q code=%q", gotAppID, gotSecret, gotCode)
	}
	if session.OpenID != "openid-1" || session.UnionID != "union-1" || session.SessionKey != "session-key" {
		t.Fatalf("unexpected session: %+v", session)
	}
}

func TestWechatMiniAppCode2SessionReturnsWechatError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errcode":40029,"errmsg":"invalid code"}`))
	}))
	t.Cleanup(server.Close)

	client := NewWechatMiniAppClient(config.WechatMiniAppConfig{
		AppID:           "wx-app",
		Secret:          "wx-secret",
		Code2SessionURL: server.URL,
	})
	_, err := client.Code2Session(context.Background(), "bad-code")
	if err == nil || !strings.Contains(err.Error(), "40029") {
		t.Fatalf("expected wechat errcode, got %v", err)
	}
}

func TestWechatMiniAppCode2SessionRequiresConfig(t *testing.T) {
	client := NewWechatMiniAppClient(config.WechatMiniAppConfig{})
	_, err := client.Code2Session(context.Background(), "login-code")
	if !errors.Is(err, ErrWechatMiniAppNotConfigured) {
		t.Fatalf("expected ErrWechatMiniAppNotConfigured, got %v", err)
	}
}
