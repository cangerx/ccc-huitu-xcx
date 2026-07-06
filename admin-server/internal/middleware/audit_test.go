package middleware

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMaskAuditBodyMasksNestedSensitiveFields(t *testing.T) {
	body := `{
		"password":"p1",
		"profile":{"refresh_token":"r1","nested":{"privateKey":"k1"}},
		"providers":[{"apiKey":"a1","config":{"secret":"s1"}}],
		"payment":{"apiV3Key":"v3","privateKeyPem":"merchant-key","platformPublicKeyPem":"platform-key","platformCertPem":"cert"},
		"storage":{"accessKey":"ak","secretKey":"sk"},
		"configJson":"{\"apiKey\":\"json-key\",\"privateKeyPem\":\"json-private-key\",\"items\":[{\"token\":\"json-token\"}],\"safe\":\"kept\"}",
		"safe":"visible"
	}`
	masked := maskAuditBody(body)

	var payload map[string]any
	if err := json.Unmarshal([]byte(masked), &payload); err != nil {
		t.Fatalf("masked body is not json: %v", err)
	}
	if payload["password"] != "***" {
		t.Fatalf("password not masked: %v", payload["password"])
	}
	if payload["safe"] != "visible" {
		t.Fatalf("safe field changed: %v", payload["safe"])
	}
	profile := payload["profile"].(map[string]any)
	if profile["refresh_token"] != "***" {
		t.Fatalf("refresh_token not masked: %v", profile["refresh_token"])
	}
	nested := profile["nested"].(map[string]any)
	if nested["privateKey"] != "***" {
		t.Fatalf("privateKey not masked: %v", nested["privateKey"])
	}
	providers := payload["providers"].([]any)
	firstProvider := providers[0].(map[string]any)
	if firstProvider["apiKey"] != "***" {
		t.Fatalf("apiKey not masked: %v", firstProvider["apiKey"])
	}
	config := firstProvider["config"].(map[string]any)
	if config["secret"] != "***" {
		t.Fatalf("secret not masked: %v", config["secret"])
	}
	payment := payload["payment"].(map[string]any)
	for _, key := range []string{"apiV3Key", "privateKeyPem", "platformPublicKeyPem", "platformCertPem"} {
		if payment[key] != "***" {
			t.Fatalf("%s not masked: %v", key, payment[key])
		}
	}
	storage := payload["storage"].(map[string]any)
	if storage["accessKey"] != "***" || storage["secretKey"] != "***" {
		t.Fatalf("storage credentials not masked: %v", storage)
	}
	var configJSON map[string]any
	if err := json.Unmarshal([]byte(payload["configJson"].(string)), &configJSON); err != nil {
		t.Fatalf("configJson is not masked json string: %v", err)
	}
	if configJSON["apiKey"] != "***" {
		t.Fatalf("configJson apiKey not masked: %v", configJSON["apiKey"])
	}
	if configJSON["privateKeyPem"] != "***" {
		t.Fatalf("configJson privateKeyPem not masked: %v", configJSON["privateKeyPem"])
	}
	items := configJSON["items"].([]any)
	item := items[0].(map[string]any)
	if item["token"] != "***" {
		t.Fatalf("configJson token not masked: %v", item["token"])
	}
	if configJSON["safe"] != "kept" {
		t.Fatalf("configJson safe field changed: %v", configJSON["safe"])
	}
}

func TestReadAuditBodyOmitsMultipartFormData(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/admin/content/media/upload", nil)
	c.Request.Header.Set("Content-Type", "multipart/form-data; boundary=abc")

	if got := readAuditBody(c); got != "[multipart/form-data omitted]" {
		t.Fatalf("unexpected audit body: %q", got)
	}
}
