package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"ai-xcx-admin/internal/config"
)

const (
	defaultWechatAccessTokenURL      = "https://api.weixin.qq.com/cgi-bin/token"
	defaultWechatSubscribeMessageURL = "https://api.weixin.qq.com/cgi-bin/message/subscribe/send"
)

var ErrWechatSubscribeNotConfigured = errors.New("微信订阅消息未配置appid、secret或模板ID")

type WechatSubscribeMessageClient struct {
	appID         string
	secret        string
	tokenURL      string
	sendURL       string
	templateID    string
	httpClient    *http.Client
	tokenMu       sync.Mutex
	accessToken   string
	tokenExpireAt time.Time
}

type WechatSubscribeMessageInput struct {
	ToUser string
	Page   string
	Data   map[string]WechatSubscribeMessageDataValue
}

type WechatSubscribeMessageDataValue struct {
	Value string `json:"value"`
}

type wechatAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

type wechatSubscribeSendRequest struct {
	ToUser     string                                     `json:"touser"`
	TemplateID string                                     `json:"template_id"`
	Page       string                                     `json:"page,omitempty"`
	Data       map[string]WechatSubscribeMessageDataValue `json:"data"`
}

type wechatCommonResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

func NewWechatSubscribeMessageClient(cfg config.WechatMiniAppConfig) *WechatSubscribeMessageClient {
	timeout := time.Duration(cfg.HTTPTimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &WechatSubscribeMessageClient{
		appID:      strings.TrimSpace(cfg.AppID),
		secret:     strings.TrimSpace(cfg.Secret),
		tokenURL:   defaultWechatAccessTokenURL,
		sendURL:    defaultWechatSubscribeMessageURL,
		templateID: strings.TrimSpace(cfg.FeedbackReplyTemplateID),
		httpClient: &http.Client{Timeout: timeout},
	}
}

func NewWechatSubscribeMessageClientForTest(cfg config.WechatMiniAppConfig, tokenURL, sendURL string, httpClient *http.Client) *WechatSubscribeMessageClient {
	client := NewWechatSubscribeMessageClient(cfg)
	if strings.TrimSpace(tokenURL) != "" {
		client.tokenURL = strings.TrimSpace(tokenURL)
	}
	if strings.TrimSpace(sendURL) != "" {
		client.sendURL = strings.TrimSpace(sendURL)
	}
	if httpClient != nil {
		client.httpClient = httpClient
	}
	return client
}

func (c *WechatSubscribeMessageClient) Send(ctx context.Context, in WechatSubscribeMessageInput) error {
	if c == nil || c.appID == "" || c.secret == "" || c.templateID == "" {
		return ErrWechatSubscribeNotConfigured
	}
	toUser := strings.TrimSpace(in.ToUser)
	if toUser == "" {
		return errors.New("微信订阅消息缺少openid")
	}
	accessToken, err := c.AccessToken(ctx)
	if err != nil {
		return err
	}
	return c.sendOnce(ctx, accessToken, wechatSubscribeSendRequest{
		ToUser:     toUser,
		TemplateID: c.templateID,
		Page:       strings.TrimSpace(in.Page),
		Data:       in.Data,
	})
}

func (c *WechatSubscribeMessageClient) AccessToken(ctx context.Context) (string, error) {
	if c == nil || c.appID == "" || c.secret == "" {
		return "", ErrWechatSubscribeNotConfigured
	}
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	if c.accessToken != "" && time.Now().Before(c.tokenExpireAt) {
		return c.accessToken, nil
	}
	token, expiresIn, err := c.fetchAccessToken(ctx)
	if err != nil {
		return "", err
	}
	expiresAt := time.Now().Add(time.Duration(expiresIn) * time.Second)
	if expiresIn <= 120 {
		expiresAt = time.Now().Add(60 * time.Second)
	} else {
		expiresAt = expiresAt.Add(-60 * time.Second)
	}
	c.accessToken = token
	c.tokenExpireAt = expiresAt
	return token, nil
}

func (c *WechatSubscribeMessageClient) fetchAccessToken(ctx context.Context) (string, int, error) {
	u, err := url.Parse(c.tokenURL)
	if err != nil {
		return "", 0, fmt.Errorf("微信access_token地址无效: %w", err)
	}
	q := u.Query()
	q.Set("grant_type", "client_credential")
	q.Set("appid", c.appID)
	q.Set("secret", c.secret)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", 0, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", 0, fmt.Errorf("微信access_token HTTP状态异常: %d", resp.StatusCode)
	}
	var payload wechatAccessTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", 0, fmt.Errorf("微信access_token响应解析失败: %w", err)
	}
	if payload.ErrCode != 0 {
		return "", 0, fmt.Errorf("微信access_token失败: errcode=%d errmsg=%s", payload.ErrCode, normalizeWechatErrMsg(payload.ErrMsg))
	}
	if strings.TrimSpace(payload.AccessToken) == "" {
		return "", 0, errors.New("微信access_token响应缺少access_token")
	}
	return strings.TrimSpace(payload.AccessToken), payload.ExpiresIn, nil
}

func (c *WechatSubscribeMessageClient) sendOnce(ctx context.Context, accessToken string, payload wechatSubscribeSendRequest) error {
	u, err := url.Parse(c.sendURL)
	if err != nil {
		return fmt.Errorf("微信订阅消息发送地址无效: %w", err)
	}
	q := u.Query()
	q.Set("access_token", accessToken)
	u.RawQuery = q.Encode()

	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("微信订阅消息HTTP状态异常: %d", resp.StatusCode)
	}
	var result wechatCommonResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("微信订阅消息响应解析失败: %w", err)
	}
	if result.ErrCode != 0 {
		return fmt.Errorf("微信订阅消息发送失败: errcode=%d errmsg=%s", result.ErrCode, normalizeWechatErrMsg(result.ErrMsg))
	}
	return nil
}

func normalizeWechatErrMsg(msg string) string {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return "unknown"
	}
	return msg
}
