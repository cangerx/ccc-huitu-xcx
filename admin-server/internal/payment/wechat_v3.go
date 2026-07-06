package payment

import (
	"bytes"
	"context"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	wechatV3DefaultBaseURL = "https://api.mch.weixin.qq.com"
	wechatV3JSAPIPath      = "/v3/pay/transactions/jsapi"
	wechatV3QueryPathTpl   = "/v3/pay/transactions/out-trade-no/%s"
	wechatV3RefundPath     = "/v3/refund/domestic/refunds"
	wechatV3RefundQueryTpl = "/v3/refund/domestic/refunds/%s"
	wechatV3CertPath       = "/v3/certificates"
)

type WechatV3Provider struct {
	cfg                ProviderConfig
	baseURL            string
	merchantPrivateKey *rsa.PrivateKey
	platformPublicKey  *rsa.PublicKey
	client             *http.Client
}

type WechatPlatformCertificate struct {
	SerialNo    string
	EffectiveAt time.Time
	ExpireAt    time.Time
	Certificate string
}

func NewWechatV3Provider(cfg ProviderConfig) *WechatV3Provider {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = wechatV3DefaultBaseURL
	}
	return &WechatV3Provider{
		cfg:     cfg,
		baseURL: baseURL,
		client:  &http.Client{Timeout: 15 * time.Second},
	}
}

func (p *WechatV3Provider) Channel() string {
	return ChannelWechat
}

func (p *WechatV3Provider) Prepay(ctx context.Context, req PrepayRequest) (PayParams, error) {
	if err := p.ensureReady(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.OpenID) == "" {
		return nil, errors.New("微信JSAPI支付缺少openid")
	}
	notifyURL := strings.TrimSpace(p.cfg.NotifyURL)
	if notifyURL == "" {
		return nil, errors.New("微信支付缺少notify_url")
	}
	body := map[string]any{
		"appid":        strings.TrimSpace(p.cfg.AppID),
		"mchid":        p.mchID(),
		"description":  truncate(req.Description, 127),
		"out_trade_no": req.OrderNo,
		"notify_url":   notifyURL,
		"amount": map[string]any{
			"total":    req.AmountCents,
			"currency": "CNY",
		},
		"payer": map[string]any{
			"openid": strings.TrimSpace(req.OpenID),
		},
	}
	rawBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	url := p.baseURL + wechatV3JSAPIPath
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/json")
	auth, err := p.authorization(http.MethodPost, wechatV3JSAPIPath, string(rawBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", auth)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("微信支付下单失败: %s", strings.TrimSpace(string(respBody)))
	}
	var out struct {
		PrepayID string `json:"prepay_id"`
	}
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, fmt.Errorf("解析微信支付下单响应失败: %w", err)
	}
	if strings.TrimSpace(out.PrepayID) == "" {
		return nil, errors.New("微信支付未返回prepay_id")
	}
	return p.jsapiPayParams(req.OrderNo, out.PrepayID)
}

func (p *WechatV3Provider) ParseNotify(r *http.Request) (*Notification, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if len(raw) == 0 {
		return nil, ErrInvalidNotify
	}
	if err := p.validateNotifyHeaders(r, raw); err != nil {
		return nil, err
	}
	var payload wechatNotifyPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, ErrInvalidNotify
	}
	plain, err := decryptWechatResource(strings.TrimSpace(p.cfg.APIv3Key), payload.Resource)
	if err != nil {
		return nil, err
	}
	var tx wechatTransaction
	if err := json.Unmarshal(plain, &tx); err != nil {
		return nil, ErrInvalidNotify
	}
	if tx.OutTradeNo == "" || tx.TransactionID == "" || tx.Amount.Total <= 0 {
		return nil, ErrInvalidNotify
	}
	if err := p.validateTransactionIdentity(tx); err != nil {
		return nil, err
	}
	if !isPaidTradeStatus(tx.TradeState) {
		return nil, ErrTradeNotPaid
	}
	paidAt := time.Now()
	if tx.SuccessTime != "" {
		if parsed, err := time.Parse(time.RFC3339, tx.SuccessTime); err == nil {
			paidAt = parsed
		}
	}
	return &Notification{
		Channel:       ChannelWechat,
		OrderNo:       tx.OutTradeNo,
		TransactionID: tx.TransactionID,
		PayerAccount:  normalizePayerAccount(tx.Payer.OpenID),
		AmountCents:   tx.Amount.Total,
		PaidAt:        paidAt,
		RawBody:       string(raw),
	}, nil
}

func (p *WechatV3Provider) QueryOrder(ctx context.Context, req QueryOrderRequest) (*QueryOrderResult, error) {
	if err := p.ensureReady(); err != nil {
		return nil, err
	}
	orderNo := strings.TrimSpace(req.OrderNo)
	if orderNo == "" {
		return nil, ErrInvalidNotify
	}
	canonicalPath := fmt.Sprintf(wechatV3QueryPathTpl, orderNo)
	query := "?mchid=" + p.mchID()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+canonicalPath+query, nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	auth, err := p.authorization(http.MethodGet, canonicalPath+query, "")
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", auth)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("微信支付订单查询失败: %s", strings.TrimSpace(string(respBody)))
	}
	var tx wechatTransaction
	if err := json.Unmarshal(respBody, &tx); err != nil {
		return nil, fmt.Errorf("解析微信支付订单查询响应失败: %w", err)
	}
	if tx.OutTradeNo == "" {
		tx.OutTradeNo = orderNo
	}
	if err := p.validateTransactionIdentity(tx); err != nil {
		return nil, err
	}
	paidAt := time.Time{}
	if tx.SuccessTime != "" {
		if parsed, err := time.Parse(time.RFC3339, tx.SuccessTime); err == nil {
			paidAt = parsed
		}
	}
	return &QueryOrderResult{
		Channel:       ChannelWechat,
		OrderNo:       tx.OutTradeNo,
		TransactionID: tx.TransactionID,
		PayerAccount:  normalizePayerAccount(tx.Payer.OpenID),
		AmountCents:   tx.Amount.Total,
		TradeStatus:   tx.TradeState,
		Paid:          isPaidTradeStatus(tx.TradeState),
		PaidAt:        paidAt,
		RawBody:       string(respBody),
	}, nil
}

func (p *WechatV3Provider) Refund(ctx context.Context, req RefundRequest) (*RefundResult, error) {
	if err := p.ensureReady(); err != nil {
		return nil, err
	}
	orderNo := strings.TrimSpace(req.OrderNo)
	refundNo := strings.TrimSpace(req.RefundNo)
	if orderNo == "" || refundNo == "" || req.AmountCents <= 0 || req.TotalCents <= 0 {
		return nil, ErrInvalidNotify
	}
	body := map[string]any{
		"out_trade_no":  orderNo,
		"out_refund_no": refundNo,
		"reason":        truncate(req.Reason, 80),
		"amount": map[string]any{
			"refund":   req.AmountCents,
			"total":    req.TotalCents,
			"currency": "CNY",
		},
	}
	rawBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+wechatV3RefundPath, bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/json")
	auth, err := p.authorization(http.MethodPost, wechatV3RefundPath, string(rawBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", auth)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("微信支付退款失败: %s", strings.TrimSpace(string(respBody)))
	}
	var out wechatRefundResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, fmt.Errorf("解析微信支付退款响应失败: %w", err)
	}
	if strings.TrimSpace(out.OutTradeNo) == "" {
		out.OutTradeNo = orderNo
	}
	if strings.TrimSpace(out.OutRefundNo) == "" {
		out.OutRefundNo = refundNo
	}
	if strings.TrimSpace(out.OutTradeNo) != orderNo || strings.TrimSpace(out.OutRefundNo) != refundNo {
		return nil, ErrInvalidNotify
	}
	return wechatRefundResult(out, orderNo, refundNo, string(respBody))
}

func (p *WechatV3Provider) QueryRefund(ctx context.Context, req QueryRefundRequest) (*RefundResult, error) {
	if err := p.ensureReady(); err != nil {
		return nil, err
	}
	refundNo := strings.TrimSpace(req.RefundNo)
	if refundNo == "" {
		return nil, ErrInvalidNotify
	}
	canonicalPath := fmt.Sprintf(wechatV3RefundQueryTpl, url.PathEscape(refundNo))
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+canonicalPath, nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	auth, err := p.authorization(http.MethodGet, canonicalPath, "")
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", auth)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("微信支付退款查询失败: %s", strings.TrimSpace(string(respBody)))
	}
	var out wechatRefundResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, fmt.Errorf("解析微信支付退款查询响应失败: %w", err)
	}
	return wechatRefundResult(out, strings.TrimSpace(req.OrderNo), refundNo, string(respBody))
}

func (p *WechatV3Provider) validateTransactionIdentity(tx wechatTransaction) error {
	if expectedAppID := strings.TrimSpace(p.cfg.AppID); expectedAppID != "" && strings.TrimSpace(tx.AppID) != expectedAppID {
		return ErrInvalidNotify
	}
	if expectedMchID := p.mchID(); expectedMchID != "" && strings.TrimSpace(tx.MchID) != expectedMchID {
		return ErrInvalidNotify
	}
	return nil
}

func (p *WechatV3Provider) DownloadPlatformCertificates(ctx context.Context) ([]WechatPlatformCertificate, error) {
	if err := p.ensureReady(); err != nil {
		return nil, err
	}
	url := p.baseURL + wechatV3CertPath
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	auth, err := p.authorization(http.MethodGet, wechatV3CertPath, "")
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", auth)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("微信支付平台证书下载失败: %s", strings.TrimSpace(string(respBody)))
	}
	var payload wechatCertificatesResponse
	if err := json.Unmarshal(respBody, &payload); err != nil {
		return nil, fmt.Errorf("解析微信支付平台证书响应失败: %w", err)
	}
	certs := make([]WechatPlatformCertificate, 0, len(payload.Data))
	for _, item := range payload.Data {
		plain, err := decryptWechatResource(strings.TrimSpace(p.cfg.APIv3Key), item.EncryptCertificate)
		if err != nil {
			return nil, err
		}
		certs = append(certs, WechatPlatformCertificate{
			SerialNo:    strings.TrimSpace(item.SerialNo),
			EffectiveAt: parseWechatCertTime(item.EffectiveTime),
			ExpireAt:    parseWechatCertTime(item.ExpireTime),
			Certificate: strings.TrimSpace(string(plain)),
		})
	}
	if len(certs) == 0 {
		return nil, errors.New("微信支付未返回平台证书")
	}
	return certs, nil
}

func (p *WechatV3Provider) ensureReady() error {
	if strings.TrimSpace(p.cfg.AppID) == "" || p.mchID() == "" {
		return errors.New("微信支付缺少app_id或mch_id")
	}
	if strings.TrimSpace(p.cfg.CertificateSerialNo) == "" {
		return errors.New("微信支付缺少商户证书序列号")
	}
	if strings.TrimSpace(p.cfg.APIv3Key) == "" {
		return errors.New("微信支付缺少APIv3密钥")
	}
	key, err := p.privateKey()
	if err != nil {
		return err
	}
	if key == nil {
		return errors.New("微信支付缺少商户私钥")
	}
	return nil
}

func (p *WechatV3Provider) privateKey() (*rsa.PrivateKey, error) {
	if p.merchantPrivateKey != nil {
		return p.merchantPrivateKey, nil
	}
	pemText := strings.TrimSpace(p.cfg.PrivateKeyPEM)
	if pemText == "" && strings.TrimSpace(p.cfg.PrivateKeyPath) != "" {
		raw, err := os.ReadFile(strings.TrimSpace(p.cfg.PrivateKeyPath))
		if err != nil {
			return nil, fmt.Errorf("读取微信支付商户私钥失败: %w", err)
		}
		pemText = string(raw)
	}
	if pemText == "" {
		return nil, nil
	}
	key, err := parseRSAPrivateKey([]byte(pemText))
	if err != nil {
		return nil, err
	}
	p.merchantPrivateKey = key
	return key, nil
}

func (p *WechatV3Provider) authorization(method, canonicalURL, body string) (string, error) {
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := randomNonce()
	message := method + "\n" + canonicalURL + "\n" + timestamp + "\n" + nonce + "\n" + body + "\n"
	signature, err := p.sign(message)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(
		`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",signature="%s",timestamp="%s",serial_no="%s"`,
		p.mchID(),
		nonce,
		signature,
		timestamp,
		strings.TrimSpace(p.cfg.CertificateSerialNo),
	), nil
}

func (p *WechatV3Provider) jsapiPayParams(orderNo, prepayID string) (PayParams, error) {
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := randomNonce()
	packageValue := "prepay_id=" + prepayID
	message := strings.TrimSpace(p.cfg.AppID) + "\n" + timestamp + "\n" + nonce + "\n" + packageValue + "\n"
	signature, err := p.sign(message)
	if err != nil {
		return nil, err
	}
	return PayParams{
		"provider":  ChannelWechat,
		"orderNo":   orderNo,
		"appId":     strings.TrimSpace(p.cfg.AppID),
		"timeStamp": timestamp,
		"nonceStr":  nonce,
		"package":   packageValue,
		"signType":  "RSA",
		"paySign":   signature,
	}, nil
}

func (p *WechatV3Provider) sign(message string) (string, error) {
	key, err := p.privateKey()
	if err != nil {
		return "", err
	}
	if key == nil {
		return "", errors.New("微信支付缺少商户私钥")
	}
	sum := sha256.Sum256([]byte(message))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func (p *WechatV3Provider) validateNotifyHeaders(r *http.Request, raw []byte) error {
	timestamp := r.Header.Get("Wechatpay-Timestamp")
	nonce := r.Header.Get("Wechatpay-Nonce")
	signature := r.Header.Get("Wechatpay-Signature")
	serial := r.Header.Get("Wechatpay-Serial")
	if timestamp == "" || nonce == "" || signature == "" {
		return ErrInvalidSignature
	}
	if !withinNotifyTolerance(timestamp, p.cfg.NotifyToleranceSeconds) {
		return ErrInvalidSignature
	}
	if configuredSerial := strings.TrimSpace(p.cfg.PlatformSerialNo); configuredSerial != "" && serial != configuredSerial {
		return ErrInvalidSignature
	}
	if p.cfg.AllowUnsignedDevNotify {
		return nil
	}
	publicKey, err := p.wechatPlatformPublicKey()
	if err != nil {
		return err
	}
	message := timestamp + "\n" + nonce + "\n" + string(raw) + "\n"
	decodedSignature, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return ErrInvalidSignature
	}
	sum := sha256.Sum256([]byte(message))
	if err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, sum[:], decodedSignature); err != nil {
		return ErrInvalidSignature
	}
	return nil
}

func (p *WechatV3Provider) wechatPlatformPublicKey() (*rsa.PublicKey, error) {
	if p.platformPublicKey != nil {
		return p.platformPublicKey, nil
	}
	pemText := firstNonEmptyPaymentString(p.cfg.PlatformPublicKeyPEM, p.cfg.PlatformCertPEM)
	if pemText == "" {
		path := firstNonEmptyPaymentString(p.cfg.PlatformPublicKeyPath, p.cfg.PlatformCertPath)
		if path == "" {
			return nil, ErrInvalidSignature
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("读取微信支付平台证书/公钥失败: %w", err)
		}
		pemText = string(raw)
	}
	publicKey, err := parseRSAPublicKeyOrCert([]byte(pemText))
	if err != nil {
		return nil, err
	}
	p.platformPublicKey = publicKey
	return publicKey, nil
}

func (p *WechatV3Provider) mchID() string {
	if strings.TrimSpace(p.cfg.MchID) != "" {
		return strings.TrimSpace(p.cfg.MchID)
	}
	return strings.TrimSpace(p.cfg.Merchant)
}

type wechatNotifyPayload struct {
	ID           string                 `json:"id"`
	CreateTime   string                 `json:"create_time"`
	EventType    string                 `json:"event_type"`
	ResourceType string                 `json:"resource_type"`
	Resource     wechatEncryptedPayload `json:"resource"`
	Summary      string                 `json:"summary"`
}

type wechatCertificatesResponse struct {
	Data []wechatCertificateItem `json:"data"`
}

type wechatCertificateItem struct {
	SerialNo           string                 `json:"serial_no"`
	EffectiveTime      string                 `json:"effective_time"`
	ExpireTime         string                 `json:"expire_time"`
	EncryptCertificate wechatEncryptedPayload `json:"encrypt_certificate"`
}

type wechatEncryptedPayload struct {
	Algorithm      string `json:"algorithm"`
	Ciphertext     string `json:"ciphertext"`
	AssociatedData string `json:"associated_data"`
	Nonce          string `json:"nonce"`
	OriginalType   string `json:"original_type"`
}

type wechatTransaction struct {
	AppID         string `json:"appid"`
	MchID         string `json:"mchid"`
	TransactionID string `json:"transaction_id"`
	OutTradeNo    string `json:"out_trade_no"`
	TradeState    string `json:"trade_state"`
	SuccessTime   string `json:"success_time"`
	Amount        struct {
		Total int64 `json:"total"`
	} `json:"amount"`
	Payer struct {
		OpenID string `json:"openid"`
	} `json:"payer"`
}

type wechatRefundResponse struct {
	RefundID      string `json:"refund_id"`
	OutRefundNo   string `json:"out_refund_no"`
	TransactionID string `json:"transaction_id"`
	OutTradeNo    string `json:"out_trade_no"`
	Status        string `json:"status"`
	SuccessTime   string `json:"success_time"`
	Amount        struct {
		Refund int64 `json:"refund"`
		Total  int64 `json:"total"`
	} `json:"amount"`
}

func normalizeWechatRefundStatus(status string) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "SUCCESS":
		return RefundStatusRefunded
	case "PROCESSING", "ABNORMAL":
		return RefundStatusPending
	case "CLOSED":
		return RefundStatusFailed
	default:
		return strings.ToLower(strings.TrimSpace(status))
	}
}

func wechatRefundResult(out wechatRefundResponse, fallbackOrderNo, fallbackRefundNo, rawBody string) (*RefundResult, error) {
	if strings.TrimSpace(out.OutTradeNo) == "" {
		out.OutTradeNo = fallbackOrderNo
	}
	if strings.TrimSpace(out.OutRefundNo) == "" {
		out.OutRefundNo = fallbackRefundNo
	}
	if strings.TrimSpace(out.OutRefundNo) == "" {
		return nil, ErrInvalidNotify
	}
	if fallbackOrderNo != "" && strings.TrimSpace(out.OutTradeNo) != fallbackOrderNo {
		return nil, ErrInvalidNotify
	}
	if strings.TrimSpace(out.OutRefundNo) != fallbackRefundNo {
		return nil, ErrInvalidNotify
	}
	refundedAt := time.Time{}
	if out.SuccessTime != "" {
		if parsed, err := time.Parse(time.RFC3339, out.SuccessTime); err == nil {
			refundedAt = parsed
		}
	}
	return &RefundResult{
		Channel:      ChannelWechat,
		OrderNo:      out.OutTradeNo,
		RefundNo:     out.OutRefundNo,
		RefundID:     out.RefundID,
		RefundStatus: normalizeWechatRefundStatus(out.Status),
		AmountCents:  out.Amount.Refund,
		RefundedAt:   refundedAt,
		RawBody:      rawBody,
	}, nil
}

func decryptWechatResource(apiV3Key string, resource wechatEncryptedPayload) ([]byte, error) {
	apiV3Key = strings.TrimSpace(apiV3Key)
	if len(apiV3Key) != 32 {
		return nil, ErrInvalidNotify
	}
	if !strings.EqualFold(strings.TrimSpace(resource.Algorithm), "AEAD_AES_256_GCM") {
		return nil, ErrInvalidNotify
	}
	ciphertext, err := base64.StdEncoding.DecodeString(resource.Ciphertext)
	if err != nil {
		return nil, ErrInvalidNotify
	}
	block, err := aes.NewCipher([]byte(apiV3Key))
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := aead.Open(nil, []byte(resource.Nonce), ciphertext, []byte(resource.AssociatedData))
	if err != nil {
		return nil, ErrInvalidSignature
	}
	return plain, nil
}

func parseRSAPrivateKey(raw []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("微信支付商户私钥PEM格式错误")
	}
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("微信支付商户私钥不是RSA私钥")
		}
		return rsaKey, nil
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("解析微信支付商户私钥失败: %w", err)
	}
	return key, nil
}

func parseRSAPublicKeyOrCert(raw []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("微信支付平台证书/公钥PEM格式错误")
	}
	if cert, err := x509.ParseCertificate(block.Bytes); err == nil {
		publicKey, ok := cert.PublicKey.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New("微信支付平台证书不是RSA证书")
		}
		return publicKey, nil
	}
	if key, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		publicKey, ok := key.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New("微信支付平台公钥不是RSA公钥")
		}
		return publicKey, nil
	}
	publicKey, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("解析微信支付平台证书/公钥失败: %w", err)
	}
	return publicKey, nil
}

func firstNonEmptyPaymentString(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

func truncate(value string, max int) string {
	value = strings.TrimSpace(value)
	if max <= 0 || len(value) <= max {
		return value
	}
	return value[:max]
}

func parseWechatCertTime(value string) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed
	}
	return time.Time{}
}
