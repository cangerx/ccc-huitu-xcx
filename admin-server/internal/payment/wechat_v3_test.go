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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWechatV3ProviderPrepayReturnsJSAPIParams(t *testing.T) {
	keyPEM := testRSAPrivateKeyPEM(t)
	var gotAuth string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != wechatV3JSAPIPath {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"prepay_id": "wx_pre_1001"})
	}))
	defer server.Close()

	provider := NewWechatV3Provider(ProviderConfig{
		AppID:               "wx-app-id",
		MchID:               "mch-id",
		NotifyURL:           "https://api.example.com/api/v1/pay/wechat/notify",
		CertificateSerialNo: "serial-no",
		PrivateKeyPEM:       keyPEM,
		APIv3Key:            "12345678901234567890123456789012",
		BaseURL:             server.URL,
	})
	params, err := provider.Prepay(context.Background(), PrepayRequest{
		OrderNo:     "VIP1001",
		AmountCents: 6800,
		Description: "连续包季",
		UserID:      1,
		OpenID:      "openid-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotAuth, "WECHATPAY2-SHA256-RSA2048 ") {
		t.Fatalf("unexpected Authorization: %s", gotAuth)
	}
	if gotBody["appid"] != "wx-app-id" || gotBody["mchid"] != "mch-id" || gotBody["out_trade_no"] != "VIP1001" {
		t.Fatalf("unexpected request body: %#v", gotBody)
	}
	if params["provider"] != ChannelWechat || params["package"] != "prepay_id=wx_pre_1001" || params["signType"] != "RSA" {
		t.Fatalf("unexpected pay params: %#v", params)
	}
	if params["paySign"] == "" || params["nonceStr"] == "" || params["timeStamp"] == "" {
		t.Fatalf("missing jsapi signed params: %#v", params)
	}
}

func TestWechatV3ProviderParseNotifyDecryptsResource(t *testing.T) {
	apiV3Key := "12345678901234567890123456789012"
	platformKey, platformPublicPEM := testRSAPublicKeyPEM(t)
	resource := encryptWechatResourceForTest(t, apiV3Key, []byte(`{
		"appid":"wx-app-id",
		"mchid":"mch-id",
		"transaction_id":"4200000000000001",
		"out_trade_no":"VIP1001",
		"trade_state":"SUCCESS",
		"success_time":"2026-07-04T10:00:00+08:00",
		"amount":{"total":6800},
		"payer":{"openid":"OPENID-PAYER-1"}
	}`))
	body, _ := json.Marshal(map[string]any{
		"id":            "notify-1",
		"event_type":    "TRANSACTION.SUCCESS",
		"resource_type": "encrypt-resource",
		"resource":      resource,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pay/wechat/notify", bytes.NewReader(body))
	timestamp := currentTestTimestamp()
	nonce := "nonce-1"
	req.Header.Set("Wechatpay-Timestamp", timestamp)
	req.Header.Set("Wechatpay-Nonce", nonce)
	req.Header.Set("Wechatpay-Serial", "platform-serial")
	req.Header.Set("Wechatpay-Signature", signWechatNotifyForTest(t, platformKey, timestamp, nonce, string(body)))

	provider := NewWechatV3Provider(ProviderConfig{
		AppID:                "wx-app-id",
		MchID:                "mch-id",
		APIv3Key:             apiV3Key,
		PlatformSerialNo:     "platform-serial",
		PlatformPublicKeyPEM: platformPublicPEM,
	})
	notify, err := provider.ParseNotify(req)
	if err != nil {
		t.Fatal(err)
	}
	if notify.OrderNo != "VIP1001" || notify.TransactionID != "4200000000000001" || notify.AmountCents != 6800 {
		t.Fatalf("unexpected notify: %#v", notify)
	}
	if notify.PayerAccount != "openid-payer-1" {
		t.Fatalf("payer account = %q", notify.PayerAccount)
	}
}

func TestWechatV3ProviderQueryOrderReturnsPaidTransaction(t *testing.T) {
	keyPEM := testRSAPrivateKeyPEM(t)
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v3/pay/transactions/out-trade-no/VIP1001" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("mchid") != "mch-id" {
			t.Fatalf("unexpected mchid query: %s", r.URL.RawQuery)
		}
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"appid":          "wx-app-id",
			"mchid":          "mch-id",
			"transaction_id": "4200000000000001",
			"out_trade_no":   "VIP1001",
			"trade_state":    "SUCCESS",
			"success_time":   "2026-07-04T10:00:00+08:00",
			"amount":         map[string]any{"total": 6800},
			"payer":          map[string]any{"openid": "OPENID-PAYER-1"},
		})
	}))
	defer server.Close()

	provider := NewWechatV3Provider(ProviderConfig{
		AppID:               "wx-app-id",
		MchID:               "mch-id",
		CertificateSerialNo: "serial-no",
		PrivateKeyPEM:       keyPEM,
		APIv3Key:            "12345678901234567890123456789012",
		BaseURL:             server.URL,
	})
	result, err := provider.QueryOrder(context.Background(), QueryOrderRequest{OrderNo: "VIP1001"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotAuth, "WECHATPAY2-SHA256-RSA2048 ") {
		t.Fatalf("unexpected Authorization: %s", gotAuth)
	}
	if !result.Paid || result.OrderNo != "VIP1001" || result.TransactionID != "4200000000000001" || result.AmountCents != 6800 {
		t.Fatalf("unexpected query result: %+v", result)
	}
	if result.PayerAccount != "openid-payer-1" {
		t.Fatalf("payer account = %q", result.PayerAccount)
	}
}

func TestWechatV3ProviderRefundPostsDomesticRefundRequest(t *testing.T) {
	keyPEM := testRSAPrivateKeyPEM(t)
	var gotAuth string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != wechatV3RefundPath {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"refund_id":     "wx-refund-1",
			"out_refund_no": "RFVIP1001",
			"out_trade_no":  "VIP1001",
			"status":        "SUCCESS",
			"success_time":  "2026-07-05T12:00:00+08:00",
			"amount": map[string]any{
				"refund": 6800,
				"total":  6800,
			},
		})
	}))
	defer server.Close()

	provider := NewWechatV3Provider(ProviderConfig{
		AppID:               "wx-app-id",
		MchID:               "mch-id",
		CertificateSerialNo: "serial-no",
		PrivateKeyPEM:       keyPEM,
		APIv3Key:            "12345678901234567890123456789012",
		BaseURL:             server.URL,
	})
	result, err := provider.Refund(context.Background(), RefundRequest{
		OrderNo:     "VIP1001",
		RefundNo:    "RFVIP1001",
		AmountCents: 6800,
		TotalCents:  6800,
		Reason:      "客服退款",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotAuth, "WECHATPAY2-SHA256-RSA2048 ") {
		t.Fatalf("unexpected Authorization: %s", gotAuth)
	}
	if gotBody["out_trade_no"] != "VIP1001" || gotBody["out_refund_no"] != "RFVIP1001" || gotBody["reason"] != "客服退款" {
		t.Fatalf("unexpected refund body: %#v", gotBody)
	}
	amount, ok := gotBody["amount"].(map[string]any)
	if !ok || int64(amount["refund"].(float64)) != 6800 || int64(amount["total"].(float64)) != 6800 {
		t.Fatalf("unexpected refund amount body: %#v", gotBody)
	}
	if result.Channel != ChannelWechat || result.RefundStatus != RefundStatusRefunded || result.RefundID != "wx-refund-1" || result.AmountCents != 6800 || result.RefundedAt.IsZero() {
		t.Fatalf("unexpected refund result: %#v", result)
	}
}

func TestWechatV3ProviderQueryRefundReturnsRefundStatus(t *testing.T) {
	keyPEM := testRSAPrivateKeyPEM(t)
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v3/refund/domestic/refunds/RFVIP1001" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"refund_id":     "wx-refund-1",
			"out_refund_no": "RFVIP1001",
			"out_trade_no":  "VIP1001",
			"status":        "PROCESSING",
			"amount": map[string]any{
				"refund": 6800,
				"total":  6800,
			},
		})
	}))
	defer server.Close()

	provider := NewWechatV3Provider(ProviderConfig{
		AppID:               "wx-app-id",
		MchID:               "mch-id",
		CertificateSerialNo: "serial-no",
		PrivateKeyPEM:       keyPEM,
		APIv3Key:            "12345678901234567890123456789012",
		BaseURL:             server.URL,
	})
	result, err := provider.QueryRefund(context.Background(), QueryRefundRequest{OrderNo: "VIP1001", RefundNo: "RFVIP1001"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotAuth, "WECHATPAY2-SHA256-RSA2048 ") {
		t.Fatalf("unexpected Authorization: %s", gotAuth)
	}
	if result.Channel != ChannelWechat || result.OrderNo != "VIP1001" || result.RefundNo != "RFVIP1001" || result.RefundStatus != RefundStatusPending || result.AmountCents != 6800 {
		t.Fatalf("unexpected refund query result: %#v", result)
	}
}

func TestWechatV3ProviderRejectsMismatchedNotifyIdentity(t *testing.T) {
	apiV3Key := "12345678901234567890123456789012"
	platformKey, platformPublicPEM := testRSAPublicKeyPEM(t)
	resource := encryptWechatResourceForTest(t, apiV3Key, []byte(`{
		"appid":"other-app-id",
		"mchid":"mch-id",
		"transaction_id":"4200000000000001",
		"out_trade_no":"VIP1001",
		"trade_state":"SUCCESS",
		"success_time":"2026-07-04T10:00:00+08:00",
		"amount":{"total":6800}
	}`))
	body, _ := json.Marshal(map[string]any{
		"id":            "notify-1",
		"event_type":    "TRANSACTION.SUCCESS",
		"resource_type": "encrypt-resource",
		"resource":      resource,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pay/wechat/notify", bytes.NewReader(body))
	timestamp := currentTestTimestamp()
	nonce := "nonce-1"
	req.Header.Set("Wechatpay-Timestamp", timestamp)
	req.Header.Set("Wechatpay-Nonce", nonce)
	req.Header.Set("Wechatpay-Serial", "platform-serial")
	req.Header.Set("Wechatpay-Signature", signWechatNotifyForTest(t, platformKey, timestamp, nonce, string(body)))

	provider := NewWechatV3Provider(ProviderConfig{
		AppID:                "wx-app-id",
		MchID:                "mch-id",
		APIv3Key:             apiV3Key,
		PlatformSerialNo:     "platform-serial",
		PlatformPublicKeyPEM: platformPublicPEM,
	})
	if _, err := provider.ParseNotify(req); err == nil {
		t.Fatal("expected mismatched appid to fail")
	}
}

func TestWechatV3ProviderDownloadPlatformCertificates(t *testing.T) {
	apiV3Key := "12345678901234567890123456789012"
	keyPEM := testRSAPrivateKeyPEM(t)
	certPEM := `-----BEGIN CERTIFICATE-----
MIID
-----END CERTIFICATE-----`
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != wechatV3CertPath {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{
					"serial_no":           "platform-serial",
					"effective_time":      "2026-07-01T00:00:00+08:00",
					"expire_time":         "2026-12-31T23:59:59+08:00",
					"encrypt_certificate": encryptWechatResourceForTest(t, apiV3Key, []byte(certPEM)),
				},
			},
		})
	}))
	defer server.Close()

	provider := NewWechatV3Provider(ProviderConfig{
		AppID:               "wx-app-id",
		MchID:               "mch-id",
		CertificateSerialNo: "merchant-serial",
		PrivateKeyPEM:       keyPEM,
		APIv3Key:            apiV3Key,
		BaseURL:             server.URL,
	})
	certs, err := provider.DownloadPlatformCertificates(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotAuth, "WECHATPAY2-SHA256-RSA2048 ") {
		t.Fatalf("unexpected Authorization: %s", gotAuth)
	}
	if len(certs) != 1 || certs[0].SerialNo != "platform-serial" || certs[0].Certificate != certPEM {
		t.Fatalf("unexpected certs: %#v", certs)
	}
	if certs[0].ExpireAt.IsZero() || certs[0].EffectiveAt.IsZero() {
		t.Fatalf("expected certificate times to be parsed: %#v", certs[0])
	}
}

func testRSAPrivateKeyPEM(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: raw}))
}

func testRSAPublicKeyPEM(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return key, string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: raw}))
}

func signWechatNotifyForTest(t *testing.T, key *rsa.PrivateKey, timestamp, nonce, body string) string {
	t.Helper()
	message := timestamp + "\n" + nonce + "\n" + body + "\n"
	sum := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(signature)
}

func encryptWechatResourceForTest(t *testing.T, apiV3Key string, plain []byte) wechatEncryptedPayload {
	t.Helper()
	block, err := aes.NewCipher([]byte(apiV3Key))
	if err != nil {
		t.Fatal(err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	nonce := "testnonce123"
	ad := "transaction"
	ciphertext := aead.Seal(nil, []byte(nonce), plain, []byte(ad))
	return wechatEncryptedPayload{
		Algorithm:      "AEAD_AES_256_GCM",
		Ciphertext:     base64.StdEncoding.EncodeToString(ciphertext),
		AssociatedData: ad,
		Nonce:          nonce,
		OriginalType:   "transaction",
	}
}

func TestWechatV3ProviderRejectsStaleNotifyTimestamp(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pay/wechat/notify", strings.NewReader(`{}`))
	req.Header.Set("Wechatpay-Timestamp", "1000")
	req.Header.Set("Wechatpay-Nonce", "nonce-1")
	req.Header.Set("Wechatpay-Signature", "signature-placeholder")
	provider := NewWechatV3Provider(ProviderConfig{APIv3Key: strings.Repeat("1", 32), NotifyToleranceSeconds: 300})
	if _, err := provider.ParseNotify(req); err == nil {
		t.Fatal("expected stale timestamp to fail")
	}
}

func TestWechatV3ProviderRejectsNotifyWithoutPlatformKey(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pay/wechat/notify", strings.NewReader(`{}`))
	req.Header.Set("Wechatpay-Timestamp", currentTestTimestamp())
	req.Header.Set("Wechatpay-Nonce", "nonce-1")
	req.Header.Set("Wechatpay-Signature", "signature-placeholder")
	provider := NewWechatV3Provider(ProviderConfig{APIv3Key: strings.Repeat("1", 32)})
	if _, err := provider.ParseNotify(req); err == nil {
		t.Fatal("expected missing platform key to fail")
	}
}

func TestWechatV3ProviderRequiresOpenID(t *testing.T) {
	keyPEM := testRSAPrivateKeyPEM(t)
	provider := NewWechatV3Provider(ProviderConfig{
		AppID:               "wx-app-id",
		MchID:               "mch-id",
		NotifyURL:           "https://api.example.com/api/v1/pay/wechat/notify",
		CertificateSerialNo: "serial-no",
		PrivateKeyPEM:       keyPEM,
		APIv3Key:            strings.Repeat("1", 32),
		BaseURL:             "https://example.com",
	})
	_, err := provider.Prepay(context.Background(), PrepayRequest{OrderNo: "VIP1001", AmountCents: 1, Description: "test"})
	if err == nil || !strings.Contains(err.Error(), "openid") {
		t.Fatalf("expected missing openid error, got %v", err)
	}
}
