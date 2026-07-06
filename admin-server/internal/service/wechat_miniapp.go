package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ai-xcx-admin/internal/config"
)

const defaultWechatCode2SessionURL = "https://api.weixin.qq.com/sns/jscode2session"

var ErrWechatMiniAppNotConfigured = errors.New("微信小程序登录未配置appid或secret")

type WechatMiniAppClient struct {
	appID      string
	secret     string
	endpoint   string
	httpClient *http.Client
	retries    int
}

type WechatCodeSession struct {
	OpenID     string `json:"openid"`
	UnionID    string `json:"unionid"`
	SessionKey string `json:"session_key"`
}

type wechatCode2SessionResponse struct {
	OpenID     string `json:"openid"`
	UnionID    string `json:"unionid"`
	SessionKey string `json:"session_key"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func NewWechatMiniAppClient(cfg config.WechatMiniAppConfig) *WechatMiniAppClient {
	endpoint := strings.TrimSpace(cfg.Code2SessionURL)
	if endpoint == "" {
		endpoint = defaultWechatCode2SessionURL
	}
	timeout := time.Duration(cfg.HTTPTimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	retries := cfg.Code2SessionMaxRetries
	if retries < 0 {
		retries = 0
	}
	if retries > 5 {
		retries = 5
	}
	return &WechatMiniAppClient{
		appID:      strings.TrimSpace(cfg.AppID),
		secret:     strings.TrimSpace(cfg.Secret),
		endpoint:   endpoint,
		httpClient: &http.Client{Timeout: timeout},
		retries:    retries,
	}
}

func (c *WechatMiniAppClient) Code2Session(ctx context.Context, code string) (WechatCodeSession, error) {
	if c == nil || c.appID == "" || c.secret == "" {
		return WechatCodeSession{}, ErrWechatMiniAppNotConfigured
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return WechatCodeSession{}, errors.New("微信登录code不能为空")
	}

	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		session, err := c.code2SessionOnce(ctx, code)
		if err == nil {
			return session, nil
		}
		lastErr = err
		if !isRetryableWechatError(err) || attempt == c.retries {
			break
		}
	}
	return WechatCodeSession{}, lastErr
}

func (c *WechatMiniAppClient) code2SessionOnce(ctx context.Context, code string) (WechatCodeSession, error) {
	u, err := url.Parse(c.endpoint)
	if err != nil {
		return WechatCodeSession{}, fmt.Errorf("微信code2session地址无效: %w", err)
	}
	q := u.Query()
	q.Set("appid", c.appID)
	q.Set("secret", c.secret)
	q.Set("js_code", code)
	q.Set("grant_type", "authorization_code")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return WechatCodeSession{}, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return WechatCodeSession{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return WechatCodeSession{}, fmt.Errorf("微信code2session HTTP状态异常: %d", resp.StatusCode)
	}
	var payload wechatCode2SessionResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return WechatCodeSession{}, fmt.Errorf("微信code2session响应解析失败: %w", err)
	}
	if payload.ErrCode != 0 {
		msg := strings.TrimSpace(payload.ErrMsg)
		if msg == "" {
			msg = "unknown"
		}
		return WechatCodeSession{}, fmt.Errorf("微信code2session失败: errcode=%d errmsg=%s", payload.ErrCode, msg)
	}
	if strings.TrimSpace(payload.OpenID) == "" {
		return WechatCodeSession{}, errors.New("微信code2session响应缺少openid")
	}
	return WechatCodeSession{
		OpenID:     strings.TrimSpace(payload.OpenID),
		UnionID:    strings.TrimSpace(payload.UnionID),
		SessionKey: strings.TrimSpace(payload.SessionKey),
	}, nil
}

func isRetryableWechatError(err error) bool {
	if err == nil {
		return false
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "HTTP状态异常: 5") || strings.Contains(msg, "connection reset")
}
