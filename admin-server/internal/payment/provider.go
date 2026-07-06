package payment

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	ChannelMock   = "mock"
	ChannelWechat = "wechat"
	ChannelAlipay = "alipay"

	DefaultNotifyToleranceSeconds = 300
)

var (
	ErrProviderNotFound       = errors.New("支付渠道不存在")
	ErrOrderQueryUnsupported  = errors.New("支付渠道不支持主动查询")
	ErrRefundUnsupported      = errors.New("支付渠道不支持退款")
	ErrRefundQueryUnsupported = errors.New("支付渠道不支持退款查询")
	ErrInvalidNotify          = errors.New("支付回调无效")
	ErrInvalidSignature       = errors.New("支付回调验签失败")
	ErrTradeNotPaid           = errors.New("支付状态不是成功")
)

const (
	RefundStatusPending  = "pending"
	RefundStatusRefunded = "refunded"
	RefundStatusFailed   = "failed"
)

type Config struct {
	Wechat ProviderConfig `mapstructure:"wechat"`
	Alipay ProviderConfig `mapstructure:"alipay"`
}

type ProviderConfig struct {
	AppID                  string `mapstructure:"app_id"`
	Merchant               string `mapstructure:"merchant"`
	Secret                 string `mapstructure:"secret"`
	NotifyURL              string `mapstructure:"notify_url"`
	Enabled                bool   `mapstructure:"enabled"`
	AllowUnsignedDevNotify bool   `mapstructure:"allow_unsigned_dev_notify"`
	NotifyToleranceSeconds int64  `mapstructure:"notify_tolerance_seconds"`
	Protocol               string `mapstructure:"protocol"`
	MchID                  string `mapstructure:"mch_id"`
	CertificateSerialNo    string `mapstructure:"certificate_serial_no"`
	PrivateKeyPath         string `mapstructure:"private_key_path"`
	PrivateKeyPEM          string `mapstructure:"private_key_pem"`
	APIv3Key               string `mapstructure:"api_v3_key"`
	BaseURL                string `mapstructure:"base_url"`
	PlatformSerialNo       string `mapstructure:"platform_serial_no"`
	PlatformCertPath       string `mapstructure:"platform_cert_path"`
	PlatformCertPEM        string `mapstructure:"platform_cert_pem"`
	PlatformPublicKeyPath  string `mapstructure:"platform_public_key_path"`
	PlatformPublicKeyPEM   string `mapstructure:"platform_public_key_pem"`
}

type PrepayRequest struct {
	OrderNo     string
	AmountCents int64
	Description string
	UserID      uint
	OpenID      string
}

type PayParams map[string]any

type Notification struct {
	Channel       string
	OrderNo       string
	TransactionID string
	PayerAccount  string
	AmountCents   int64
	PaidAt        time.Time
	RawBody       string
}

type QueryOrderRequest struct {
	OrderNo string
}

type QueryOrderResult struct {
	Channel       string    `json:"channel"`
	OrderNo       string    `json:"orderNo"`
	TransactionID string    `json:"transactionId"`
	PayerAccount  string    `json:"payerAccount"`
	AmountCents   int64     `json:"amountCents"`
	TradeStatus   string    `json:"tradeStatus"`
	Paid          bool      `json:"paid"`
	PaidAt        time.Time `json:"paidAt,omitempty"`
	RawBody       string    `json:"rawBody,omitempty"`
}

type RefundRequest struct {
	OrderNo       string
	RefundNo      string
	TransactionID string
	AmountCents   int64
	TotalCents    int64
	Reason        string
}

type QueryRefundRequest struct {
	OrderNo  string
	RefundNo string
}

type RefundResult struct {
	Channel      string    `json:"channel"`
	OrderNo      string    `json:"orderNo"`
	RefundNo     string    `json:"refundNo"`
	RefundID     string    `json:"refundId"`
	RefundStatus string    `json:"refundStatus"`
	AmountCents  int64     `json:"amountCents"`
	RefundedAt   time.Time `json:"refundedAt,omitempty"`
	RawBody      string    `json:"rawBody,omitempty"`
}

type Provider interface {
	Channel() string
	Prepay(context.Context, PrepayRequest) (PayParams, error)
	ParseNotify(*http.Request) (*Notification, error)
}

type OrderQueryProvider interface {
	QueryOrder(context.Context, QueryOrderRequest) (*QueryOrderResult, error)
}

type RefundProvider interface {
	Refund(context.Context, RefundRequest) (*RefundResult, error)
}

type RefundQueryProvider interface {
	QueryRefund(context.Context, QueryRefundRequest) (*RefundResult, error)
}

type Registry struct {
	providers map[string]Provider
}

func NewRegistry(cfg Config) *Registry {
	registry := &Registry{providers: make(map[string]Provider)}
	registry.Register(NewMockProvider())
	if cfg.Wechat.Enabled {
		if strings.EqualFold(strings.TrimSpace(cfg.Wechat.Protocol), "wechat_v3") {
			registry.Register(NewWechatV3Provider(cfg.Wechat))
		} else {
			registry.Register(NewSignedJSONProvider(ChannelWechat, cfg.Wechat))
		}
	}
	if cfg.Alipay.Enabled {
		if isAlipayAppProtocol(cfg.Alipay.Protocol) {
			registry.Register(NewAlipayProvider(cfg.Alipay))
		} else {
			registry.Register(NewSignedJSONProvider(ChannelAlipay, cfg.Alipay))
		}
	}
	return registry
}

func (r *Registry) Register(provider Provider) {
	if r == nil || provider == nil {
		return
	}
	r.providers[provider.Channel()] = provider
}

func (r *Registry) Get(channel string) (Provider, error) {
	if channel == "" {
		channel = ChannelMock
	}
	provider, ok := r.providers[strings.ToLower(channel)]
	if !ok {
		return nil, ErrProviderNotFound
	}
	return provider, nil
}

func (r *Registry) Prepay(ctx context.Context, channel string, req PrepayRequest) (PayParams, error) {
	provider, err := r.Get(channel)
	if err != nil {
		return nil, err
	}
	return provider.Prepay(ctx, req)
}

func (r *Registry) QueryOrder(ctx context.Context, channel string, req QueryOrderRequest) (*QueryOrderResult, error) {
	provider, err := r.Get(channel)
	if err != nil {
		return nil, err
	}
	queryProvider, ok := provider.(OrderQueryProvider)
	if !ok {
		return nil, ErrOrderQueryUnsupported
	}
	return queryProvider.QueryOrder(ctx, req)
}

func (r *Registry) Refund(ctx context.Context, channel string, req RefundRequest) (*RefundResult, error) {
	provider, err := r.Get(channel)
	if err != nil {
		return nil, err
	}
	refundProvider, ok := provider.(RefundProvider)
	if !ok {
		return nil, ErrRefundUnsupported
	}
	return refundProvider.Refund(ctx, req)
}

func (r *Registry) QueryRefund(ctx context.Context, channel string, req QueryRefundRequest) (*RefundResult, error) {
	provider, err := r.Get(channel)
	if err != nil {
		return nil, err
	}
	queryProvider, ok := provider.(RefundQueryProvider)
	if !ok {
		return nil, ErrRefundQueryUnsupported
	}
	return queryProvider.QueryRefund(ctx, req)
}

type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (p *MockProvider) Channel() string {
	return ChannelMock
}

func (p *MockProvider) Prepay(_ context.Context, req PrepayRequest) (PayParams, error) {
	return PayParams{
		"provider":    ChannelMock,
		"orderNo":     req.OrderNo,
		"amountCent":  req.AmountCents,
		"mockPayPath": fmt.Sprintf("/api/v1/vip/orders/%s/mock-pay", req.OrderNo),
	}, nil
}

func (p *MockProvider) ParseNotify(*http.Request) (*Notification, error) {
	return nil, ErrInvalidNotify
}

func (p *MockProvider) QueryOrder(_ context.Context, req QueryOrderRequest) (*QueryOrderResult, error) {
	return &QueryOrderResult{
		Channel:     ChannelMock,
		OrderNo:     strings.TrimSpace(req.OrderNo),
		TradeStatus: "PENDING",
		Paid:        false,
	}, nil
}

type SignedJSONProvider struct {
	channel string
	cfg     ProviderConfig
}

func NewSignedJSONProvider(channel string, cfg ProviderConfig) *SignedJSONProvider {
	return &SignedJSONProvider{channel: strings.ToLower(channel), cfg: cfg}
}

func (p *SignedJSONProvider) Channel() string {
	return p.channel
}

func (p *SignedJSONProvider) Prepay(_ context.Context, req PrepayRequest) (PayParams, error) {
	if strings.TrimSpace(p.cfg.Secret) == "" && !p.cfg.AllowUnsignedDevNotify {
		return nil, ErrInvalidSignature
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := randomNonce()
	paySign := SignPrepay(p.channel, p.cfg.Secret, PrepaySignInput{
		AppID:       p.cfg.AppID,
		Merchant:    p.cfg.Merchant,
		OrderNo:     req.OrderNo,
		AmountCents: req.AmountCents,
		Description: req.Description,
		NotifyURL:   p.notifyURL(),
		Nonce:       nonce,
		Timestamp:   timestamp,
	})
	return PayParams{
		"provider":    p.channel,
		"orderNo":     req.OrderNo,
		"amountCent":  req.AmountCents,
		"appId":       p.cfg.AppID,
		"merchant":    p.cfg.Merchant,
		"notifyUrl":   p.notifyURL(),
		"signType":    "HMAC-SHA256",
		"nonce":       nonce,
		"timestamp":   timestamp,
		"paySign":     paySign,
		"description": req.Description,
		"status":      "pending",
	}, nil
}

func (p *SignedJSONProvider) ParseNotify(r *http.Request) (*Notification, error) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if len(raw) == 0 {
		return nil, ErrInvalidNotify
	}

	var payload notifyPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, ErrInvalidNotify
	}
	payload.normalize()
	if payload.OrderNo == "" || payload.TransactionID == "" || payload.AmountCents <= 0 {
		return nil, ErrInvalidNotify
	}
	if !isPaidTradeStatus(payload.TradeStatus) {
		return nil, ErrTradeNotPaid
	}
	if err := p.verify(payload); err != nil {
		return nil, err
	}

	paidAt := time.Now()
	if payload.PaidAt != "" {
		if parsed, err := time.Parse(time.RFC3339, payload.PaidAt); err == nil {
			paidAt = parsed
		}
	}

	return &Notification{
		Channel:       p.channel,
		OrderNo:       payload.OrderNo,
		TransactionID: payload.TransactionID,
		PayerAccount:  payload.PayerAccount,
		AmountCents:   payload.AmountCents,
		PaidAt:        paidAt,
		RawBody:       string(raw),
	}, nil
}

func (p *SignedJSONProvider) QueryOrder(_ context.Context, req QueryOrderRequest) (*QueryOrderResult, error) {
	return &QueryOrderResult{
		Channel:     p.channel,
		OrderNo:     strings.TrimSpace(req.OrderNo),
		TradeStatus: "WAIT_NOTIFY",
		Paid:        false,
	}, nil
}

func (p *SignedJSONProvider) verify(payload notifyPayload) error {
	if p.cfg.Secret == "" {
		if p.cfg.AllowUnsignedDevNotify && payload.DevMode {
			return nil
		}
		return ErrInvalidSignature
	}
	if payload.Signature == "" || payload.Nonce == "" || payload.Timestamp == "" {
		return ErrInvalidSignature
	}
	if !withinNotifyTolerance(payload.Timestamp, p.cfg.NotifyToleranceSeconds) {
		return ErrInvalidSignature
	}
	expected := SignNotify(p.channel, p.cfg.Secret, NotifySignInput{
		OrderNo:       payload.OrderNo,
		TransactionID: payload.TransactionID,
		AmountCents:   payload.AmountCents,
		TradeStatus:   payload.TradeStatus,
		PaidAt:        payload.PaidAt,
		Nonce:         payload.Nonce,
		Timestamp:     payload.Timestamp,
	})
	if !hmac.Equal([]byte(strings.ToLower(payload.Signature)), []byte(expected)) {
		return ErrInvalidSignature
	}
	return nil
}

func withinNotifyTolerance(timestamp string, toleranceSeconds int64) bool {
	timestamp = strings.TrimSpace(timestamp)
	if timestamp == "" {
		return false
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	if toleranceSeconds <= 0 {
		toleranceSeconds = DefaultNotifyToleranceSeconds
	}
	now := time.Now().Unix()
	diff := now - seconds
	if diff < 0 {
		diff = -diff
	}
	return diff <= toleranceSeconds
}

func (p *SignedJSONProvider) notifyURL() string {
	if p.cfg.NotifyURL != "" {
		return p.cfg.NotifyURL
	}
	return "/api/v1/pay/" + p.channel + "/notify"
}

type notifyPayload struct {
	OrderNo       string `json:"orderNo"`
	TransactionID string `json:"transactionId"`
	PayerAccount  string `json:"payerAccount"`
	AmountCents   int64  `json:"amountCents"`
	TradeStatus   string `json:"tradeStatus"`
	PaidAt        string `json:"paidAt"`
	Nonce         string `json:"nonce"`
	Timestamp     string `json:"timestamp"`
	Signature     string `json:"signature"`
	DevMode       bool   `json:"devMode"`
}

func (p *notifyPayload) normalize() {
	p.OrderNo = strings.TrimSpace(p.OrderNo)
	p.TransactionID = strings.TrimSpace(p.TransactionID)
	p.PayerAccount = normalizePayerAccount(p.PayerAccount)
	p.TradeStatus = strings.ToUpper(strings.TrimSpace(p.TradeStatus))
	p.PaidAt = strings.TrimSpace(p.PaidAt)
	p.Nonce = strings.TrimSpace(p.Nonce)
	p.Timestamp = strings.TrimSpace(p.Timestamp)
	p.Signature = strings.TrimSpace(p.Signature)
}

func normalizePayerAccount(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "")
	value = strings.ReplaceAll(value, "\t", "")
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	if len(value) > 128 {
		return value[:128]
	}
	return value
}

type NotifySignInput struct {
	OrderNo       string
	TransactionID string
	AmountCents   int64
	TradeStatus   string
	PaidAt        string
	Nonce         string
	Timestamp     string
}

type PrepaySignInput struct {
	AppID       string
	Merchant    string
	OrderNo     string
	AmountCents int64
	Description string
	NotifyURL   string
	Nonce       string
	Timestamp   string
}

func SignPrepay(channel, secret string, in PrepaySignInput) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(prepaySignPayload(channel, in)))
	return hex.EncodeToString(mac.Sum(nil))
}

func SignNotify(channel, secret string, in NotifySignInput) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(notifySignPayload(channel, in)))
	return hex.EncodeToString(mac.Sum(nil))
}

func prepaySignPayload(channel string, in PrepaySignInput) string {
	return fmt.Sprintf(
		"channel=%s&appId=%s&merchant=%s&orderNo=%s&amountCents=%d&description=%s&notifyUrl=%s&nonce=%s&timestamp=%s",
		strings.ToLower(strings.TrimSpace(channel)),
		strings.TrimSpace(in.AppID),
		strings.TrimSpace(in.Merchant),
		strings.TrimSpace(in.OrderNo),
		in.AmountCents,
		strings.TrimSpace(in.Description),
		strings.TrimSpace(in.NotifyURL),
		strings.TrimSpace(in.Nonce),
		strings.TrimSpace(in.Timestamp),
	)
}

func notifySignPayload(channel string, in NotifySignInput) string {
	return fmt.Sprintf(
		"channel=%s&orderNo=%s&transactionId=%s&amountCents=%d&tradeStatus=%s&paidAt=%s&nonce=%s&timestamp=%s",
		strings.ToLower(strings.TrimSpace(channel)),
		strings.TrimSpace(in.OrderNo),
		strings.TrimSpace(in.TransactionID),
		in.AmountCents,
		strings.ToUpper(strings.TrimSpace(in.TradeStatus)),
		strings.TrimSpace(in.PaidAt),
		strings.TrimSpace(in.Nonce),
		strings.TrimSpace(in.Timestamp),
	)
}

func isPaidTradeStatus(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "SUCCESS", "PAID", "TRADE_SUCCESS", "TRADE_FINISHED":
		return true
	default:
		return false
	}
}

func randomNonce() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return strings.TrimRight(base64.URLEncoding.EncodeToString(buf), "=")
}
