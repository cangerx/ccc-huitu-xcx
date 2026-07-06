package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/payment"
	"ai-xcx-admin/internal/service"
)

func TestAdminSettingMiniappProbeReportsProductionIssues(t *testing.T) {
	router := adminSettingTestRouter(t)
	req := httptest.NewRequest(http.MethodPost, "/miniappConfig/test", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	items := responseStringSlice(t, out.Data["items"])
	for _, want := range []string{
		"未配置 AppID",
		"未配置 AppSecret",
		"code2session URL必须是HTTPS公网地址",
		"Mock 登录已开启",
		"request 合法域名必须是HTTPS公网地址",
		"socket 合法域名必须使用 WSS 地址",
	} {
		if !containsText(items, want) {
			t.Fatalf("expected item containing %q, got %#v", want, items)
		}
	}
	if out.Data["ok"] != false {
		t.Fatalf("expected probe ok=false, got %#v", out.Data["ok"])
	}
}

func TestAdminSettingMiniappProbeReportsMissingSubscribeTemplate(t *testing.T) {
	router, setting := adminSettingRouterWithDB(t, config.Config{
		WechatMiniApp: config.WechatMiniAppConfig{
			AppID:           "wx123456789",
			Secret:          "wechat-secret",
			Code2SessionURL: "https://api.weixin.qq.com/sns/jscode2session",
		},
	})
	if err := setting.Save(service.SettingGroupMiniapp, MiniappConfigPayload{
		AppID:                  "wx123456789",
		HasAppSecret:           true,
		Code2SessionURL:        "https://api.weixin.qq.com/sns/jscode2session",
		AllowMockLogin:         false,
		HTTPTimeoutSeconds:     5,
		Code2SessionMaxRetries: 1,
		RequestDomains:         "https://api.ai-xcx.localprod.com",
		UploadDomains:          "https://upload.ai-xcx.localprod.com",
		DownloadDomains:        "https://cdn.ai-xcx.localprod.com",
		SocketDomains:          "wss://socket.ai-xcx.localprod.com",
		EnableSubscribeMessage: true,
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/miniappConfig/test", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	items := responseStringSlice(t, out.Data["items"])
	if !containsText(items, "已开启订阅消息但未配置反馈回复模板ID") {
		t.Fatalf("expected missing template warning, got %#v", items)
	}
	if out.Data["ok"] != false {
		t.Fatalf("expected probe ok=false, got %#v", out.Data["ok"])
	}
}

func TestAdminSettingPaymentProbeReportsWechatV3Issues(t *testing.T) {
	items := validatePaymentProviderPayload("微信支付", PaymentProviderPayload{
		Enabled:                true,
		Protocol:               "wechat_v3",
		AppID:                  "wx123456789",
		NotifyURL:              "http://127.0.0.1/pay/wechat",
		AllowUnsignedDevNotify: true,
		NotifyToleranceSeconds: 0,
	})

	for _, want := range []string{
		"微信支付回调地址必须是HTTPS公网地址",
		"微信支付回调容忍秒数必须大于 0",
		"微信支付未配置 MchID 或商户名称",
		"微信支付未配置商户证书序列号",
		"微信支付未配置 API v3 Key",
		"微信支付未配置商户私钥",
		"微信支付未配置平台证书或平台公钥",
		"微信支付开发回调免签已开启",
	} {
		if !containsText(items, want) {
			t.Fatalf("expected item containing %q, got %#v", want, items)
		}
	}
}

func TestAdminSettingPaymentProbeAcceptsConfiguredSignedJSON(t *testing.T) {
	items := validatePaymentProviderPayload("微信支付", PaymentProviderPayload{
		Enabled:                true,
		Protocol:               "signed_json",
		AppID:                  "wx123456789",
		NotifyURL:              "https://api.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
		NotifyToleranceSeconds: 300,
		HasSecret:              true,
	})

	if len(items) != 0 {
		t.Fatalf("expected signed_json provider to pass probe, got %#v", items)
	}
}

func TestAdminSettingPaymentConfigResponseMasksSecrets(t *testing.T) {
	router, setting := adminSettingRouterWithDB(t, config.Config{})
	if err := setting.Save(service.SettingGroupPayment, PaymentConfigPayload{
		DefaultChannel: payment.ChannelWechat,
		Wechat: PaymentProviderPayload{
			Enabled:                true,
			Protocol:               "wechat_v3",
			AppID:                  "wx123456789",
			MchID:                  "1900000001",
			Secret:                 "signed-json-secret",
			NotifyURL:              "https://api.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
			CertificateSerialNo:    "cert-serial",
			PrivateKeyPEM:          "merchant-private-key-material",
			APIv3Key:               "12345678901234567890123456789012",
			PlatformPublicKeyPEM:   "platform-public-key-material",
			NotifyToleranceSeconds: 300,
		},
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/paymentConfig", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	raw, err := json.Marshal(out.Data)
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	for _, leaked := range []string{
		"signed-json-secret",
		"merchant-private-key-material",
		"12345678901234567890123456789012",
		"platform-public-key-material",
	} {
		if strings.Contains(body, leaked) {
			t.Fatalf("response leaked secret %q: %s", leaked, body)
		}
	}
	for _, want := range []string{"\"hasSecret\":true", "\"hasPrivateKeyPem\":true", "\"hasApiV3Key\":true", "\"hasPlatformPublicKeyPem\":true"} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected response containing %s, got %s", want, body)
		}
	}
}

func TestAdminSettingAuditMasksSensitivePaymentFields(t *testing.T) {
	_, setting, db := adminSettingRouterDBAndService(t, config.Config{})
	if err := setting.Save(service.SettingGroupPayment, PaymentConfigPayload{
		DefaultChannel: payment.ChannelWechat,
		Wechat: PaymentProviderPayload{
			Secret:               "signed-json-secret",
			PrivateKeyPEM:        "merchant-private-key-material",
			APIv3Key:             "12345678901234567890123456789012",
			PlatformPublicKeyPEM: "platform-public-key-material",
		},
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}

	var audit model.SystemSettingAudit
	if err := db.Last(&audit).Error; err != nil {
		t.Fatal(err)
	}
	for _, leaked := range []string{
		"signed-json-secret",
		"merchant-private-key-material",
		"12345678901234567890123456789012",
		"platform-public-key-material",
	} {
		if strings.Contains(audit.NewValueMasked, leaked) {
			t.Fatalf("audit leaked secret %q: %s", leaked, audit.NewValueMasked)
		}
	}
	if !strings.Contains(audit.NewValueMasked, `"secret":"***"`) ||
		!strings.Contains(audit.NewValueMasked, `"privateKeyPem":"***"`) ||
		!strings.Contains(audit.NewValueMasked, `"apiV3Key":"***"`) ||
		!strings.Contains(audit.NewValueMasked, `"platformPublicKeyPem":"***"`) {
		t.Fatalf("audit did not mask expected fields: %s", audit.NewValueMasked)
	}
}

func TestAdminSettingSystemSettingResponseMasksContentSafetySecret(t *testing.T) {
	router, setting := adminSettingRouterWithDB(t, config.Config{})
	if err := setting.Save(service.SettingGroupSystem, SystemSettingPayload{
		ContentSafetyEnabled:   true,
		ContentSafetyProvider:  "http",
		ContentSafetyEndpoint:  "https://moderation.ai-xcx.localprod.com/check",
		ContentSafetySecret:    "content-safety-token",
		ContentSafetyTimeoutMS: service.DefaultContentSafetyTimeoutMS,
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/systemSetting", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	raw, err := json.Marshal(out.Data)
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if strings.Contains(body, "content-safety-token") {
		t.Fatalf("response leaked content safety secret: %s", body)
	}
	if !strings.Contains(body, `"hasContentSafetySecret":true`) ||
		!strings.Contains(body, `"contentSafetySecretMasked"`) {
		t.Fatalf("expected masked content safety secret flags, got %s", body)
	}
}

func TestAdminSettingSystemSettingResponseMasksStorageSecrets(t *testing.T) {
	router, setting := adminSettingRouterWithDB(t, config.Config{})
	if err := setting.Save(service.SettingGroupSystem, SystemSettingPayload{
		StorageDriver:         "oss",
		StorageEndpoint:       "https://oss-cn-hangzhou.aliyuncs.com",
		StorageBucket:         "media",
		StorageRegion:         "cn-hangzhou",
		StorageAccessKey:      "storage-access-key",
		StorageSecretKey:      "storage-secret-key",
		StoragePublicURL:      "https://cdn.ai-xcx.localprod.com/media",
		MaxImageSizeMB:        10,
		MaxVideoSizeMB:        100,
		ContentSafetyProvider: "local",
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/systemSetting", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	raw, err := json.Marshal(out.Data)
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	for _, leaked := range []string{"storage-access-key", "storage-secret-key"} {
		if strings.Contains(body, leaked) {
			t.Fatalf("response leaked storage secret %q: %s", leaked, body)
		}
	}
	if !strings.Contains(body, `"hasStorageAccessKey":true`) ||
		!strings.Contains(body, `"hasStorageSecretKey":true`) {
		t.Fatalf("expected masked storage secret flags, got %s", body)
	}
}

func TestAdminSettingStorageConfigResponseMasksSecrets(t *testing.T) {
	router, setting := adminSettingRouterWithDB(t, config.Config{})
	if err := setting.Save(service.SettingGroupSystem, SystemSettingPayload{
		StorageDriver:                 "oss",
		StorageEndpoint:               "https://oss-cn-hangzhou.aliyuncs.com",
		StorageBucket:                 "media",
		StorageRegion:                 "cn-hangzhou",
		StorageAccessKey:              "storage-access-key",
		StorageSecretKey:              "storage-secret-key",
		StoragePublicURL:              "https://cdn.ai-xcx.localprod.com/media",
		StoragePresignExpiresSeconds:  900,
		StorageLifecycleEnabled:       true,
		StorageLifecycleRetentionDays: 30,
		MaxImageSizeMB:                10,
		MaxVideoSizeMB:                100,
		ContentSafetyProvider:         "local",
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/storageConfig", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	raw, err := json.Marshal(out.Data)
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	for _, leaked := range []string{"storage-access-key", "storage-secret-key"} {
		if strings.Contains(body, leaked) {
			t.Fatalf("response leaked storage secret %q: %s", leaked, body)
		}
	}
	if !strings.Contains(body, `"hasStorageAccessKey":true`) ||
		!strings.Contains(body, `"hasStorageSecretKey":true`) {
		t.Fatalf("expected masked storage secret flags, got %s", body)
	}
}

func TestAdminSettingSaveSystemSettingKeepsExistingContentSafetySecret(t *testing.T) {
	router, setting, db := adminSettingRouterDBAndService(t, config.Config{})
	if err := setting.Save(service.SettingGroupSystem, SystemSettingPayload{
		ContentSafetyEnabled:   true,
		ContentSafetyProvider:  "http",
		ContentSafetyEndpoint:  "https://moderation.ai-xcx.localprod.com/check",
		ContentSafetySecret:    "content-safety-token",
		ContentSafetyTimeoutMS: service.DefaultContentSafetyTimeoutMS,
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}
	body := strings.NewReader(`{
		"appTitle":"AI XCX 管理后台",
		"footerText":"AI XCX Admin",
		"defaultLanguage":"zh-cn",
		"passwordMinLength":8,
		"passwordRequireLetter":true,
		"passwordRequireNumber":true,
		"loginFailureLimit":5,
		"loginLockMinutes":15,
		"auditRetentionDays":180,
		"auditMaskSensitiveFields":true,
		"contentSafetyEnabled":true,
		"contentSafetyProvider":"http",
		"contentSafetyEndpoint":"https://moderation.ai-xcx.localprod.com/check",
		"contentSafetySecret":"",
		"hasContentSafetySecret":true,
		"contentSafetySecretMasked":"cont****oken",
		"contentSafetyTimeoutMs":3000,
		"contentSafetyWords":["blocked"],
		"storageDriver":"local",
		"storagePublicUrl":"",
		"storageLifecycleEnabled":false,
		"storageLifecycleRetentionDays":30,
		"maxImageSizeMb":10,
		"maxVideoSizeMb":100,
		"allowedOrigins":[],
		"trustedProxies":[],
		"jwtExpireHour":24,
		"productionCheckStatus":"warn"
	}`)
	req := httptest.NewRequest(http.MethodPut, "/systemSetting", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	var saved model.SystemSetting
	if err := db.Where("group_key = ?", service.SettingGroupSystem).Last(&saved).Error; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(saved.ValueJSON, `"contentSafetySecret":"content-safety-token"`) {
		t.Fatalf("secret should be retained, got %s", saved.ValueJSON)
	}
	if !strings.Contains(saved.ValueJSON, `"storageLifecycleRetentionDays":30`) {
		t.Fatalf("storage lifecycle retention should be saved, got %s", saved.ValueJSON)
	}
}

func TestAdminSettingSaveSystemSettingKeepsExistingStorageSecrets(t *testing.T) {
	router, setting, db := adminSettingRouterDBAndService(t, config.Config{})
	if err := setting.Save(service.SettingGroupSystem, SystemSettingPayload{
		StorageDriver:        "oss",
		StorageEndpoint:      "https://oss-cn-hangzhou.aliyuncs.com",
		StorageBucket:        "media",
		StorageRegion:        "cn-hangzhou",
		StorageAccessKey:     "storage-access-key",
		StorageSecretKey:     "storage-secret-key",
		StoragePublicURL:     "https://cdn.ai-xcx.localprod.com/media",
		MaxImageSizeMB:       10,
		MaxVideoSizeMB:       100,
		ContentSafetyEnabled: true,
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}
	body := strings.NewReader(`{
		"contentSafetyEnabled":true,
		"contentSafetyProvider":"local",
		"storageDriver":"oss",
		"storageEndpoint":"https://oss-cn-hangzhou.aliyuncs.com",
		"storageBucket":"media",
		"storageRegion":"cn-hangzhou",
		"storageAccessKey":"",
		"hasStorageAccessKey":true,
		"storageAccessKeyMasked":"stor****-key",
		"storageSecretKey":"",
		"hasStorageSecretKey":true,
		"storageSecretKeyMasked":"stor****-key",
		"storagePublicUrl":"https://cdn.ai-xcx.localprod.com/media",
		"storageForcePathStyle":false,
		"storagePresignExpiresSeconds":900,
		"storageLifecycleEnabled":true,
		"storageLifecycleRetentionDays":30,
		"maxImageSizeMb":10,
		"maxVideoSizeMb":100,
		"allowedOrigins":[],
		"trustedProxies":[],
		"jwtExpireHour":24
	}`)
	req := httptest.NewRequest(http.MethodPut, "/systemSetting", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	var saved model.SystemSetting
	if err := db.Where("group_key = ?", service.SettingGroupSystem).Last(&saved).Error; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(saved.ValueJSON, `"storageAccessKey":"storage-access-key"`) ||
		!strings.Contains(saved.ValueJSON, `"storageSecretKey":"storage-secret-key"`) {
		t.Fatalf("storage secrets should be retained, got %s", saved.ValueJSON)
	}
	var audit model.SystemSettingAudit
	if err := db.Last(&audit).Error; err != nil {
		t.Fatal(err)
	}
	if strings.Contains(audit.NewValueMasked, "storage-access-key") ||
		strings.Contains(audit.NewValueMasked, "storage-secret-key") {
		t.Fatalf("audit leaked storage secrets: %s", audit.NewValueMasked)
	}
}

func TestAdminSettingSaveStorageConfigKeepsExistingStorageSecretsAndSystemFields(t *testing.T) {
	router, setting, db := adminSettingRouterDBAndService(t, config.Config{})
	if err := setting.Save(service.SettingGroupSystem, SystemSettingPayload{
		AppTitle:                 "Custom Admin",
		AuditRetentionDays:       90,
		ContentSafetyEnabled:     true,
		ContentSafetyProvider:    "http",
		ContentSafetyEndpoint:    "https://moderation.ai-xcx.localprod.com/check",
		ContentSafetySecret:      "content-safety-token",
		ContentSafetyTimeoutMS:   service.DefaultContentSafetyTimeoutMS,
		StorageDriver:            "oss",
		StorageEndpoint:          "https://oss-cn-hangzhou.aliyuncs.com",
		StorageBucket:            "media",
		StorageRegion:            "cn-hangzhou",
		StorageAccessKey:         "storage-access-key",
		StorageSecretKey:         "storage-secret-key",
		StoragePublicURL:         "https://cdn.ai-xcx.localprod.com/media",
		MaxImageSizeMB:           10,
		MaxVideoSizeMB:           100,
		ProductionCheckStatus:    "warn",
		PasswordMinLength:        8,
		LoginFailureLimit:        5,
		LoginLockMinutes:         15,
		AuditMaskSensitiveFields: true,
		JWTExpireHour:            24,
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}
	body := strings.NewReader(`{
		"storageDriver":"oss",
		"storageEndpoint":"https://oss-cn-shanghai.aliyuncs.com",
		"storageBucket":"media-prod",
		"storageRegion":"cn-shanghai",
		"storageAccessKey":"",
		"hasStorageAccessKey":true,
		"storageAccessKeyMasked":"stor****-key",
		"storageSecretKey":"",
		"hasStorageSecretKey":true,
		"storageSecretKeyMasked":"stor****-key",
		"storagePublicUrl":"https://cdn.ai-xcx.localprod.com/prod-media",
		"storageForcePathStyle":false,
		"storagePresignExpiresSeconds":600,
		"storageLifecycleEnabled":true,
		"storageLifecycleRetentionDays":45,
		"maxImageSizeMb":20,
		"maxVideoSizeMb":200,
		"productionCheckStatus":"warn"
	}`)
	req := httptest.NewRequest(http.MethodPut, "/storageConfig", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	var saved model.SystemSetting
	if err := db.Where("group_key = ?", service.SettingGroupSystem).Last(&saved).Error; err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"appTitle":"Custom Admin"`,
		`"contentSafetySecret":"content-safety-token"`,
		`"auditRetentionDays":90`,
		`"storageAccessKey":"storage-access-key"`,
		`"storageSecretKey":"storage-secret-key"`,
		`"storageEndpoint":"https://oss-cn-shanghai.aliyuncs.com"`,
		`"storageLifecycleRetentionDays":45`,
	} {
		if !strings.Contains(saved.ValueJSON, want) {
			t.Fatalf("saved system setting missing %s: %s", want, saved.ValueJSON)
		}
	}
}

func TestAdminSettingSystemSettingResponseIncludesStorageLifecycle(t *testing.T) {
	router, _ := adminSettingRouterWithDB(t, config.Config{
		Storage: config.StorageConfig{
			Driver:                 "s3",
			PublicURL:              "https://cdn.ai-xcx.localprod.com/media",
			LifecycleEnabled:       true,
			LifecycleRetentionDays: 45,
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/systemSetting", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["storageLifecycleEnabled"] != true {
		t.Fatalf("expected storage lifecycle enabled, got %#v", out.Data["storageLifecycleEnabled"])
	}
	if out.Data["storageLifecycleRetentionDays"] != float64(45) {
		t.Fatalf("expected storage lifecycle retention 45, got %#v", out.Data["storageLifecycleRetentionDays"])
	}
}

func TestAdminSettingTestContentSafetyGatewayUsesCurrentPayloadAndSavedSecret(t *testing.T) {
	var authHeader string
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"code":   "success",
			"status": "approved",
			"remark": "probe ok",
		})
	}))
	defer gateway.Close()

	router, setting := adminSettingRouterWithDB(t, config.Config{})
	if err := setting.Save(service.SettingGroupSystem, SystemSettingPayload{
		ContentSafetyEnabled:   true,
		ContentSafetyProvider:  "http",
		ContentSafetyEndpoint:  "https://old-moderation.ai-xcx.localprod.com/check",
		ContentSafetySecret:    "content-safety-token",
		ContentSafetyTimeoutMS: service.DefaultContentSafetyTimeoutMS,
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}
	body := strings.NewReader(`{
		"contentSafetyEnabled":true,
		"contentSafetyProvider":"http",
		"contentSafetyEndpoint":"` + gateway.URL + `",
		"contentSafetySecret":"",
		"hasContentSafetySecret":true,
		"contentSafetySecretMasked":"cont****oken",
		"contentSafetyTimeoutMs":3000
	}`)
	req := httptest.NewRequest(http.MethodPost, "/systemSetting/content-safety/test", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	out := decodeResponse(t, resp.Body)
	if out.Code != model.CodeSuccess {
		t.Fatalf("code = %s msg = %s", out.Code, out.Msg)
	}
	if out.Data["ok"] != true {
		t.Fatalf("expected probe ok, got %#v", out.Data)
	}
	if authHeader != "Bearer content-safety-token" {
		t.Fatalf("authorization = %q", authHeader)
	}
	items := responseStringSlice(t, out.Data["items"])
	if !containsText(items, "审核状态：approved") {
		t.Fatalf("expected approved status item, got %#v", items)
	}
}

func adminSettingTestRouter(t *testing.T) http.Handler {
	t.Helper()
	router, setting := adminSettingRouterWithDB(t, config.Config{})
	if err := setting.Save(service.SettingGroupMiniapp, MiniappConfigPayload{
		Code2SessionURL:        "http://api.weixin.qq.com/sns/jscode2session",
		AllowMockLogin:         true,
		HTTPTimeoutSeconds:     5,
		Code2SessionMaxRetries: 1,
		RequestDomains:         "http://127.0.0.1:8080",
		SocketDomains:          "https://socket.example.com",
		EnableMembership:       true,
		EnableAITools:          true,
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}
	return router
}

func adminSettingRouterWithDB(t *testing.T, cfg config.Config) (http.Handler, *service.SettingService) {
	t.Helper()
	router, setting, _ := adminSettingRouterDBAndService(t, cfg)
	return router, setting
}

func adminSettingRouterDBAndService(t *testing.T, cfg config.Config) (http.Handler, *service.SettingService, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.SystemSetting{}, &model.SystemSettingAudit{}); err != nil {
		t.Fatal(err)
	}
	setting := service.NewSettingService(db)
	handler := NewAdminSettingHandler(db, cfg, setting)
	router := gin.New()
	router.POST("/miniappConfig/test", handler.TestMiniappConfig)
	router.GET("/paymentConfig", handler.GetPaymentConfig)
	router.GET("/storageConfig", handler.GetStorageConfig)
	router.PUT("/storageConfig", handler.SaveStorageConfig)
	router.POST("/storageConfig/check", handler.CheckStorageConfig)
	router.GET("/systemSetting", handler.GetSystemSetting)
	router.PUT("/systemSetting", handler.SaveSystemSetting)
	router.POST("/systemSetting/content-safety/test", handler.TestContentSafetyGateway)
	return router, setting, db
}

func responseStringSlice(t *testing.T, value any) []string {
	t.Helper()
	raw, ok := value.([]any)
	if !ok {
		t.Fatalf("expected []any, got %#v", value)
	}
	items := make([]string, 0, len(raw))
	for _, item := range raw {
		text, ok := item.(string)
		if !ok {
			t.Fatalf("expected string item, got %#v", item)
		}
		items = append(items, text)
	}
	return items
}

func containsText(items []string, want string) bool {
	for _, item := range items {
		if strings.Contains(item, want) {
			return true
		}
	}
	return false
}
