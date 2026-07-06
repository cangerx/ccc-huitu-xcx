package payment

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestRegistryOnlyRegistersEnabledRealProviders(t *testing.T) {
	registry := NewRegistry(Config{})
	if _, err := registry.Get(ChannelMock); err != nil {
		t.Fatalf("mock provider should always be registered: %v", err)
	}
	if _, err := registry.Get(ChannelWechat); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("wechat should be disabled by default, got: %v", err)
	}
	if _, err := registry.Get(ChannelAlipay); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("alipay should be disabled by default, got: %v", err)
	}

	registry = NewRegistry(Config{
		Wechat: ProviderConfig{Enabled: true, Secret: "wechat-secret"},
	})
	if _, err := registry.Get(ChannelWechat); err != nil {
		t.Fatalf("enabled wechat provider should be registered: %v", err)
	}
	if _, err := registry.Get(ChannelAlipay); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("disabled alipay provider should not be registered, got: %v", err)
	}
}

func TestSignedJSONProviderPrepayReturnsSignedParams(t *testing.T) {
	provider := NewSignedJSONProvider(ChannelWechat, ProviderConfig{
		AppID:     "wx-app-id",
		Merchant:  "merchant-id",
		Secret:    "prepay-secret",
		NotifyURL: "https://api.example.com/api/v1/pay/wechat/notify",
	})
	params, err := provider.Prepay(context.Background(), PrepayRequest{
		OrderNo:     "VIP1001",
		AmountCents: 3000,
		Description: "月度会员",
		UserID:      1,
	})
	if err != nil {
		t.Fatal(err)
	}
	nonce, _ := params["nonce"].(string)
	timestamp, _ := params["timestamp"].(string)
	paySign, _ := params["paySign"].(string)
	if nonce == "" || timestamp == "" || paySign == "" {
		t.Fatalf("signed params missing: %#v", params)
	}
	expected := SignPrepay(ChannelWechat, "prepay-secret", PrepaySignInput{
		AppID:       "wx-app-id",
		Merchant:    "merchant-id",
		OrderNo:     "VIP1001",
		AmountCents: 3000,
		Description: "月度会员",
		NotifyURL:   "https://api.example.com/api/v1/pay/wechat/notify",
		Nonce:       nonce,
		Timestamp:   timestamp,
	})
	if paySign != expected {
		t.Fatalf("paySign mismatch: got %s expected %s", paySign, expected)
	}
}

func TestSignedJSONProviderPrepayRequiresSecretByDefault(t *testing.T) {
	provider := NewSignedJSONProvider(ChannelWechat, ProviderConfig{})
	_, err := provider.Prepay(context.Background(), PrepayRequest{OrderNo: "VIP1001", AmountCents: 3000})
	if !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature, got %v", err)
	}
}

func TestMockProviderQueryOrderReturnsPending(t *testing.T) {
	result, err := NewMockProvider().QueryOrder(context.Background(), QueryOrderRequest{OrderNo: "VIP1001"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Channel != ChannelMock || result.OrderNo != "VIP1001" || result.Paid {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestSignedJSONProviderQueryOrderReturnsWaitNotify(t *testing.T) {
	result, err := NewSignedJSONProvider(ChannelWechat, ProviderConfig{Secret: "test"}).QueryOrder(context.Background(), QueryOrderRequest{OrderNo: "VIP1001"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Channel != ChannelWechat || result.TradeStatus != "WAIT_NOTIFY" || result.Paid {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestSignedJSONProviderParseNotifyWithSignature(t *testing.T) {
	provider := NewSignedJSONProvider(ChannelWechat, ProviderConfig{Secret: "test-secret"})
	timestamp := currentTestTimestamp()
	input := NotifySignInput{
		OrderNo:       "VIP1001",
		TransactionID: "wx_tx_1001",
		AmountCents:   3000,
		TradeStatus:   "SUCCESS",
		PaidAt:        "2026-07-04T10:00:00+08:00",
		Nonce:         "nonce-1",
		Timestamp:     timestamp,
	}
	signature := SignNotify(ChannelWechat, "test-secret", input)
	body := `{"orderNo":"VIP1001","transactionId":"wx_tx_1001","payerAccount":" PAYER-OPENID-1 ","amountCents":3000,"tradeStatus":"SUCCESS","paidAt":"2026-07-04T10:00:00+08:00","nonce":"nonce-1","timestamp":"` + timestamp + `","signature":"` + signature + `"}`

	req, err := http.NewRequest(http.MethodPost, "/api/v1/pay/wechat/notify", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	notify, err := provider.ParseNotify(req)
	if err != nil {
		t.Fatalf("ParseNotify returned error: %v", err)
	}
	if notify.Channel != ChannelWechat || notify.OrderNo != input.OrderNo || notify.TransactionID != input.TransactionID {
		t.Fatalf("unexpected notification: %#v", notify)
	}
	if notify.PayerAccount != "payer-openid-1" {
		t.Fatalf("payer account = %q", notify.PayerAccount)
	}
}

func TestSignedJSONProviderRejectsInvalidSignature(t *testing.T) {
	provider := NewSignedJSONProvider(ChannelAlipay, ProviderConfig{Secret: "test-secret"})
	body := `{"orderNo":"VIP1001","transactionId":"ali_tx_1001","amountCents":3000,"tradeStatus":"TRADE_SUCCESS","nonce":"nonce-1","timestamp":"` + currentTestTimestamp() + `","signature":"bad-sign"}`

	req, err := http.NewRequest(http.MethodPost, "/api/v1/pay/alipay/notify", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.ParseNotify(req); err == nil {
		t.Fatal("expected invalid signature error")
	}
}

func TestSignedJSONProviderDevModeRequiresExplicitFlagWithoutSecret(t *testing.T) {
	provider := NewSignedJSONProvider(ChannelWechat, ProviderConfig{})
	body := `{"orderNo":"VIP1001","transactionId":"wx_tx_1001","amountCents":3000,"tradeStatus":"SUCCESS"}`

	req, err := http.NewRequest(http.MethodPost, "/api/v1/pay/wechat/notify", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.ParseNotify(req); err == nil {
		t.Fatal("expected signature error without devMode")
	}

	req, err = http.NewRequest(http.MethodPost, "/api/v1/pay/wechat/notify", bytes.NewBufferString(`{"orderNo":"VIP1001","transactionId":"wx_tx_1001","amountCents":3000,"tradeStatus":"SUCCESS","devMode":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.ParseNotify(req); err == nil {
		t.Fatal("expected devMode to fail when unsigned dev notify is disabled")
	}

	provider = NewSignedJSONProvider(ChannelWechat, ProviderConfig{AllowUnsignedDevNotify: true})
	req, err = http.NewRequest(http.MethodPost, "/api/v1/pay/wechat/notify", bytes.NewBufferString(`{"orderNo":"VIP1001","transactionId":"wx_tx_1001","amountCents":3000,"tradeStatus":"SUCCESS","devMode":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.ParseNotify(req); err != nil {
		t.Fatalf("expected devMode notification to pass: %v", err)
	}
}

func TestSignedJSONProviderRejectsMissingNonceOrTimestamp(t *testing.T) {
	provider := NewSignedJSONProvider(ChannelWechat, ProviderConfig{Secret: "test-secret"})
	input := NotifySignInput{
		OrderNo:       "VIP1001",
		TransactionID: "wx_tx_1001",
		AmountCents:   3000,
		TradeStatus:   "SUCCESS",
	}
	signature := SignNotify(ChannelWechat, "test-secret", input)
	body := `{"orderNo":"VIP1001","transactionId":"wx_tx_1001","amountCents":3000,"tradeStatus":"SUCCESS","signature":"` + signature + `"}`

	req, err := http.NewRequest(http.MethodPost, "/api/v1/pay/wechat/notify", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.ParseNotify(req); err == nil {
		t.Fatal("expected missing nonce/timestamp to fail")
	}
}

func TestSignedJSONProviderRejectsStaleTimestamp(t *testing.T) {
	provider := NewSignedJSONProvider(ChannelWechat, ProviderConfig{Secret: "test-secret", NotifyToleranceSeconds: 300})
	timestamp := "1000"
	input := NotifySignInput{
		OrderNo:       "VIP1001",
		TransactionID: "wx_tx_1001",
		AmountCents:   3000,
		TradeStatus:   "SUCCESS",
		Nonce:         "nonce-1",
		Timestamp:     timestamp,
	}
	signature := SignNotify(ChannelWechat, "test-secret", input)
	body := `{"orderNo":"VIP1001","transactionId":"wx_tx_1001","amountCents":3000,"tradeStatus":"SUCCESS","nonce":"nonce-1","timestamp":"` + timestamp + `","signature":"` + signature + `"}`

	req, err := http.NewRequest(http.MethodPost, "/api/v1/pay/wechat/notify", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.ParseNotify(req); err == nil {
		t.Fatal("expected stale timestamp to fail")
	}
}

func currentTestTimestamp() string {
	return strconv.FormatInt(time.Now().Unix(), 10)
}
