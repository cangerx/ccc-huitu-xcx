package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-xcx-admin/internal/config"
)

func TestWechatSubscribeMessageClientSendsWithCachedAccessToken(t *testing.T) {
	tokenCalls := 0
	sendCalls := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		tokenCalls += 1
		if r.URL.Query().Get("grant_type") != "client_credential" ||
			r.URL.Query().Get("appid") != "appid-1" ||
			r.URL.Query().Get("secret") != "secret-1" {
			t.Fatalf("unexpected token query: %s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "token-1", "expires_in": 7200})
	})
	mux.HandleFunc("/send", func(w http.ResponseWriter, r *http.Request) {
		sendCalls += 1
		if r.URL.Query().Get("access_token") != "token-1" {
			t.Fatalf("access token = %q", r.URL.Query().Get("access_token"))
		}
		var payload wechatSubscribeSendRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.ToUser != "openid-1" || payload.TemplateID != "tmpl-1" || payload.Page != "/pages/feedback/feedback" ||
			payload.Data["thing1"].Value != "反馈内容" {
			t.Fatalf("unexpected send payload: %+v", payload)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"errcode": 0, "errmsg": "ok"})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewWechatSubscribeMessageClientForTest(config.WechatMiniAppConfig{
		AppID:                   "appid-1",
		Secret:                  "secret-1",
		FeedbackReplyTemplateID: "tmpl-1",
	}, server.URL+"/token", server.URL+"/send", server.Client())

	for i := 0; i < 2; i += 1 {
		err := client.Send(context.Background(), WechatSubscribeMessageInput{
			ToUser: "openid-1",
			Page:   "/pages/feedback/feedback",
			Data: map[string]WechatSubscribeMessageDataValue{
				"thing1": {Value: "反馈内容"},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if tokenCalls != 1 || sendCalls != 2 {
		t.Fatalf("token calls = %d, send calls = %d", tokenCalls, sendCalls)
	}
}

func TestWechatSubscribeMessageClientReturnsSendError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "token-1", "expires_in": 7200})
	})
	mux.HandleFunc("/send", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"errcode": 43101, "errmsg": "user refuse to accept the msg"})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewWechatSubscribeMessageClientForTest(config.WechatMiniAppConfig{
		AppID:                   "appid-1",
		Secret:                  "secret-1",
		FeedbackReplyTemplateID: "tmpl-1",
	}, server.URL+"/token", server.URL+"/send", server.Client())

	err := client.Send(context.Background(), WechatSubscribeMessageInput{ToUser: "openid-1"})
	if err == nil || err.Error() != "微信订阅消息发送失败: errcode=43101 errmsg=user refuse to accept the msg" {
		t.Fatalf("unexpected error: %v", err)
	}
}
