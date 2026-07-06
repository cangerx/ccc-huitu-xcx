package payment

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	alipayDefaultGateway   = "https://openapi.alipay.com/gateway.do"
	alipayTradeAppPay      = "alipay.trade.app.pay"
	alipayTradeQuery       = "alipay.trade.query"
	alipayTradeRefund      = "alipay.trade.refund"
	alipayTradeRefundQuery = "alipay.trade.fastpay.refund.query"
	alipayDefaultFormat    = "JSON"
	alipayDefaultCharset   = "utf-8"
	alipayDefaultVersion   = "1.0"
	alipayDefaultProduct   = "QUICK_MSECURITY_PAY"
	alipayNotifyMaxBody    = 2 << 20
	alipayTimeLayout       = "2006-01-02 15:04:05"
	alipayAmountCentFormat = "%.2f"
)

type AlipayProvider struct {
	cfg             ProviderConfig
	gateway         string
	merchantKey     *rsa.PrivateKey
	alipayPublicKey *rsa.PublicKey
	now             func() time.Time
	client          *http.Client
}

func NewAlipayProvider(cfg ProviderConfig) *AlipayProvider {
	gateway := strings.TrimSpace(cfg.BaseURL)
	if gateway == "" {
		gateway = alipayDefaultGateway
	}
	return &AlipayProvider{
		cfg:     cfg,
		gateway: gateway,
		now:     time.Now,
		client:  &http.Client{Timeout: 15 * time.Second},
	}
}

func (p *AlipayProvider) Channel() string {
	return ChannelAlipay
}

func (p *AlipayProvider) Prepay(_ context.Context, req PrepayRequest) (PayParams, error) {
	if err := p.ensureReady(); err != nil {
		return nil, err
	}
	bizContent, err := json.Marshal(map[string]any{
		"out_trade_no": req.OrderNo,
		"total_amount": centsToAlipayAmount(req.AmountCents),
		"subject":      truncate(req.Description, 256),
		"product_code": alipayDefaultProduct,
	})
	if err != nil {
		return nil, err
	}

	params := url.Values{}
	params.Set("app_id", strings.TrimSpace(p.cfg.AppID))
	params.Set("method", alipayTradeAppPay)
	params.Set("format", alipayDefaultFormat)
	params.Set("charset", alipayDefaultCharset)
	params.Set("sign_type", "RSA2")
	params.Set("timestamp", p.now().Format(alipayTimeLayout))
	params.Set("version", alipayDefaultVersion)
	params.Set("notify_url", p.notifyURL())
	params.Set("biz_content", string(bizContent))

	signature, err := p.sign(alipayCanonicalPayload(params))
	if err != nil {
		return nil, err
	}
	params.Set("sign", signature)
	orderString := params.Encode()
	return PayParams{
		"provider":    ChannelAlipay,
		"orderNo":     req.OrderNo,
		"amountCent":  req.AmountCents,
		"orderString": orderString,
		"gateway":     p.gateway,
		"signType":    "RSA2",
		"notifyUrl":   p.notifyURL(),
	}, nil
}

func (p *AlipayProvider) ParseNotify(r *http.Request) (*Notification, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, alipayNotifyMaxBody))
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	form, err := parseAlipayNotifyForm(r, raw)
	if err != nil {
		return nil, err
	}
	if err := p.verifyNotify(form); err != nil {
		return nil, err
	}

	orderNo := strings.TrimSpace(form.Get("out_trade_no"))
	transactionID := strings.TrimSpace(form.Get("trade_no"))
	status := strings.TrimSpace(form.Get("trade_status"))
	if err := p.validateNotifyIdentity(form); err != nil {
		return nil, err
	}
	amountCents, err := alipayAmountToCents(form.Get("total_amount"))
	if err != nil {
		return nil, ErrInvalidNotify
	}
	if orderNo == "" || transactionID == "" || amountCents <= 0 {
		return nil, ErrInvalidNotify
	}
	if !isPaidTradeStatus(status) {
		return nil, ErrTradeNotPaid
	}

	paidAt := time.Now()
	for _, key := range []string{"gmt_payment", "notify_time"} {
		if parsed, ok := parseAlipayTime(form.Get(key)); ok {
			paidAt = parsed
			break
		}
	}
	return &Notification{
		Channel:       ChannelAlipay,
		OrderNo:       orderNo,
		TransactionID: transactionID,
		PayerAccount:  normalizePayerAccount(firstNonEmptyPaymentString(form.Get("buyer_id"), form.Get("buyer_logon_id"))),
		AmountCents:   amountCents,
		PaidAt:        paidAt,
		RawBody:       string(raw),
	}, nil
}

func (p *AlipayProvider) QueryOrder(ctx context.Context, req QueryOrderRequest) (*QueryOrderResult, error) {
	if err := p.ensureQueryReady(); err != nil {
		return nil, err
	}
	orderNo := strings.TrimSpace(req.OrderNo)
	if orderNo == "" {
		return nil, ErrInvalidNotify
	}
	bizContent, err := json.Marshal(map[string]any{
		"out_trade_no": orderNo,
	})
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("app_id", strings.TrimSpace(p.cfg.AppID))
	params.Set("method", alipayTradeQuery)
	params.Set("format", alipayDefaultFormat)
	params.Set("charset", alipayDefaultCharset)
	params.Set("sign_type", "RSA2")
	params.Set("timestamp", p.now().Format(alipayTimeLayout))
	params.Set("version", alipayDefaultVersion)
	params.Set("biz_content", string(bizContent))

	signature, err := p.sign(alipayCanonicalPayload(params))
	if err != nil {
		return nil, err
	}
	params.Set("sign", signature)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.gateway, bytes.NewBufferString(params.Encode()))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, alipayNotifyMaxBody))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("支付宝订单查询失败: %s", strings.TrimSpace(string(respBody)))
	}
	result, err := p.parseQueryOrderResponse(respBody, orderNo)
	if err != nil {
		return nil, err
	}
	result.RawBody = string(respBody)
	return result, nil
}

func (p *AlipayProvider) Refund(ctx context.Context, req RefundRequest) (*RefundResult, error) {
	if err := p.ensureQueryReady(); err != nil {
		return nil, err
	}
	orderNo := strings.TrimSpace(req.OrderNo)
	refundNo := strings.TrimSpace(req.RefundNo)
	if orderNo == "" || refundNo == "" || req.AmountCents <= 0 {
		return nil, ErrInvalidNotify
	}
	biz := map[string]any{
		"out_trade_no":   orderNo,
		"refund_amount":  centsToAlipayAmount(req.AmountCents),
		"refund_reason":  truncate(req.Reason, 256),
		"out_request_no": refundNo,
	}
	bizContent, err := json.Marshal(biz)
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("app_id", strings.TrimSpace(p.cfg.AppID))
	params.Set("method", alipayTradeRefund)
	params.Set("format", alipayDefaultFormat)
	params.Set("charset", alipayDefaultCharset)
	params.Set("sign_type", "RSA2")
	params.Set("timestamp", p.now().Format(alipayTimeLayout))
	params.Set("version", alipayDefaultVersion)
	params.Set("biz_content", string(bizContent))

	signature, err := p.sign(alipayCanonicalPayload(params))
	if err != nil {
		return nil, err
	}
	params.Set("sign", signature)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.gateway, bytes.NewBufferString(params.Encode()))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, alipayNotifyMaxBody))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("支付宝退款失败: %s", strings.TrimSpace(string(respBody)))
	}
	result, err := p.parseRefundResponse(respBody, orderNo, refundNo)
	if err != nil {
		return nil, err
	}
	result.RawBody = string(respBody)
	return result, nil
}

func (p *AlipayProvider) QueryRefund(ctx context.Context, req QueryRefundRequest) (*RefundResult, error) {
	if err := p.ensureQueryReady(); err != nil {
		return nil, err
	}
	orderNo := strings.TrimSpace(req.OrderNo)
	refundNo := strings.TrimSpace(req.RefundNo)
	if orderNo == "" || refundNo == "" {
		return nil, ErrInvalidNotify
	}
	bizContent, err := json.Marshal(map[string]any{
		"out_trade_no":   orderNo,
		"out_request_no": refundNo,
	})
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("app_id", strings.TrimSpace(p.cfg.AppID))
	params.Set("method", alipayTradeRefundQuery)
	params.Set("format", alipayDefaultFormat)
	params.Set("charset", alipayDefaultCharset)
	params.Set("sign_type", "RSA2")
	params.Set("timestamp", p.now().Format(alipayTimeLayout))
	params.Set("version", alipayDefaultVersion)
	params.Set("biz_content", string(bizContent))

	signature, err := p.sign(alipayCanonicalPayload(params))
	if err != nil {
		return nil, err
	}
	params.Set("sign", signature)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.gateway, bytes.NewBufferString(params.Encode()))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, alipayNotifyMaxBody))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("支付宝退款查询失败: %s", strings.TrimSpace(string(respBody)))
	}
	result, err := p.parseRefundQueryResponse(respBody, orderNo, refundNo)
	if err != nil {
		return nil, err
	}
	result.RawBody = string(respBody)
	return result, nil
}

func (p *AlipayProvider) parseQueryOrderResponse(raw []byte, fallbackOrderNo string) (*QueryOrderResult, error) {
	var envelope alipayQueryEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("解析支付宝订单查询响应失败: %w", err)
	}
	if len(envelope.Response) == 0 {
		return nil, ErrInvalidNotify
	}
	if strings.TrimSpace(envelope.Sign) == "" {
		return nil, ErrInvalidSignature
	}
	if err := p.verifyAlipayJSONNode(envelope.Response, envelope.Sign, envelope.SignType); err != nil {
		return nil, err
	}
	var data alipayQueryResponse
	if err := json.Unmarshal(envelope.Response, &data); err != nil {
		return nil, fmt.Errorf("解析支付宝订单查询结果失败: %w", err)
	}
	if data.Code != "" && data.Code != "10000" {
		return &QueryOrderResult{
			Channel:     ChannelAlipay,
			OrderNo:     firstNonEmptyPaymentString(data.OutTradeNo, fallbackOrderNo),
			TradeStatus: firstNonEmptyPaymentString(data.SubCode, data.Code),
			Paid:        false,
		}, nil
	}
	if err := p.validateQueryIdentity(data); err != nil {
		return nil, err
	}
	amountCents := int64(0)
	for _, amount := range []string{data.TotalAmount, data.ReceiptAmount, data.BuyerPayAmount} {
		if strings.TrimSpace(amount) == "" {
			continue
		}
		parsed, err := alipayAmountToCents(amount)
		if err != nil {
			return nil, err
		}
		amountCents = parsed
		break
	}
	paidAt := time.Time{}
	for _, value := range []string{data.SendPayDate, data.GMTPayment} {
		if parsed, ok := parseAlipayTime(value); ok {
			paidAt = parsed
			break
		}
	}
	return &QueryOrderResult{
		Channel:       ChannelAlipay,
		OrderNo:       firstNonEmptyPaymentString(data.OutTradeNo, fallbackOrderNo),
		TransactionID: data.TradeNo,
		PayerAccount:  normalizePayerAccount(firstNonEmptyPaymentString(data.BuyerID, data.BuyerLogonID)),
		AmountCents:   amountCents,
		TradeStatus:   data.TradeStatus,
		Paid:          isPaidTradeStatus(data.TradeStatus),
		PaidAt:        paidAt,
	}, nil
}

func (p *AlipayProvider) parseRefundResponse(raw []byte, fallbackOrderNo, fallbackRefundNo string) (*RefundResult, error) {
	var envelope alipayRefundEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("解析支付宝退款响应失败: %w", err)
	}
	if len(envelope.Response) == 0 {
		return nil, ErrInvalidNotify
	}
	if strings.TrimSpace(envelope.Sign) == "" {
		return nil, ErrInvalidSignature
	}
	if err := p.verifyAlipayJSONNode(envelope.Response, envelope.Sign, envelope.SignType); err != nil {
		return nil, err
	}
	var data alipayRefundResponse
	if err := json.Unmarshal(envelope.Response, &data); err != nil {
		return nil, fmt.Errorf("解析支付宝退款结果失败: %w", err)
	}
	if data.Code != "" && data.Code != "10000" {
		message := firstNonEmptyPaymentString(data.SubMsg, data.Msg, data.SubCode, data.Code)
		return nil, fmt.Errorf("支付宝退款失败: %s", message)
	}
	if expectedAppID := strings.TrimSpace(p.cfg.AppID); expectedAppID != "" && strings.TrimSpace(data.AppID) != "" && strings.TrimSpace(data.AppID) != expectedAppID {
		return nil, ErrInvalidNotify
	}
	amountCents, err := alipayAmountToCents(data.RefundFee)
	if err != nil {
		return nil, err
	}
	refundedAt := time.Time{}
	for _, value := range []string{data.GMTRefundPay, data.SendBackFeeDate} {
		if parsed, ok := parseAlipayTime(value); ok {
			refundedAt = parsed
			break
		}
	}
	return &RefundResult{
		Channel:      ChannelAlipay,
		OrderNo:      firstNonEmptyPaymentString(data.OutTradeNo, fallbackOrderNo),
		RefundNo:     fallbackRefundNo,
		RefundID:     data.TradeNo,
		RefundStatus: RefundStatusRefunded,
		AmountCents:  amountCents,
		RefundedAt:   refundedAt,
	}, nil
}

func (p *AlipayProvider) parseRefundQueryResponse(raw []byte, fallbackOrderNo, fallbackRefundNo string) (*RefundResult, error) {
	var envelope alipayRefundQueryEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("解析支付宝退款查询响应失败: %w", err)
	}
	if len(envelope.Response) == 0 {
		return nil, ErrInvalidNotify
	}
	if strings.TrimSpace(envelope.Sign) == "" {
		return nil, ErrInvalidSignature
	}
	if err := p.verifyAlipayJSONNode(envelope.Response, envelope.Sign, envelope.SignType); err != nil {
		return nil, err
	}
	var data alipayRefundQueryResponse
	if err := json.Unmarshal(envelope.Response, &data); err != nil {
		return nil, fmt.Errorf("解析支付宝退款查询结果失败: %w", err)
	}
	if data.Code != "" && data.Code != "10000" {
		message := firstNonEmptyPaymentString(data.SubMsg, data.Msg, data.SubCode, data.Code)
		return nil, fmt.Errorf("支付宝退款查询失败: %s", message)
	}
	if strings.TrimSpace(data.OutTradeNo) != "" && strings.TrimSpace(data.OutTradeNo) != fallbackOrderNo {
		return nil, ErrInvalidNotify
	}
	amountCents, err := alipayAmountToCents(data.RefundAmount)
	if err != nil {
		return nil, err
	}
	refundStatus := normalizeAlipayRefundStatus(data.RefundStatus)
	refundedAt := time.Time{}
	for _, value := range []string{data.GMTRefundPay, data.SendBackFeeDate} {
		if parsed, ok := parseAlipayTime(value); ok {
			refundedAt = parsed
			break
		}
	}
	return &RefundResult{
		Channel:      ChannelAlipay,
		OrderNo:      firstNonEmptyPaymentString(data.OutTradeNo, fallbackOrderNo),
		RefundNo:     fallbackRefundNo,
		RefundID:     data.TradeNo,
		RefundStatus: refundStatus,
		AmountCents:  amountCents,
		RefundedAt:   refundedAt,
	}, nil
}

func (p *AlipayProvider) verifyAlipayJSONNode(node json.RawMessage, signature, signType string) error {
	if strings.TrimSpace(signType) != "" && !strings.EqualFold(strings.TrimSpace(signType), "RSA2") {
		return ErrInvalidSignature
	}
	publicKey, err := p.platformPublicKey()
	if err != nil {
		return err
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return ErrInvalidSignature
	}
	sum := sha256.Sum256(bytes.TrimSpace(node))
	if err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, sum[:], decoded); err != nil {
		return ErrInvalidSignature
	}
	return nil
}

func (p *AlipayProvider) validateQueryIdentity(data alipayQueryResponse) error {
	if expectedAppID := strings.TrimSpace(p.cfg.AppID); expectedAppID != "" && strings.TrimSpace(data.AppID) != "" && strings.TrimSpace(data.AppID) != expectedAppID {
		return ErrInvalidNotify
	}
	if expectedMerchant := strings.TrimSpace(p.cfg.Merchant); expectedMerchant != "" {
		sellerID := firstNonEmptyPaymentString(data.SellerID, data.SellerEmail)
		if sellerID != "" && sellerID != expectedMerchant {
			return ErrInvalidNotify
		}
	}
	return nil
}

func (p *AlipayProvider) validateNotifyIdentity(form url.Values) error {
	if expectedAppID := strings.TrimSpace(p.cfg.AppID); expectedAppID != "" && strings.TrimSpace(form.Get("app_id")) != expectedAppID {
		return ErrInvalidNotify
	}
	if expectedMerchant := strings.TrimSpace(p.cfg.Merchant); expectedMerchant != "" {
		sellerID := firstNonEmptyPaymentString(form.Get("seller_id"), form.Get("seller_email"))
		if sellerID == "" || sellerID != expectedMerchant {
			return ErrInvalidNotify
		}
	}
	return nil
}

func (p *AlipayProvider) ensureReady() error {
	if strings.TrimSpace(p.cfg.AppID) == "" {
		return errors.New("支付宝支付缺少app_id")
	}
	if p.notifyURL() == "" {
		return errors.New("支付宝支付缺少notify_url")
	}
	key, err := p.privateKey()
	if err != nil {
		return err
	}
	if key == nil {
		return errors.New("支付宝支付缺少应用私钥")
	}
	return nil
}

func (p *AlipayProvider) ensureQueryReady() error {
	if strings.TrimSpace(p.cfg.AppID) == "" {
		return errors.New("支付宝支付缺少app_id")
	}
	key, err := p.privateKey()
	if err != nil {
		return err
	}
	if key == nil {
		return errors.New("支付宝支付缺少应用私钥")
	}
	return nil
}

func (p *AlipayProvider) notifyURL() string {
	if strings.TrimSpace(p.cfg.NotifyURL) != "" {
		return strings.TrimSpace(p.cfg.NotifyURL)
	}
	return "/api/v1/pay/alipay/notify"
}

func (p *AlipayProvider) privateKey() (*rsa.PrivateKey, error) {
	if p.merchantKey != nil {
		return p.merchantKey, nil
	}
	pemText := strings.TrimSpace(p.cfg.PrivateKeyPEM)
	if pemText == "" && strings.TrimSpace(p.cfg.PrivateKeyPath) != "" {
		raw, err := os.ReadFile(strings.TrimSpace(p.cfg.PrivateKeyPath))
		if err != nil {
			return nil, fmt.Errorf("读取支付宝应用私钥失败: %w", err)
		}
		pemText = string(raw)
	}
	if pemText == "" {
		return nil, nil
	}
	key, err := parseRSAPrivateKey([]byte(pemText))
	if err != nil {
		return nil, fmt.Errorf("解析支付宝应用私钥失败: %w", err)
	}
	p.merchantKey = key
	return key, nil
}

func (p *AlipayProvider) platformPublicKey() (*rsa.PublicKey, error) {
	if p.alipayPublicKey != nil {
		return p.alipayPublicKey, nil
	}
	pemText := firstNonEmptyPaymentString(p.cfg.PlatformPublicKeyPEM, p.cfg.PlatformCertPEM)
	if pemText == "" {
		path := firstNonEmptyPaymentString(p.cfg.PlatformPublicKeyPath, p.cfg.PlatformCertPath)
		if path == "" {
			return nil, ErrInvalidSignature
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("读取支付宝公钥失败: %w", err)
		}
		pemText = string(raw)
	}
	key, err := parseRSAPublicKeyOrCert([]byte(pemText))
	if err != nil {
		return nil, fmt.Errorf("解析支付宝公钥失败: %w", err)
	}
	p.alipayPublicKey = key
	return key, nil
}

func (p *AlipayProvider) sign(message string) (string, error) {
	key, err := p.privateKey()
	if err != nil {
		return "", err
	}
	if key == nil {
		return "", errors.New("支付宝支付缺少应用私钥")
	}
	sum := sha256.Sum256([]byte(message))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func (p *AlipayProvider) verifyNotify(form url.Values) error {
	if strings.TrimSpace(form.Get("sign_type")) != "" && !strings.EqualFold(strings.TrimSpace(form.Get("sign_type")), "RSA2") {
		return ErrInvalidSignature
	}
	signature := strings.TrimSpace(form.Get("sign"))
	if signature == "" {
		return ErrInvalidSignature
	}
	publicKey, err := p.platformPublicKey()
	if err != nil {
		return err
	}
	decoded, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return ErrInvalidSignature
	}
	message := alipayCanonicalPayload(form)
	sum := sha256.Sum256([]byte(message))
	if err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, sum[:], decoded); err != nil {
		return ErrInvalidSignature
	}
	return nil
}

func parseAlipayNotifyForm(r *http.Request, raw []byte) (url.Values, error) {
	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.Contains(contentType, "application/x-www-form-urlencoded") || strings.Contains(contentType, "multipart/form-data") {
		form, err := url.ParseQuery(string(raw))
		if err != nil {
			return nil, ErrInvalidNotify
		}
		return form, nil
	}
	form, err := url.ParseQuery(string(raw))
	if err == nil && len(form) > 0 {
		return form, nil
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, ErrInvalidNotify
	}
	values := url.Values{}
	for key, value := range payload {
		values.Set(key, fmt.Sprint(value))
	}
	return values, nil
}

func alipayCanonicalPayload(values url.Values) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		if key == "sign" || key == "sign_type" {
			continue
		}
		if len(values[key]) == 0 {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+values.Get(key))
	}
	return strings.Join(parts, "&")
}

func centsToAlipayAmount(cents int64) string {
	return fmt.Sprintf(alipayAmountCentFormat, float64(cents)/100)
}

func alipayAmountToCents(amount string) (int64, error) {
	amount = strings.TrimSpace(amount)
	if amount == "" {
		return 0, ErrInvalidNotify
	}
	parts := strings.SplitN(amount, ".", 3)
	if len(parts) > 2 {
		return 0, ErrInvalidNotify
	}
	yuan, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, err
	}
	cents := yuan * 100
	if len(parts) == 2 {
		decimal := parts[1]
		if len(decimal) > 2 {
			return 0, ErrInvalidNotify
		}
		if len(decimal) == 1 {
			decimal += "0"
		}
		if decimal != "" {
			fen, err := strconv.ParseInt(decimal, 10, 64)
			if err != nil {
				return 0, err
			}
			cents += fen
		}
	}
	return cents, nil
}

func parseAlipayTime(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, false
	}
	if parsed, err := time.ParseInLocation(alipayTimeLayout, value, time.Local); err == nil {
		return parsed, true
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed, true
	}
	return time.Time{}, false
}

func isAlipayAppProtocol(protocol string) bool {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "alipay_app", "app", "rsa2", "alipay_rsa2":
		return true
	default:
		return false
	}
}

type alipayQueryEnvelope struct {
	Response json.RawMessage `json:"alipay_trade_query_response"`
	Sign     string          `json:"sign"`
	SignType string          `json:"sign_type"`
}

type alipayRefundEnvelope struct {
	Response json.RawMessage `json:"alipay_trade_refund_response"`
	Sign     string          `json:"sign"`
	SignType string          `json:"sign_type"`
}

type alipayRefundQueryEnvelope struct {
	Response json.RawMessage `json:"alipay_trade_fastpay_refund_query_response"`
	Sign     string          `json:"sign"`
	SignType string          `json:"sign_type"`
}

type alipayQueryResponse struct {
	Code           string `json:"code"`
	Msg            string `json:"msg"`
	SubCode        string `json:"sub_code"`
	SubMsg         string `json:"sub_msg"`
	AppID          string `json:"app_id"`
	TradeNo        string `json:"trade_no"`
	OutTradeNo     string `json:"out_trade_no"`
	BuyerID        string `json:"buyer_id"`
	BuyerLogonID   string `json:"buyer_logon_id"`
	SellerID       string `json:"seller_id"`
	SellerEmail    string `json:"seller_email"`
	TradeStatus    string `json:"trade_status"`
	TotalAmount    string `json:"total_amount"`
	ReceiptAmount  string `json:"receipt_amount"`
	BuyerPayAmount string `json:"buyer_pay_amount"`
	SendPayDate    string `json:"send_pay_date"`
	GMTPayment     string `json:"gmt_payment"`
}

type alipayRefundResponse struct {
	Code            string `json:"code"`
	Msg             string `json:"msg"`
	SubCode         string `json:"sub_code"`
	SubMsg          string `json:"sub_msg"`
	AppID           string `json:"app_id"`
	TradeNo         string `json:"trade_no"`
	OutTradeNo      string `json:"out_trade_no"`
	BuyerID         string `json:"buyer_id"`
	BuyerLogonID    string `json:"buyer_logon_id"`
	FundChange      string `json:"fund_change"`
	RefundFee       string `json:"refund_fee"`
	GMTRefundPay    string `json:"gmt_refund_pay"`
	SendBackFeeDate string `json:"send_back_fee_date"`
}

type alipayRefundQueryResponse struct {
	Code            string `json:"code"`
	Msg             string `json:"msg"`
	SubCode         string `json:"sub_code"`
	SubMsg          string `json:"sub_msg"`
	TradeNo         string `json:"trade_no"`
	OutTradeNo      string `json:"out_trade_no"`
	OutRequestNo    string `json:"out_request_no"`
	RefundReason    string `json:"refund_reason"`
	RefundAmount    string `json:"refund_amount"`
	RefundStatus    string `json:"refund_status"`
	GMTRefundPay    string `json:"gmt_refund_pay"`
	SendBackFeeDate string `json:"send_back_fee_date"`
}

func normalizeAlipayRefundStatus(status string) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "", "REFUND_SUCCESS":
		return RefundStatusRefunded
	case "REFUND_PROCESSING":
		return RefundStatusPending
	case "REFUND_FAIL":
		return RefundStatusFailed
	default:
		return strings.ToLower(strings.TrimSpace(status))
	}
}
