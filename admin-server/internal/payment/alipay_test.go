package payment

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestAlipayProviderPrepayReturnsSignedOrderString(t *testing.T) {
	keyPEM := testRSAPrivateKeyPEM(t)
	provider := NewAlipayProvider(ProviderConfig{
		AppID:         "ali-app-id",
		NotifyURL:     "https://api.example.com/api/v1/pay/alipay/notify",
		PrivateKeyPEM: keyPEM,
	})
	provider.now = func() time.Time { return time.Date(2026, 7, 4, 10, 0, 0, 0, time.Local) }

	params, err := provider.Prepay(context.Background(), PrepayRequest{
		OrderNo:     "VIP1001",
		AmountCents: 6800,
		Description: "连续包月",
	})
	if err != nil {
		t.Fatal(err)
	}
	orderString, _ := params["orderString"].(string)
	if orderString == "" {
		t.Fatalf("orderString missing: %#v", params)
	}
	values, err := url.ParseQuery(orderString)
	if err != nil {
		t.Fatal(err)
	}
	if values.Get("app_id") != "ali-app-id" || values.Get("method") != alipayTradeAppPay || values.Get("sign_type") != "RSA2" {
		t.Fatalf("unexpected order string params: %s", orderString)
	}
	if values.Get("notify_url") != "https://api.example.com/api/v1/pay/alipay/notify" {
		t.Fatalf("unexpected notify url: %s", values.Get("notify_url"))
	}
	if values.Get("sign") == "" {
		t.Fatalf("sign missing: %s", orderString)
	}
	if params["provider"] != ChannelAlipay || params["gateway"] != alipayDefaultGateway {
		t.Fatalf("unexpected pay params: %#v", params)
	}
}

func TestAlipayProviderParseNotifyWithRSA2Signature(t *testing.T) {
	platformKey, platformPublicPEM := testRSAPublicKeyPEM(t)
	form := url.Values{}
	form.Set("app_id", "ali-app-id")
	form.Set("seller_id", "seller-2088")
	form.Set("trade_no", "2026070422000001")
	form.Set("out_trade_no", "VIP1001")
	form.Set("buyer_id", "BUYER-2088")
	form.Set("trade_status", "TRADE_SUCCESS")
	form.Set("total_amount", "68.00")
	form.Set("gmt_payment", "2026-07-04 10:00:00")
	form.Set("sign_type", "RSA2")
	form.Set("sign", signAlipayFormForTest(t, platformKey, form))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/pay/alipay/notify", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	provider := NewAlipayProvider(ProviderConfig{
		AppID:                "ali-app-id",
		Merchant:             "seller-2088",
		PlatformPublicKeyPEM: platformPublicPEM,
	})
	notify, err := provider.ParseNotify(req)
	if err != nil {
		t.Fatal(err)
	}
	if notify.Channel != ChannelAlipay || notify.OrderNo != "VIP1001" || notify.TransactionID != "2026070422000001" || notify.AmountCents != 6800 {
		t.Fatalf("unexpected notify: %#v", notify)
	}
	if notify.PayerAccount != "buyer-2088" {
		t.Fatalf("payer account = %q", notify.PayerAccount)
	}
}

func TestAlipayProviderQueryOrderReturnsPaidTrade(t *testing.T) {
	appKeyPEM := testRSAPrivateKeyPEM(t)
	platformKey, platformPublicPEM := testRSAPublicKeyPEM(t)
	paidAt := "2026-07-04 10:00:00"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("method") != alipayTradeQuery || r.Form.Get("app_id") != "ali-app-id" || r.Form.Get("sign") == "" {
			t.Fatalf("unexpected query form: %v", r.Form)
		}
		var biz map[string]string
		if err := json.Unmarshal([]byte(r.Form.Get("biz_content")), &biz); err != nil {
			t.Fatal(err)
		}
		if biz["out_trade_no"] != "VIP1001" {
			t.Fatalf("unexpected biz_content: %s", r.Form.Get("biz_content"))
		}
		response := json.RawMessage(`{"code":"10000","msg":"Success","app_id":"ali-app-id","trade_no":"2026070422000001","out_trade_no":"VIP1001","buyer_id":"BUYER-2088","buyer_logon_id":"buyer@example.com","seller_id":"seller-2088","trade_status":"TRADE_SUCCESS","total_amount":"68.00","send_pay_date":"` + paidAt + `"}`)
		_, _ = w.Write(signedAlipayQueryEnvelopeForTest(t, platformKey, response))
	}))
	defer server.Close()
	provider := NewAlipayProvider(ProviderConfig{
		AppID:                "ali-app-id",
		Merchant:             "seller-2088",
		PrivateKeyPEM:        appKeyPEM,
		PlatformPublicKeyPEM: platformPublicPEM,
		BaseURL:              server.URL,
		NotifyURL:            "https://api.example.com/api/v1/pay/alipay/notify",
	})

	result, err := provider.QueryOrder(context.Background(), QueryOrderRequest{OrderNo: "VIP1001"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Channel != ChannelAlipay || !result.Paid || result.OrderNo != "VIP1001" || result.TransactionID != "2026070422000001" || result.AmountCents != 6800 {
		t.Fatalf("unexpected query result: %#v", result)
	}
	if result.PayerAccount != "buyer-2088" {
		t.Fatalf("payer account = %q", result.PayerAccount)
	}
	if result.TradeStatus != "TRADE_SUCCESS" || result.PaidAt.IsZero() || result.RawBody == "" {
		t.Fatalf("unexpected query metadata: %#v", result)
	}
}

func TestAlipayProviderRefundPostsSignedRefundRequest(t *testing.T) {
	appKeyPEM := testRSAPrivateKeyPEM(t)
	platformKey, platformPublicPEM := testRSAPublicKeyPEM(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("method") != alipayTradeRefund || r.Form.Get("app_id") != "ali-app-id" || r.Form.Get("sign") == "" {
			t.Fatalf("unexpected refund form: %v", r.Form)
		}
		var biz map[string]string
		if err := json.Unmarshal([]byte(r.Form.Get("biz_content")), &biz); err != nil {
			t.Fatal(err)
		}
		if biz["out_trade_no"] != "VIP1001" || biz["out_request_no"] != "RFVIP1001" || biz["refund_amount"] != "68.00" || biz["refund_reason"] != "客服退款" {
			t.Fatalf("unexpected refund biz_content: %s", r.Form.Get("biz_content"))
		}
		response := json.RawMessage(`{"code":"10000","msg":"Success","app_id":"ali-app-id","trade_no":"2026070422000001","out_trade_no":"VIP1001","refund_fee":"68.00","gmt_refund_pay":"2026-07-05 12:00:00"}`)
		_, _ = w.Write(signedAlipayRefundEnvelopeForTest(t, platformKey, response))
	}))
	defer server.Close()
	provider := NewAlipayProvider(ProviderConfig{
		AppID:                "ali-app-id",
		PrivateKeyPEM:        appKeyPEM,
		PlatformPublicKeyPEM: platformPublicPEM,
		BaseURL:              server.URL,
	})
	provider.now = func() time.Time { return time.Date(2026, 7, 5, 12, 0, 0, 0, time.Local) }

	result, err := provider.Refund(context.Background(), RefundRequest{
		OrderNo:       "VIP1001",
		RefundNo:      "RFVIP1001",
		TransactionID: "2026070422000001",
		AmountCents:   6800,
		Reason:        "客服退款",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Channel != ChannelAlipay || result.OrderNo != "VIP1001" || result.RefundNo != "RFVIP1001" || result.RefundID != "2026070422000001" || result.RefundStatus != RefundStatusRefunded || result.AmountCents != 6800 || result.RefundedAt.IsZero() {
		t.Fatalf("unexpected refund result: %#v", result)
	}
}

func TestAlipayProviderQueryRefundReturnsRefundStatus(t *testing.T) {
	appKeyPEM := testRSAPrivateKeyPEM(t)
	platformKey, platformPublicPEM := testRSAPublicKeyPEM(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("method") != alipayTradeRefundQuery || r.Form.Get("app_id") != "ali-app-id" || r.Form.Get("sign") == "" {
			t.Fatalf("unexpected refund query form: %v", r.Form)
		}
		var biz map[string]string
		if err := json.Unmarshal([]byte(r.Form.Get("biz_content")), &biz); err != nil {
			t.Fatal(err)
		}
		if biz["out_trade_no"] != "VIP1001" || biz["out_request_no"] != "RFVIP1001" {
			t.Fatalf("unexpected refund query biz_content: %s", r.Form.Get("biz_content"))
		}
		response := json.RawMessage(`{"code":"10000","msg":"Success","trade_no":"2026070422000001","out_trade_no":"VIP1001","out_request_no":"RFVIP1001","refund_amount":"68.00","refund_status":"REFUND_SUCCESS","gmt_refund_pay":"2026-07-05 12:00:00"}`)
		_, _ = w.Write(signedAlipayRefundQueryEnvelopeForTest(t, platformKey, response))
	}))
	defer server.Close()
	provider := NewAlipayProvider(ProviderConfig{
		AppID:                "ali-app-id",
		PrivateKeyPEM:        appKeyPEM,
		PlatformPublicKeyPEM: platformPublicPEM,
		BaseURL:              server.URL,
	})
	provider.now = func() time.Time { return time.Date(2026, 7, 5, 12, 0, 0, 0, time.Local) }

	result, err := provider.QueryRefund(context.Background(), QueryRefundRequest{OrderNo: "VIP1001", RefundNo: "RFVIP1001"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Channel != ChannelAlipay || result.OrderNo != "VIP1001" || result.RefundNo != "RFVIP1001" || result.RefundStatus != RefundStatusRefunded || result.AmountCents != 6800 || result.RefundedAt.IsZero() {
		t.Fatalf("unexpected refund query result: %#v", result)
	}
}

func TestAlipayProviderQueryOrderReturnsPendingForUnpaidTrade(t *testing.T) {
	appKeyPEM := testRSAPrivateKeyPEM(t)
	platformKey, platformPublicPEM := testRSAPublicKeyPEM(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response := json.RawMessage(`{"code":"10000","msg":"Success","app_id":"ali-app-id","trade_no":"2026070422000002","out_trade_no":"VIP1002","seller_id":"seller-2088","trade_status":"WAIT_BUYER_PAY","total_amount":"68.00"}`)
		_, _ = w.Write(signedAlipayQueryEnvelopeForTest(t, platformKey, response))
	}))
	defer server.Close()
	provider := NewAlipayProvider(ProviderConfig{
		AppID:                "ali-app-id",
		Merchant:             "seller-2088",
		PrivateKeyPEM:        appKeyPEM,
		PlatformPublicKeyPEM: platformPublicPEM,
		BaseURL:              server.URL,
		NotifyURL:            "https://api.example.com/api/v1/pay/alipay/notify",
	})

	result, err := provider.QueryOrder(context.Background(), QueryOrderRequest{OrderNo: "VIP1002"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Paid || result.TradeStatus != "WAIT_BUYER_PAY" || result.AmountCents != 6800 {
		t.Fatalf("unexpected pending query result: %#v", result)
	}
}

func TestAlipayProviderQueryOrderReturnsNotPaidForBusinessError(t *testing.T) {
	appKeyPEM := testRSAPrivateKeyPEM(t)
	platformKey, platformPublicPEM := testRSAPublicKeyPEM(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response := json.RawMessage(`{"code":"40004","msg":"Business Failed","sub_code":"ACQ.TRADE_NOT_EXIST","sub_msg":"交易不存在"}`)
		_, _ = w.Write(signedAlipayQueryEnvelopeForTest(t, platformKey, response))
	}))
	defer server.Close()
	provider := NewAlipayProvider(ProviderConfig{
		AppID:                "ali-app-id",
		PrivateKeyPEM:        appKeyPEM,
		PlatformPublicKeyPEM: platformPublicPEM,
		BaseURL:              server.URL,
		NotifyURL:            "https://api.example.com/api/v1/pay/alipay/notify",
	})

	result, err := provider.QueryOrder(context.Background(), QueryOrderRequest{OrderNo: "VIP404"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Paid || result.OrderNo != "VIP404" || result.TradeStatus != "ACQ.TRADE_NOT_EXIST" {
		t.Fatalf("unexpected business error result: %#v", result)
	}
}

func TestAlipayProviderQueryOrderRejectsMismatchedSellerID(t *testing.T) {
	appKeyPEM := testRSAPrivateKeyPEM(t)
	platformKey, platformPublicPEM := testRSAPublicKeyPEM(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response := json.RawMessage(`{"code":"10000","msg":"Success","app_id":"ali-app-id","trade_no":"2026070422000001","out_trade_no":"VIP1001","seller_id":"other-seller","trade_status":"TRADE_SUCCESS","total_amount":"68.00"}`)
		_, _ = w.Write(signedAlipayQueryEnvelopeForTest(t, platformKey, response))
	}))
	defer server.Close()
	provider := NewAlipayProvider(ProviderConfig{
		AppID:                "ali-app-id",
		Merchant:             "seller-2088",
		PrivateKeyPEM:        appKeyPEM,
		PlatformPublicKeyPEM: platformPublicPEM,
		BaseURL:              server.URL,
		NotifyURL:            "https://api.example.com/api/v1/pay/alipay/notify",
	})

	if _, err := provider.QueryOrder(context.Background(), QueryOrderRequest{OrderNo: "VIP1001"}); err == nil {
		t.Fatal("expected mismatched seller_id to fail")
	}
}

func TestAlipayProviderQueryOrderRejectsUnsignedResponse(t *testing.T) {
	appKeyPEM := testRSAPrivateKeyPEM(t)
	_, platformPublicPEM := testRSAPublicKeyPEM(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"alipay_trade_query_response":{"code":"10000","out_trade_no":"VIP1001","trade_status":"TRADE_SUCCESS","total_amount":"68.00"}}`))
	}))
	defer server.Close()
	provider := NewAlipayProvider(ProviderConfig{
		AppID:                "ali-app-id",
		PrivateKeyPEM:        appKeyPEM,
		PlatformPublicKeyPEM: platformPublicPEM,
		BaseURL:              server.URL,
		NotifyURL:            "https://api.example.com/api/v1/pay/alipay/notify",
	})

	if _, err := provider.QueryOrder(context.Background(), QueryOrderRequest{OrderNo: "VIP1001"}); err == nil {
		t.Fatal("expected unsigned response to fail")
	}
}

func TestAlipayProviderRejectsMismatchedAppID(t *testing.T) {
	platformKey, platformPublicPEM := testRSAPublicKeyPEM(t)
	form := url.Values{}
	form.Set("app_id", "other-app-id")
	form.Set("seller_id", "seller-2088")
	form.Set("trade_no", "2026070422000001")
	form.Set("out_trade_no", "VIP1001")
	form.Set("trade_status", "TRADE_SUCCESS")
	form.Set("total_amount", "68.00")
	form.Set("sign_type", "RSA2")
	form.Set("sign", signAlipayFormForTest(t, platformKey, form))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/pay/alipay/notify", strings.NewReader(form.Encode()))
	provider := NewAlipayProvider(ProviderConfig{
		AppID:                "ali-app-id",
		Merchant:             "seller-2088",
		PlatformPublicKeyPEM: platformPublicPEM,
	})
	if _, err := provider.ParseNotify(req); err == nil {
		t.Fatal("expected mismatched app_id to fail")
	}
}

func TestAlipayProviderRejectsMismatchedSellerID(t *testing.T) {
	platformKey, platformPublicPEM := testRSAPublicKeyPEM(t)
	form := url.Values{}
	form.Set("app_id", "ali-app-id")
	form.Set("seller_id", "other-seller")
	form.Set("trade_no", "2026070422000001")
	form.Set("out_trade_no", "VIP1001")
	form.Set("trade_status", "TRADE_SUCCESS")
	form.Set("total_amount", "68.00")
	form.Set("sign_type", "RSA2")
	form.Set("sign", signAlipayFormForTest(t, platformKey, form))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/pay/alipay/notify", strings.NewReader(form.Encode()))
	provider := NewAlipayProvider(ProviderConfig{
		AppID:                "ali-app-id",
		Merchant:             "seller-2088",
		PlatformPublicKeyPEM: platformPublicPEM,
	})
	if _, err := provider.ParseNotify(req); err == nil {
		t.Fatal("expected mismatched seller_id to fail")
	}
}

func TestAlipayProviderRejectsInvalidSignature(t *testing.T) {
	_, platformPublicPEM := testRSAPublicKeyPEM(t)
	form := url.Values{}
	form.Set("trade_no", "2026070422000001")
	form.Set("out_trade_no", "VIP1001")
	form.Set("trade_status", "TRADE_SUCCESS")
	form.Set("total_amount", "68.00")
	form.Set("sign_type", "RSA2")
	form.Set("sign", base64.StdEncoding.EncodeToString([]byte("bad-signature")))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/pay/alipay/notify", strings.NewReader(form.Encode()))
	provider := NewAlipayProvider(ProviderConfig{PlatformPublicKeyPEM: platformPublicPEM})
	if _, err := provider.ParseNotify(req); err == nil {
		t.Fatal("expected invalid signature error")
	}
}

func TestAlipayAmountToCents(t *testing.T) {
	tests := map[string]int64{
		"0.01":   1,
		"1":      100,
		"68.00":  6800,
		"68.5":   6850,
		"100.99": 10099,
	}
	for input, expected := range tests {
		got, err := alipayAmountToCents(input)
		if err != nil {
			t.Fatalf("alipayAmountToCents(%q) error = %v", input, err)
		}
		if got != expected {
			t.Fatalf("alipayAmountToCents(%q) = %d, expected %d", input, got, expected)
		}
	}
}

func signAlipayFormForTest(t *testing.T, key *rsa.PrivateKey, form url.Values) string {
	t.Helper()
	message := alipayCanonicalPayload(form)
	sum := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(signature)
}

func signedAlipayQueryEnvelopeForTest(t *testing.T, key *rsa.PrivateKey, response json.RawMessage) []byte {
	t.Helper()
	sum := sha256.Sum256(response)
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{
		"alipay_trade_query_response": response,
		"sign":                        base64.StdEncoding.EncodeToString(signature),
	})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func signedAlipayRefundEnvelopeForTest(t *testing.T, key *rsa.PrivateKey, response json.RawMessage) []byte {
	t.Helper()
	sum := sha256.Sum256(response)
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{
		"alipay_trade_refund_response": response,
		"sign":                         base64.StdEncoding.EncodeToString(signature),
	})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func signedAlipayRefundQueryEnvelopeForTest(t *testing.T, key *rsa.PrivateKey, response json.RawMessage) []byte {
	t.Helper()
	sum := sha256.Sum256(response)
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{
		"alipay_trade_fastpay_refund_query_response": response,
		"sign": base64.StdEncoding.EncodeToString(signature),
	})
	if err != nil {
		t.Fatal(err)
	}
	return body
}
