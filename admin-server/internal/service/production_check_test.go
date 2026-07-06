package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/payment"
)

func TestProductionCheckWarnsForLocalDevelopmentConfig(t *testing.T) {
	db := productionCheckDB(t)
	if err := db.Create(&model.AIProvider{Name: "Mock", Capability: model.TaskTypeTextGen, ChannelType: model.ChannelMock, Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AppTool{ToolKey: "text", Label: "文案", Status: model.ContentStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AppTemplate{TemplateKey: "poster", Title: "海报", Status: model.ContentStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPPlan{PlanKey: "monthly", Name: "月卡", Status: model.ContentStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	createProductionCheckUser(t, db, "admin", "admin123", "1")

	cfg := config.Config{
		Server:        config.ServerConfig{Mode: "debug"},
		Redis:         config.RedisConfig{Addr: "127.0.0.1:6379"},
		JWT:           config.JWTConfig{Secret: config.DefaultJWTSecret, ExpireHour: 24},
		Storage:       config.StorageConfig{Driver: "local", MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
		WechatMiniApp: config.WechatMiniAppConfig{AllowMockLogin: true},
	}
	svc := NewProductionCheckService(cfg, db)
	svc.redisPing = func(context.Context, config.RedisConfig) error { return nil }
	report := svc.Run(context.Background())
	if report.Status != CheckStatusWarn {
		t.Fatalf("expected warn report, got %+v", report)
	}
	if !hasCheckStatus(report, "redis", CheckStatusOK) ||
		!hasCheckStatus(report, "admin_credentials", CheckStatusWarn) ||
		!hasCheckStatus(report, "storage", CheckStatusWarn) ||
		!hasCheckStatus(report, "ai_providers", CheckStatusWarn) {
		t.Fatalf("expected local warnings, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForInvalidProductionConfig(t *testing.T) {
	db := productionCheckDB(t)
	cfg := config.Config{
		Server:        config.ServerConfig{Mode: "production"},
		Redis:         config.RedisConfig{Addr: "127.0.0.1:6379"},
		JWT:           config.JWTConfig{Secret: config.DefaultJWTSecret, ExpireHour: 24},
		Storage:       config.StorageConfig{Driver: "local", MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
		WechatMiniApp: config.WechatMiniAppConfig{AllowMockLogin: true},
	}
	svc := NewProductionCheckService(cfg, db)
	svc.redisPing = func(context.Context, config.RedisConfig) error { return nil }
	report := svc.Run(context.Background())
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasMessageContaining(report, "runtime_config", "jwt.secret") {
		t.Fatalf("expected runtime config failure, got %+v", report.Items)
	}
}

func TestProductionCheckUsesDynamicMiniappSettings(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	cfg.WechatMiniApp = config.WechatMiniAppConfig{AllowMockLogin: true}
	setting := NewSettingService(db)
	if err := setting.Save(SettingGroupMiniapp, productionMiniappSetting{
		AppID:                  "wx-live-app",
		AppSecret:              "wx-live-secret",
		Code2SessionURL:        "https://api.weixin.qq.com/sns/jscode2session",
		AllowMockLogin:         false,
		HTTPTimeoutSeconds:     5,
		Code2SessionMaxRetries: 1,
		RequestDomains:         stringPtr("https://api.ai-xcx.localprod.com"),
		UploadDomains:          stringPtr("https://upload.ai-xcx.localprod.com"),
		DownloadDomains:        stringPtr("https://cdn.ai-xcx.localprod.com"),
		SocketDomains:          stringPtr("wss://socket.ai-xcx.localprod.com"),
	}, 1, "admin"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithSettingsAndFakeRedis(cfg, db, setting)
	if !hasCheckStatus(report, "runtime_config", CheckStatusOK) ||
		!hasCheckStatus(report, "wechat_miniapp", CheckStatusOK) {
		t.Fatalf("expected dynamic miniapp settings to pass runtime and miniapp checks, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForMissingMiniappDomainsInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	cfg.WechatMiniApp.RequestDomains = nil
	cfg.WechatMiniApp.UploadDomains = nil
	cfg.WechatMiniApp.DownloadDomains = nil
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "wechat_miniapp", CheckStatusFail) ||
		!hasMessageContaining(report, "wechat_miniapp", "request合法域名不能为空") ||
		!hasMessageContaining(report, "wechat_miniapp", "upload合法域名不能为空") ||
		!hasMessageContaining(report, "wechat_miniapp", "download合法域名不能为空") {
		t.Fatalf("expected miniapp domain production failure, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForInvalidMiniappDomainsInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	cfg.WechatMiniApp.RequestDomains = []string{"http://api.ai-xcx.localprod.com"}
	cfg.WechatMiniApp.UploadDomains = []string{"https://127.0.0.1"}
	cfg.WechatMiniApp.DownloadDomains = []string{"https://cdn.example.com"}
	cfg.WechatMiniApp.SocketDomains = []string{"https://socket.ai-xcx.localprod.com"}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "wechat_miniapp", CheckStatusFail) {
		t.Fatalf("expected miniapp domain production failure, got %+v", report.Items)
	}
	for _, text := range []string{
		"request合法域名必须是HTTPS公网地址",
		"upload合法域名必须是HTTPS公网地址",
		"download合法域名不能使用示例或占位域名",
		"socket合法域名必须使用 WSS 地址",
	} {
		if !hasMessageContaining(report, "wechat_miniapp", text) {
			t.Fatalf("expected miniapp domain failure containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForMissingSubscribeMessageTemplateInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	cfg.WechatMiniApp.EnableSubscribeMessage = true
	cfg.WechatMiniApp.FeedbackReplyTemplateID = ""
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "wechat_subscribe_message", CheckStatusFail) ||
		!hasMessageContaining(report, "wechat_subscribe_message", "缺少反馈回复模板ID") {
		t.Fatalf("expected subscribe message template failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsDynamicSubscribeMessageTemplate(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	setting := NewSettingService(db)
	if err := setting.Save(SettingGroupMiniapp, map[string]any{
		"appId":                   "wx-app",
		"appSecret":               "wx-secret",
		"code2SessionUrl":         "https://api.weixin.qq.com/sns/jscode2session",
		"allowMockLogin":          false,
		"httpTimeoutSeconds":      5,
		"code2SessionMaxRetries":  1,
		"requestDomains":          "https://api.ai-xcx.localprod.com",
		"uploadDomains":           "https://upload.ai-xcx.localprod.com",
		"downloadDomains":         "https://cdn.ai-xcx.localprod.com",
		"socketDomains":           "wss://socket.ai-xcx.localprod.com",
		"enableSubscribeMessage":  true,
		"feedbackReplyTemplateId": "tmpl-feedback-reply",
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	cfg.WechatMiniApp.EnableSubscribeMessage = true
	cfg.WechatMiniApp.FeedbackReplyTemplateID = ""
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithSettingsAndFakeRedis(cfg, db, setting)
	if !hasCheckStatus(report, "wechat_subscribe_message", CheckStatusOK) {
		t.Fatalf("expected dynamic subscribe message setting to pass, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanSubscribeDelivery(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	cfg.WechatMiniApp.EnableSubscribeMessage = true
	cfg.WechatMiniApp.FeedbackReplyTemplateID = "tmpl-feedback-reply"
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "wechat_subscribe_delivery", CheckStatusOK) {
		t.Fatalf("expected subscribe delivery ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForSubscribeDeliveryBacklogInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Create(&[]model.UserNotification{
		{
			UserID:         1001,
			Type:           model.NotificationTypeFeedbackReply,
			Title:          "你的反馈有新回复",
			SourceType:     "feedback",
			SourceID:       1,
			ExternalStatus: model.NotificationExternalStatusFailed,
			UpdatedAt:      now.Add(-time.Hour),
		},
		{
			UserID:     1002,
			Type:       model.NotificationTypeFeedbackReply,
			Title:      "你的反馈有新回复",
			SourceType: "feedback",
			SourceID:   2,
			UpdatedAt:  now.Add(-ProductionCheckSubscribeDeliveryWarnAfter - time.Minute),
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	cfg.WechatMiniApp.EnableSubscribeMessage = true
	cfg.WechatMiniApp.FeedbackReplyTemplateID = "tmpl-feedback-reply"
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "wechat_subscribe_delivery", CheckStatusWarn) {
		t.Fatalf("expected subscribe delivery warning, got %+v", report.Items)
	}
	for _, text := range []string{"失败1条", "待投递超过30分钟1条"} {
		if !hasMessageContaining(report, "wechat_subscribe_delivery", text) {
			t.Fatalf("expected subscribe delivery message containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForSubscribeDeliveryBacklogInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Create(&model.UserNotification{
		UserID:         1001,
		Type:           model.NotificationTypeFeedbackReply,
		Title:          "你的反馈有新回复",
		SourceType:     "feedback",
		SourceID:       1,
		ExternalStatus: model.NotificationExternalStatusFailed,
		UpdatedAt:      time.Now().Add(-time.Hour),
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	cfg.WechatMiniApp.EnableSubscribeMessage = true
	cfg.WechatMiniApp.FeedbackReplyTemplateID = "tmpl-feedback-reply"
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "wechat_subscribe_delivery", CheckStatusFail) ||
		!hasMessageContaining(report, "wechat_subscribe_delivery", "失败1条") {
		t.Fatalf("expected subscribe delivery failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanAppUserAuth(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	user := model.AppUser{
		ID:     AppUserIDBase,
		OpenID: "wx-openid-live",
		Status: model.AppUserStatusEnabled,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AppUserAuth{
		UserID:         user.ID,
		Provider:       model.AppAuthProviderWechat,
		ProviderUserID: user.OpenID,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "app_user_auth", CheckStatusOK) {
		t.Fatalf("expected clean app user auth check to pass, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForMockAppUserAuthInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	seedMockAppUserAuth(t, db)
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "app_user_auth", CheckStatusWarn) {
		t.Fatalf("expected mock app user auth warning, got %+v", report.Items)
	}
	for _, text := range []string{"模拟登录凭证1条", "启用用户使用mock openid 1个"} {
		if !hasMessageContaining(report, "app_user_auth", text) {
			t.Fatalf("expected app user auth warning containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForMockAppUserAuthInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	seedMockAppUserAuth(t, db)
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "app_user_auth", CheckStatusFail) ||
		!hasMessageContaining(report, "app_user_auth", "模拟登录凭证1条") {
		t.Fatalf("expected mock app user auth production failure, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForAppUserWithoutAuth(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Create(&model.AppUser{
		ID:     AppUserIDBase,
		OpenID: "wx-openid-without-auth",
		Status: model.AppUserStatusEnabled,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "app_user_auth", CheckStatusWarn) ||
		!hasMessageContaining(report, "app_user_auth", "启用用户缺少登录凭证1个") {
		t.Fatalf("expected app user without auth warning, got %+v", report.Items)
	}
}

func TestProductionCheckUsesDynamicPaymentSettings(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	setting := NewSettingService(db)
	if err := setting.Save(SettingGroupPayment, productionPaymentSetting{
		Wechat: productionPaymentProviderSetting{
			Enabled:              true,
			Protocol:             "wechat_v3",
			AppID:                "wx-live-app",
			Merchant:             "1900000109",
			MchID:                "1900000109",
			NotifyURL:            "https://pay.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
			CertificateSerialNo:  "merchant-serial",
			PrivateKeyPEM:        testPaymentPrivateKeyPEM,
			APIv3Key:             "12345678901234567890123456789012",
			BaseURL:              "https://api.mch.weixin.qq.com",
			PlatformSerialNo:     "platform-serial",
			PlatformPublicKeyPEM: testPaymentPublicKeyPEM,
		},
	}, 1, "admin"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithSettingsAndFakeRedis(cfg, db, setting)
	for _, key := range []string{
		"payment_wechat",
		"payment_wechat_protocol",
		"payment_wechat_credentials",
		"payment_wechat_materials",
		"payment_wechat_notify",
		"payment_wechat_notify_url",
		"payment_wechat_base_url",
	} {
		if !hasCheckStatus(report, key, CheckStatusOK) {
			t.Fatalf("expected %s to pass from dynamic payment settings, got %+v", key, report.Items)
		}
	}
}

func TestProductionCheckUsesDynamicSystemSettings(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	cfg.Server.AllowedOrigins = []string{"*"}
	cfg.JWT.ExpireHour = 0
	cfg.Storage = productionObjectStorageConfig()
	cfg.Storage.Endpoint = ""
	cfg.Storage.Bucket = ""
	cfg.Storage.Region = ""
	cfg.Storage.AccessKey = ""
	cfg.Storage.SecretKey = ""
	cfg.Storage.PublicURL = ""
	cfg.Storage.PresignExpiresSeconds = 0
	cfg.Storage.MaxImageSizeBytes = 0
	cfg.Storage.MaxVideoSizeBytes = 0
	setting := NewSettingService(db)
	if err := setting.Save(SettingGroupSystem, productionSystemSetting{
		StorageDriver:                 "s3",
		StoragePublicURL:              "https://cdn.ai-xcx.localprod.com/media",
		StorageEndpoint:               "https://s3.ai-xcx.localprod.com",
		StorageBucket:                 "media",
		StorageRegion:                 "us-east-1",
		StorageAccessKey:              "AKIDLOCALPROD",
		StorageSecretKey:              "secret-key",
		StoragePresignExpiresSeconds:  900,
		StorageLifecycleEnabled:       true,
		StorageLifecycleRetentionDays: 30,
		MaxImageSizeMB:                10,
		MaxVideoSizeMB:                100,
		AllowedOrigins:                []string{"https://admin.ai-xcx.localprod.com"},
		TrustedProxies:                []string{"10.0.0.0/8"},
		JWTExpireHour:                 24,
	}, 1, "admin"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithSettingsAndFakeRedis(cfg, db, setting)
	if !hasCheckStatus(report, "runtime_config", CheckStatusOK) ||
		!hasCheckStatus(report, "storage", CheckStatusOK) {
		t.Fatalf("expected dynamic system settings to pass runtime and storage checks, got %+v", report.Items)
	}
}

func TestProductionCheckUsesDynamicContentSafetySettings(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	setting := NewSettingService(db)
	if err := setting.Save(SettingGroupSystem, productionSystemSetting{
		StorageDriver:                 "s3",
		StoragePublicURL:              "https://cdn.ai-xcx.localprod.com/media",
		StorageLifecycleEnabled:       true,
		StorageLifecycleRetentionDays: 30,
		MaxImageSizeMB:                10,
		MaxVideoSizeMB:                100,
		AllowedOrigins:                []string{"https://admin.ai-xcx.localprod.com"},
		TrustedProxies:                []string{"10.0.0.0/8"},
		JWTExpireHour:                 24,
		ContentSafetyConfig: ContentSafetyConfig{
			Enabled:   true,
			Provider:  "http",
			Endpoint:  "https://moderation.ai-xcx.localprod.com/check",
			Secret:    "content-safety-token",
			TimeoutMS: DefaultContentSafetyTimeoutMS,
		},
	}, 1, "admin"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithSettingsAndFakeRedis(cfg, db, setting)
	if !hasCheckStatus(report, "content_safety", CheckStatusOK) {
		t.Fatalf("expected dynamic content safety settings to pass, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForInvalidContentSafetyGatewayInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	setting := NewSettingService(db)
	if err := setting.Save(SettingGroupSystem, productionSystemSetting{
		StorageDriver:                 "s3",
		StoragePublicURL:              "https://cdn.ai-xcx.localprod.com/media",
		StorageLifecycleEnabled:       true,
		StorageLifecycleRetentionDays: 30,
		MaxImageSizeMB:                10,
		MaxVideoSizeMB:                100,
		AllowedOrigins:                []string{"https://admin.ai-xcx.localprod.com"},
		TrustedProxies:                []string{"10.0.0.0/8"},
		JWTExpireHour:                 24,
		ContentSafetyConfig: ContentSafetyConfig{
			Enabled:   true,
			Provider:  "http",
			Endpoint:  "http://127.0.0.1/moderation",
			TimeoutMS: DefaultContentSafetyTimeoutMS,
		},
	}, 1, "admin"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithSettingsAndFakeRedis(cfg, db, setting)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "content_safety", CheckStatusFail) ||
		!hasMessageContaining(report, "content_safety", "HTTPS公网地址") {
		t.Fatalf("expected content safety gateway failure, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForLocalContentSafety(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "content_safety", CheckStatusWarn) ||
		!hasMessageContaining(report, "content_safety", "本地敏感词") {
		t.Fatalf("expected local content safety warning, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForShortAIProviderSecretInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "short-secret")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "ai_provider_secret", CheckStatusFail) ||
		!hasMessageContaining(report, "ai_provider_secret", "长度必须不少于32位") {
		t.Fatalf("expected provider secret length failure, got %+v", report.Items)
	}
}

func TestProductionCheckFailsWhenRedisUnavailable(t *testing.T) {
	db := productionCheckDB(t)
	createProductionCheckUser(t, db, "ops", "strong-local-password", "1")
	cfg := config.Config{
		Server:        config.ServerConfig{Mode: "debug"},
		Redis:         config.RedisConfig{Addr: "127.0.0.1:6379"},
		JWT:           config.JWTConfig{Secret: "local-secret", ExpireHour: 24},
		Storage:       config.StorageConfig{Driver: "local", MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
		WechatMiniApp: config.WechatMiniAppConfig{AllowMockLogin: true},
	}
	svc := NewProductionCheckService(cfg, db)
	svc.redisPing = func(context.Context, config.RedisConfig) error {
		return context.DeadlineExceeded
	}
	report := svc.Run(context.Background())
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasMessageContaining(report, "redis", "Redis不可用") {
		t.Fatalf("expected redis failure, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForDefaultAdminPasswordInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "admin123", "1")
	cfg := baseProductionCheckConfig("production")
	cfg.JWT.Secret = "abcdefghijklmnopqrstuvwxyz123456"
	cfg.WechatMiniApp = config.WechatMiniAppConfig{AppID: "wx-app", Secret: "wx-secret", AllowMockLogin: false}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasMessageContaining(report, "admin_credentials", "admin123") {
		t.Fatalf("expected default admin credential failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsNonDefaultAdminPasswords(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	createProductionCheckUser(t, db, "operator", "operator-password", "1")
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "admin_credentials", CheckStatusOK) {
		t.Fatalf("expected admin credentials ok, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForMissingAdminRBACInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	user := createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Where("user_id = ?", user.ID).Delete(&model.UserRole{}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasMessageContaining(report, "admin_rbac", "未绑定角色") {
		t.Fatalf("expected admin rbac failure, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForMissingAdminRBACInDevelopment(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	user := createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Where("user_id = ?", user.ID).Delete(&model.UserRole{}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "admin_rbac", CheckStatusWarn) {
		t.Fatalf("expected admin rbac warning, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForMissingDefaultAdminMenuButton(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	var menu model.Menu
	if err := db.Where("route_name = ?", "manage_payment-config").First(&menu).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Where("menu_id = ? AND code = ?", menu.ID, "test").Delete(&model.MenuButton{}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "admin_rbac", CheckStatusWarn) ||
		!hasMessageContaining(report, "admin_rbac", "缺少默认按钮定义: manage_payment-config:test") {
		t.Fatalf("expected missing default button warning, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForMissingRoleDefaultAdminButtonInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	var menu model.Menu
	if err := db.Where("route_name = ?", "manage_system-setting").First(&menu).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Where("menu_id = ? AND button_code = ?", menu.ID, "test").Delete(&model.RoleButton{}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "admin_rbac", CheckStatusFail) ||
		!hasMessageContaining(report, "admin_rbac", "R_TEST_ADMIN:manage_system-setting:test") {
		t.Fatalf("expected missing role default button failure, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForSensitiveAIProviderConfigJSON(t *testing.T) {
	db := productionCheckDB(t)
	if err := db.Create(&model.AIProvider{
		Name:        "Risky",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelOfficial,
		ConfigJSON:  `{"headers":{"Authorization":"Bearer sk-test"}}`,
		Enabled:     true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AppTool{ToolKey: "text", Label: "文案", Status: model.ContentStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AppTemplate{TemplateKey: "poster", Title: "海报", Status: model.ContentStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPPlan{PlanKey: "monthly", Name: "月卡", Status: model.ContentStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasMessageContaining(report, "ai_providers", "扩展配置存在风险") {
		t.Fatalf("expected ai provider config failure, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForUncheckedRealAIProviderInProduction(t *testing.T) {
	db := productionCheckDB(t)
	testedAt := time.Now()
	if err := db.Create(&model.AIProvider{
		Name:         "Real",
		Capability:   model.TaskTypeTextGen,
		ChannelType:  model.ChannelOfficial,
		BaseURL:      "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:    15000,
		HealthStatus: model.HealthHealthy,
		LastTestAt:   &testedAt,
		Enabled:      true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasMessageContaining(report, "ai_providers", "未执行健康检查") {
		t.Fatalf("expected unchecked provider failure, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForUntestedRealAIProviderInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasMessageContaining(report, "ai_providers", "未执行测试调用") {
		t.Fatalf("expected untested provider failure, got %+v", report.Items)
	}
}

func TestProductionCheckHandlesMissingLastTestAtColumn(t *testing.T) {
	db := productionCheckDBWithoutLastTestAt(t)
	checkedAt := time.Now()
	if err := db.Exec(
		`INSERT INTO ai_providers (name, capability, channel_type, base_url, timeout_ms, rate_limit_qps, secret_ref, config_json, health_status, last_health_check, enabled, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"LegacyReal",
		model.TaskTypeTextGen,
		model.ChannelOfficial,
		"https://api.ai-xcx.localprod.com/v1",
		15000,
		0,
		"",
		"",
		model.HealthHealthy,
		checkedAt,
		true,
		checkedAt,
		checkedAt,
	).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasMessageContaining(report, "ai_providers", "未执行测试调用") {
		t.Fatalf("expected missing last_test_at to be treated as untested, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsHealthyRealAIProvider(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_providers", CheckStatusOK) {
		t.Fatalf("expected real ai provider ok, got %+v", report.Items)
	}
}

func TestProductionCheckSkipsAIImageStorageForTextProvider(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "TextReal",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_image_storage", CheckStatusOK) {
		t.Fatalf("expected text provider to skip image storage readiness, got %+v", report.Items)
	}
}

func TestProductionCheckFailsAIImageStorageForLocalImageProviderInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "ImageReal",
		Capability:      model.TaskTypeImageGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.openai.com/v1",
		TimeoutMS:       15000,
		ConfigJSON:      `{"modelProfile":"openai_gpt_image_2"}`,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_image_storage", CheckStatusFail) ||
		!hasMessageContaining(report, "ai_image_storage", "真实图片上游无法直接访问用户上传参考图") {
		t.Fatalf("expected image storage readiness failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsAIImageStorageWithObjectStorage(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "ImageReal",
		Capability:      model.TaskTypeImageGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.openai.com/v1",
		TimeoutMS:       15000,
		ConfigJSON:      `{"modelProfile":"openai_gpt_image_2"}`,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	cfg.Storage = productionObjectStorageConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_image_storage", CheckStatusOK) {
		t.Fatalf("expected object storage image readiness ok, got %+v", report.Items)
	}
}

func TestProductionCheckFailsAIImageStorageForXAILocalURL(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "XAIImage",
		Capability:      model.TaskTypeImageGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.x.ai/v1",
		TimeoutMS:       15000,
		ConfigJSON:      `{"modelProfile":"xai_grok_imagine_image_quality"}`,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	cfg.Storage.PublicURL = "http://127.0.0.1:8080"
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_image_storage", CheckStatusWarn) ||
		!hasMessageContaining(report, "ai_image_storage", "xAI图片参考图使用JSON URL链路") {
		t.Fatalf("expected xAI image storage readiness warning, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForEnabledMockAIProviderWithRealProviderInDebug(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	providers := []model.AIProvider{
		{
			Name:            "Real",
			Capability:      model.TaskTypeTextGen,
			ChannelType:     model.ChannelOfficial,
			BaseURL:         "https://api.ai-xcx.localprod.com/v1",
			TimeoutMS:       15000,
			HealthStatus:    model.HealthHealthy,
			LastTestAt:      &testedAt,
			LastHealthCheck: &checkedAt,
			Enabled:         true,
		},
		{
			Name:         "MockFallback",
			Capability:   model.TaskTypeTextGen,
			ChannelType:  model.ChannelMock,
			BaseURL:      "https://mock.local",
			TimeoutMS:    15000,
			HealthStatus: model.HealthHealthy,
			Enabled:      true,
		},
	}
	if err := db.Create(&providers).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_providers", CheckStatusWarn) ||
		!hasMessageContaining(report, "ai_providers", "仍保留启用的mock AI渠道: MockFallback") {
		t.Fatalf("expected enabled mock ai provider warning, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForEnabledMockAIProviderInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	providers := []model.AIProvider{
		{
			Name:            "Real",
			Capability:      model.TaskTypeTextGen,
			ChannelType:     model.ChannelOfficial,
			BaseURL:         "https://api.ai-xcx.localprod.com/v1",
			TimeoutMS:       15000,
			HealthStatus:    model.HealthHealthy,
			LastTestAt:      &testedAt,
			LastHealthCheck: &checkedAt,
			Enabled:         true,
		},
		{
			Name:         "MockFallback",
			Capability:   model.TaskTypeTextGen,
			ChannelType:  model.ChannelMock,
			BaseURL:      "https://mock.local",
			TimeoutMS:    15000,
			HealthStatus: model.HealthHealthy,
			Enabled:      true,
		},
	}
	if err := db.Create(&providers).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_providers", CheckStatusFail) ||
		!hasMessageContaining(report, "ai_providers", "生产环境不能启用mock AI渠道: MockFallback") {
		t.Fatalf("expected enabled mock ai provider production failure, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForInvalidRealAIProviderRuntimeConfigInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "InvalidRuntime",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "http://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       500,
		RateLimitQPS:    -1,
		SecretRef:       "env:AI_PROVIDER_RUNTIME_TEST_KEY",
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	for _, text := range []string{
		"生产环境baseURL必须使用HTTPS",
		"timeoutMs必须在1000到120000之间",
		"rateLimitQps必须在0到1000之间",
		"secretRef环境变量未设置",
	} {
		if !hasMessageContaining(report, "ai_providers", text) {
			t.Fatalf("expected ai provider runtime failure containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForProductionPlaceholderValues(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "PlaceholderRuntime",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.example.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	cfg.WechatMiniApp.Code2SessionURL = "https://api.example.com/sns/jscode2session"
	cfg.Payment.Wechat = payment.ProviderConfig{
		Enabled:              true,
		Protocol:             "wechat_v3",
		AppID:                "wx-app",
		Merchant:             "mch-id",
		MchID:                "mch-id",
		NotifyURL:            "https://api.example.com/api/v1/pay/wechat/notify",
		CertificateSerialNo:  "merchant-serial",
		APIv3Key:             "12345678901234567890123456789012",
		BaseURL:              "https://pay.example.com",
		PrivateKeyPEM:        testPaymentPrivateKeyPEM,
		PlatformPublicKeyPEM: testPaymentPublicKeyPEM,
		PlatformSerialNo:     "platform-serial",
	}
	cfg.Storage = config.StorageConfig{
		Driver:                "s3",
		Endpoint:              "https://s3.example.com",
		Bucket:                "media",
		Region:                "us-east-1",
		AccessKey:             "CHANGE_ME_ACCESS_KEY",
		SecretKey:             "CHANGE_ME_SECRET_KEY",
		PublicURL:             "https://cdn.example.com/media",
		PresignExpiresSeconds: 900,
		MaxImageSizeBytes:     10 * 1024 * 1024,
		MaxVideoSizeBytes:     100 * 1024 * 1024,
	}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	for _, item := range []struct {
		key  string
		text string
	}{
		{key: "runtime_config", text: "示例或占位域名"},
		{key: "wechat_miniapp", text: "code2session_url不能使用示例或占位域名"},
		{key: "storage", text: "storage.endpoint生产环境不能使用示例或占位域名"},
		{key: "payment_wechat_notify_url", text: "不能使用示例或占位域名"},
		{key: "payment_wechat_base_url", text: "不能使用示例或占位域名"},
		{key: "ai_providers", text: "生产环境baseURL不能使用示例或占位域名"},
	} {
		if !hasMessageContaining(report, item.key, item.text) {
			t.Fatalf("expected %s failure containing %q, got %+v", item.key, item.text, report.Items)
		}
	}
}

func TestProductionCheckFailsForNonPublicProductionGatewayURLs(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	cfg.WechatMiniApp.Code2SessionURL = "http://api.weixin.qq.com/sns/jscode2session"
	cfg.Payment.Alipay = payment.ProviderConfig{
		Enabled:              true,
		Protocol:             "alipay_app",
		AppID:                "ali-app",
		Merchant:             "seller-id",
		NotifyURL:            "https://api.ai-xcx.localprod.com/api/v1/pay/alipay/notify",
		BaseURL:              "http://openapi.alipay.com/gateway.do",
		PrivateKeyPEM:        testPaymentPrivateKeyPEM,
		PlatformPublicKeyPEM: testPaymentPublicKeyPEM,
	}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	for _, item := range []struct {
		key  string
		text string
	}{
		{key: "runtime_config", text: "wechat_miniapp.code2session_url必须是HTTPS公网地址"},
		{key: "wechat_miniapp", text: "code2session_url必须是HTTPS公网地址"},
		{key: "payment_alipay_base_url", text: "base_url必须是HTTPS公网地址"},
	} {
		if !hasMessageContaining(report, item.key, item.text) {
			t.Fatalf("expected %s failure containing %q, got %+v", item.key, item.text, report.Items)
		}
	}
}

func TestProductionCheckWarnsForSignedJSONPaymentProtocolInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	cfg.Payment.Wechat = payment.ProviderConfig{
		Enabled:   true,
		AppID:     "wx-app",
		Merchant:  "merchant-id",
		Secret:    "dev-payment-secret",
		NotifyURL: "http://127.0.0.1:8080/api/v1/pay/wechat/notify",
	}
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusWarn {
		t.Fatalf("expected warn report, got %+v", report)
	}
	if !hasCheckStatus(report, "payment_wechat_protocol", CheckStatusWarn) {
		t.Fatalf("expected signed-json payment protocol warning, got %+v", report.Items)
	}
	if !hasCheckStatus(report, "payment_wechat_credentials", CheckStatusOK) {
		t.Fatalf("expected payment credential ok, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForNonPublicPaymentNotifyURLInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	cfg.Payment.Wechat = payment.ProviderConfig{
		Enabled:              true,
		Protocol:             "wechat_v3",
		AppID:                "wx-app",
		Merchant:             "mch-id",
		MchID:                "mch-id",
		NotifyURL:            "https://127.0.0.1/api/v1/pay/wechat/notify",
		CertificateSerialNo:  "merchant-serial",
		APIv3Key:             "12345678901234567890123456789012",
		PrivateKeyPEM:        testPaymentPrivateKeyPEM,
		PlatformPublicKeyPEM: testPaymentPublicKeyPEM,
		PlatformSerialNo:     "platform-serial",
	}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "payment_wechat_notify_url", CheckStatusFail) ||
		!hasMessageContaining(report, "payment_wechat_notify_url", "HTTPS公网地址") {
		t.Fatalf("expected notify_url failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanPaymentOperations(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "payment_operations", CheckStatusOK) {
		t.Fatalf("expected payment operation risk check to pass, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanMockPaymentData(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "mock_payment_data", CheckStatusOK) {
		t.Fatalf("expected mock payment data check to pass, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForMockPaymentDataInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	seedMockPaidAndRefundedOrders(t, db)
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "mock_payment_data", CheckStatusWarn) {
		t.Fatalf("expected mock payment data warning, got %+v", report.Items)
	}
	for _, text := range []string{"已支付mock订单2笔", "已退款mock订单1笔"} {
		if !hasMessageContaining(report, "mock_payment_data", text) {
			t.Fatalf("expected mock payment data warning containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForMockPaymentDataInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	seedMockPaidAndRefundedOrders(t, db)
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "mock_payment_data", CheckStatusFail) ||
		!hasMessageContaining(report, "mock_payment_data", "已支付mock订单2笔") {
		t.Fatalf("expected mock payment data production failure, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForPaymentOperationRisksInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	orders := []model.VIPOrder{
		{
			OrderNo:      "VIPRISKSTALE",
			UserID:       10,
			PlanID:       1,
			AmountCents:  6800,
			Status:       model.VIPOrderStatusPending,
			RefundStatus: model.VIPRefundStatusNone,
			CreatedAt:    now.Add(-time.Duration(DefaultVIPOrderExpireHours+1) * time.Hour),
			UpdatedAt:    now.Add(-time.Duration(DefaultVIPOrderExpireHours+1) * time.Hour),
		},
		{
			OrderNo:      "VIPRISKPENDINGREFUND",
			UserID:       10,
			PlanID:       1,
			AmountCents:  6800,
			Status:       model.VIPOrderStatusPaid,
			RefundStatus: model.VIPRefundStatusPending,
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		{
			OrderNo:      "VIPRISKFAILEDREFUND",
			UserID:       10,
			PlanID:       1,
			AmountCents:  6800,
			Status:       model.VIPOrderStatusPaid,
			RefundStatus: model.VIPRefundStatusFailed,
			CreatedAt:    now,
			UpdatedAt:    now,
		},
	}
	if err := db.Create(&orders).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "payment_operations", CheckStatusWarn) {
		t.Fatalf("expected payment operation risk warning, got %+v", report.Items)
	}
	for _, text := range []string{"超时待支付订单1笔", "待处理退款1笔", "退款失败1笔"} {
		if !hasMessageContaining(report, "payment_operations", text) {
			t.Fatalf("expected payment operation message containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForFailedPaymentOperationRisksInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Create(&model.VIPOrder{
		OrderNo:      "VIPPRODFAILEDREFUND",
		UserID:       10,
		PlanID:       1,
		AmountCents:  6800,
		Status:       model.VIPOrderStatusPaid,
		RefundStatus: model.VIPRefundStatusFailed,
		CreatedAt:    checkedAt,
		UpdatedAt:    checkedAt,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "payment_operations", CheckStatusFail) ||
		!hasMessageContaining(report, "payment_operations", "退款失败1笔") {
		t.Fatalf("expected payment operation failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsPaymentReconciliationFields(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Create(&model.VIPOrder{
		OrderNo:       "VIPRECONOK",
		UserID:        10,
		PlanID:        1,
		PayChannel:    payment.ChannelWechat,
		AmountCents:   6800,
		Status:        model.VIPOrderStatusPaid,
		TransactionID: "wx-transaction-1",
		PayerAccount:  "payer-openid-1",
		RefundStatus:  model.VIPRefundStatusRefunded,
		RefundNo:      "RFVIPRECONOK",
		RefundID:      "wx-refund-1",
		RefundAmount:  6800,
		PaidAt:        &now,
		RefundedAt:    &now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "payment_reconciliation_fields", CheckStatusOK) {
		t.Fatalf("expected payment reconciliation fields ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForMissingPaymentReconciliationFieldsInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Create(&model.VIPOrder{
		OrderNo:      "VIPRECONWARN",
		UserID:       10,
		PlanID:       1,
		PayChannel:   payment.ChannelWechat,
		AmountCents:  6800,
		Status:       model.VIPOrderStatusPaid,
		RefundStatus: model.VIPRefundStatusRefunded,
		RefundAmount: 6800,
		PaidAt:       &now,
		RefundedAt:   &now,
		CreatedAt:    now,
		UpdatedAt:    now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "payment_reconciliation_fields", CheckStatusWarn) {
		t.Fatalf("expected payment reconciliation warning, got %+v", report.Items)
	}
	for _, text := range []string{"缺交易号1笔", "缺支付账号1笔", "缺退款单号1笔", "缺平台退款号1笔"} {
		if !hasMessageContaining(report, "payment_reconciliation_fields", text) {
			t.Fatalf("expected payment reconciliation message containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForMissingPaymentReconciliationFieldsInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Create(&model.VIPOrder{
		OrderNo:       "VIPPRODRECONFAIL",
		UserID:        10,
		PlanID:        1,
		PayChannel:    payment.ChannelWechat,
		AmountCents:   6800,
		Status:        model.VIPOrderStatusPaid,
		TransactionID: "wx-transaction-1",
		PayerAccount:  "payer-openid-1",
		RefundStatus:  model.VIPRefundStatusRefunded,
		RefundNo:      "RFVIPPRODRECONFAIL",
		RefundAmount:  6800,
		PaidAt:        &checkedAt,
		RefundedAt:    &checkedAt,
		CreatedAt:     checkedAt,
		UpdatedAt:     checkedAt,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "payment_reconciliation_fields", CheckStatusFail) ||
		!hasMessageContaining(report, "payment_reconciliation_fields", "缺平台退款号1笔") {
		t.Fatalf("expected payment reconciliation failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanVIPOrderFulfillment(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Model(&model.VIPPlan{}).Where("id = ?", 1).Update("points", 120).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{
		OrderNo:       "VIPFULFILLOK",
		UserID:        1001,
		PlanID:        1,
		PayChannel:    payment.ChannelWechat,
		AmountCents:   990,
		Status:        model.VIPOrderStatusPaid,
		TransactionID: "wx-transaction-fulfill-ok",
		PayerAccount:  "payer-openid-fulfill-ok",
		RefundStatus:  model.VIPRefundStatusNone,
		PaidAt:        &now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserMembership{
		UserID:    1001,
		Level:     "vip",
		PlanID:    1,
		StartedAt: now,
		ExpireAt:  now.AddDate(0, 1, 0),
		Status:    model.MembershipStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsAccount{UserID: 1001, Balance: 120, CreatedAt: now, UpdatedAt: now}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsLedger{
		UserID:       1001,
		BizType:      PointsBizVIPGift,
		BizID:        "VIPFULFILLOK",
		ChangeAmount: 120,
		BalanceAfter: 120,
		Remark:       "会员套餐赠送算力",
		CreatedAt:    now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "vip_order_fulfillment", CheckStatusOK) {
		t.Fatalf("expected vip order fulfillment ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForVIPOrderFulfillmentIssuesInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Model(&model.VIPPlan{}).Where("id = ?", 1).Update("points", 120).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{
		OrderNo:       "VIPFULFILLWARN",
		UserID:        1001,
		PlanID:        1,
		PayChannel:    payment.ChannelWechat,
		AmountCents:   990,
		Status:        model.VIPOrderStatusPaid,
		TransactionID: "wx-transaction-fulfill-warn",
		PayerAccount:  "payer-openid-fulfill-warn",
		RefundStatus:  model.VIPRefundStatusNone,
		PaidAt:        &now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "vip_order_fulfillment", CheckStatusWarn) {
		t.Fatalf("expected vip order fulfillment warning, got %+v", report.Items)
	}
	for _, text := range []string{"已支付订单缺会员权益1笔", "已支付订单缺赠送算力流水1笔"} {
		if !hasMessageContaining(report, "vip_order_fulfillment", text) {
			t.Fatalf("expected vip order fulfillment warning containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForVIPOrderFulfillmentIssuesInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Model(&model.VIPPlan{}).Where("id = ?", 1).Update("points", 120).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPOrder{
		OrderNo:       "VIPFULFILLFAIL",
		UserID:        1001,
		PlanID:        1,
		PayChannel:    payment.ChannelWechat,
		AmountCents:   990,
		Status:        model.VIPOrderStatusPaid,
		TransactionID: "wx-transaction-fulfill-fail",
		PayerAccount:  "payer-openid-fulfill-fail",
		RefundStatus:  model.VIPRefundStatusNone,
		PaidAt:        &checkedAt,
		CreatedAt:     checkedAt,
		UpdatedAt:     checkedAt,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "vip_order_fulfillment", CheckStatusFail) ||
		!hasMessageContaining(report, "vip_order_fulfillment", "已支付订单缺会员权益1笔") ||
		!hasMessageContaining(report, "vip_order_fulfillment", "已支付订单缺赠送算力流水1笔") {
		t.Fatalf("expected vip order fulfillment production failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanMembershipExpiration(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Create(&[]model.UserMembership{
		{
			UserID:    1001,
			Level:     "vip",
			PlanID:    1,
			StartedAt: now.AddDate(0, 0, -1),
			ExpireAt:  now.AddDate(0, 1, 0),
			Status:    model.MembershipStatusActive,
			CreatedAt: now.AddDate(0, 0, -1),
			UpdatedAt: now.AddDate(0, 0, -1),
		},
		{
			UserID:    1002,
			Level:     "vip",
			PlanID:    1,
			StartedAt: now.AddDate(0, 0, -40),
			ExpireAt:  now.AddDate(0, 0, -9),
			Status:    model.MembershipStatusExpired,
			CreatedAt: now.AddDate(0, 0, -40),
			UpdatedAt: now.AddDate(0, 0, -9),
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "membership_expiration", CheckStatusOK) {
		t.Fatalf("expected membership expiration ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForExpiredActiveMembershipsInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Create(&model.UserMembership{
		UserID:    1001,
		Level:     "vip",
		PlanID:    1,
		StartedAt: now.AddDate(0, 0, -31),
		ExpireAt:  now.Add(-time.Minute),
		Status:    model.MembershipStatusActive,
		CreatedAt: now.AddDate(0, 0, -31),
		UpdatedAt: now.AddDate(0, 0, -31),
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "membership_expiration", CheckStatusWarn) ||
		!hasMessageContaining(report, "membership_expiration", "仍标记有效的会员1个") {
		t.Fatalf("expected membership expiration warning, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForExpiredActiveMembershipsInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Create(&model.UserMembership{
		UserID:    1001,
		Level:     "vip",
		PlanID:    1,
		StartedAt: checkedAt.AddDate(0, 0, -31),
		ExpireAt:  checkedAt.Add(-time.Minute),
		Status:    model.MembershipStatusActive,
		CreatedAt: checkedAt.AddDate(0, 0, -31),
		UpdatedAt: checkedAt.AddDate(0, 0, -31),
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "membership_expiration", CheckStatusFail) ||
		!hasMessageContaining(report, "membership_expiration", "仍标记有效的会员1个") {
		t.Fatalf("expected membership expiration failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanPointsAccountAnomalies(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Create(&model.UserPointsAccount{UserID: 1001, Balance: 120, Frozen: 0, CreatedAt: now, UpdatedAt: now}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserPointsLedger{
		UserID:       1001,
		BizType:      PointsBizManual,
		BizID:        "seed",
		ChangeAmount: 120,
		BalanceAfter: 120,
		Remark:       "迁移初始化",
		CreatedAt:    now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "points_account_anomalies", CheckStatusOK) {
		t.Fatalf("expected points account anomalies ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForPointsAccountAnomaliesInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	seedPointsAccountAnomalies(t, db)
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "points_account_anomalies", CheckStatusWarn) {
		t.Fatalf("expected points account anomalies warning, got %+v", report.Items)
	}
	for _, text := range []string{
		"负余额账户1个",
		"存在冻结余额账户1个",
		"账户余额与最新流水不一致1个",
		"大额算力变动1笔",
	} {
		if !hasMessageContaining(report, "points_account_anomalies", text) {
			t.Fatalf("expected points account anomaly message containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForBlockingPointsAccountAnomaliesInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	seedPointsAccountAnomalies(t, db)
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "points_account_anomalies", CheckStatusFail) ||
		!hasMessageContaining(report, "points_account_anomalies", "负余额账户1个") {
		t.Fatalf("expected points account anomalies production failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanAssetURLs(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Create(&model.UserAsset{
		UserID:      10,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceUpload,
		SourceID:    10001,
		Title:       "cdn image",
		URL:         "https://cdn.ai-xcx.localprod.com/media/uploads/10/source.png",
		ThumbURL:    "https://cdn.ai-xcx.localprod.com/media/uploads/10/thumb.png",
		AuditStatus: model.AssetAuditApproved,
		CreatedAt:   now,
		UpdatedAt:   now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	cfg.Storage = productionObjectStorageConfig()
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "asset_urls", CheckStatusOK) {
		t.Fatalf("expected asset url check ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForLocalAssetURLsInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	assets := []model.UserAsset{
		{
			UserID:      10,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    10002,
			Title:       "local image",
			URL:         "http://api.local/uploads/10/local.png",
			AuditStatus: model.AssetAuditApproved,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			UserID:      10,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    10003,
			Title:       "empty url image",
			URL:         "",
			AuditStatus: model.AssetAuditApproved,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}
	if err := db.Create(&assets).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "asset_urls", CheckStatusWarn) {
		t.Fatalf("expected asset url warning, got %+v", report.Items)
	}
	for _, text := range []string{"空作品地址1个", "本地uploads地址1个"} {
		if !hasMessageContaining(report, "asset_urls", text) {
			t.Fatalf("expected asset url warning containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForInvalidAssetURLsInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	assets := []model.UserAsset{
		{
			UserID:      10,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    10004,
			Title:       "http image",
			URL:         "http://cdn.ai-xcx.localprod.com/media/uploads/10/http.png",
			AuditStatus: model.AssetAuditApproved,
			CreatedAt:   checkedAt,
			UpdatedAt:   checkedAt,
		},
		{
			UserID:      10,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    10005,
			Title:       "foreign cdn image",
			URL:         "https://other-cdn.ai-xcx.localprod.com/media/uploads/10/foreign.png",
			AuditStatus: model.AssetAuditApproved,
			CreatedAt:   checkedAt,
			UpdatedAt:   checkedAt,
		},
	}
	if err := db.Create(&assets).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	cfg.Storage = productionObjectStorageConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "asset_urls", CheckStatusFail) {
		t.Fatalf("expected asset url production failure, got %+v", report.Items)
	}
	for _, text := range []string{"非HTTPS作品地址1个", "未使用storage.public_url前缀2个"} {
		if !hasMessageContaining(report, "asset_urls", text) {
			t.Fatalf("expected asset url failure containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckAcceptsCleanAssetAuditBacklog(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Create(&[]model.UserAsset{
		{
			UserID:      10,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    1001,
			Title:       "recent pending image",
			URL:         "https://cdn.ai-xcx.localprod.com/assets/recent.png",
			AuditStatus: model.AssetAuditPending,
			CreatedAt:   now.Add(-time.Hour),
			UpdatedAt:   now.Add(-time.Hour),
		},
		{
			UserID:      10,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    1002,
			Title:       "approved image",
			URL:         "https://cdn.ai-xcx.localprod.com/assets/approved.png",
			AuditStatus: model.AssetAuditApproved,
			CreatedAt:   now.Add(-48 * time.Hour),
			UpdatedAt:   now.Add(-48 * time.Hour),
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "asset_audit_backlog", CheckStatusOK) {
		t.Fatalf("expected asset audit backlog ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForAssetAuditBacklogInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	assets := make([]model.UserAsset, 0, ProductionCheckPendingAssetAuditMaxCount+1)
	assets = append(assets, model.UserAsset{
		UserID:      10,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceUpload,
		SourceID:    2000,
		Title:       "stale pending image",
		URL:         "https://cdn.ai-xcx.localprod.com/assets/stale.png",
		AuditStatus: model.AssetAuditPending,
		CreatedAt:   now.Add(-ProductionCheckPendingAssetAuditWarnAfter - time.Minute),
		UpdatedAt:   now.Add(-ProductionCheckPendingAssetAuditWarnAfter - time.Minute),
	})
	for i := 1; i <= ProductionCheckPendingAssetAuditMaxCount; i++ {
		assets = append(assets, model.UserAsset{
			UserID:      10,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    uint(2000 + i),
			Title:       "recent pending image",
			URL:         "https://cdn.ai-xcx.localprod.com/assets/recent.png",
			AuditStatus: model.AssetAuditPending,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}
	if err := db.Create(&assets).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "asset_audit_backlog", CheckStatusWarn) {
		t.Fatalf("expected asset audit backlog warning, got %+v", report.Items)
	}
	for _, text := range []string{"待审核超过24小时1个", "待审核总量101个超过100个"} {
		if !hasMessageContaining(report, "asset_audit_backlog", text) {
			t.Fatalf("expected asset audit backlog message containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForAssetAuditBacklogInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Create(&model.UserAsset{
		UserID:      10,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceUpload,
		SourceID:    3001,
		Title:       "stale pending image",
		URL:         "https://cdn.ai-xcx.localprod.com/assets/stale.png",
		AuditStatus: model.AssetAuditPending,
		CreatedAt:   checkedAt.Add(-ProductionCheckPendingAssetAuditWarnAfter - time.Minute),
		UpdatedAt:   checkedAt.Add(-ProductionCheckPendingAssetAuditWarnAfter - time.Minute),
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "asset_audit_backlog", CheckStatusFail) ||
		!hasMessageContaining(report, "asset_audit_backlog", "待审核超过24小时1个") {
		t.Fatalf("expected asset audit backlog failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanAssetCleanupBacklog(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	recentDeletedAt := now.AddDate(0, 0, -ProductionCheckDeletedAssetRetentionDays+1)
	if err := db.Create(&[]model.UserAsset{
		{
			UserID:      10,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    4001,
			Title:       "recent deleted image",
			URL:         "https://cdn.ai-xcx.localprod.com/assets/recent-deleted.png",
			AuditStatus: model.AssetAuditApproved,
			DeletedAt:   &recentDeletedAt,
			CreatedAt:   now.AddDate(0, 0, -ProductionCheckDeletedAssetRetentionDays),
			UpdatedAt:   recentDeletedAt,
		},
		{
			UserID:      10,
			AssetType:   model.AssetTypeImage,
			SourceType:  model.AssetSourceUpload,
			SourceID:    4002,
			Title:       "active image",
			URL:         "https://cdn.ai-xcx.localprod.com/assets/active.png",
			AuditStatus: model.AssetAuditApproved,
			CreatedAt:   now.AddDate(0, 0, -ProductionCheckDeletedAssetRetentionDays-1),
			UpdatedAt:   now,
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "asset_cleanup_backlog", CheckStatusOK) {
		t.Fatalf("expected asset cleanup backlog ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForAssetCleanupBacklogInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	oldDeletedAt := now.AddDate(0, 0, -ProductionCheckDeletedAssetRetentionDays-1)
	if err := db.Create(&model.UserAsset{
		UserID:      10,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceUpload,
		SourceID:    4101,
		Title:       "old deleted image",
		URL:         "https://cdn.ai-xcx.localprod.com/assets/old-deleted.png",
		AuditStatus: model.AssetAuditApproved,
		DeletedAt:   &oldDeletedAt,
		CreatedAt:   oldDeletedAt,
		UpdatedAt:   oldDeletedAt,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "asset_cleanup_backlog", CheckStatusWarn) ||
		!hasMessageContaining(report, "asset_cleanup_backlog", "已删除超过30天的作品1个") {
		t.Fatalf("expected asset cleanup backlog warning, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForAssetCleanupBacklogInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	oldDeletedAt := checkedAt.AddDate(0, 0, -ProductionCheckDeletedAssetRetentionDays-1)
	if err := db.Create(&model.UserAsset{
		UserID:      10,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceUpload,
		SourceID:    4201,
		Title:       "old deleted image",
		URL:         "https://cdn.ai-xcx.localprod.com/assets/old-deleted.png",
		AuditStatus: model.AssetAuditApproved,
		DeletedAt:   &oldDeletedAt,
		CreatedAt:   oldDeletedAt,
		UpdatedAt:   oldDeletedAt,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "asset_cleanup_backlog", CheckStatusFail) ||
		!hasMessageContaining(report, "asset_cleanup_backlog", "已删除超过30天的作品1个") {
		t.Fatalf("expected asset cleanup backlog failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanFeedbackBacklog(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	handledAt := now.Add(-time.Hour)
	if err := db.Create(&[]model.UserFeedback{
		{
			UserID:    10,
			Content:   "recent pending feedback",
			Status:    model.FeedbackStatusPending,
			CreatedAt: now.Add(-time.Hour),
			UpdatedAt: now.Add(-time.Hour),
		},
		{
			UserID:    10,
			Content:   "handled feedback",
			Status:    model.FeedbackStatusHandled,
			HandledAt: &handledAt,
			CreatedAt: now.Add(-72 * time.Hour),
			UpdatedAt: now.Add(-time.Hour),
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "feedback_backlog", CheckStatusOK) {
		t.Fatalf("expected feedback backlog ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForFeedbackBacklogInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	feedback := make([]model.UserFeedback, 0, ProductionCheckPendingFeedbackMaxCount+1)
	feedback = append(feedback, model.UserFeedback{
		UserID:    10,
		Content:   "stale pending feedback",
		Status:    model.FeedbackStatusPending,
		CreatedAt: now.Add(-ProductionCheckPendingFeedbackWarnAfter - time.Minute),
		UpdatedAt: now.Add(-ProductionCheckPendingFeedbackWarnAfter - time.Minute),
	})
	for i := 1; i <= ProductionCheckPendingFeedbackMaxCount; i++ {
		feedback = append(feedback, model.UserFeedback{
			UserID:    10,
			Content:   "recent pending feedback",
			Status:    model.FeedbackStatusPending,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}
	if err := db.Create(&feedback).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "feedback_backlog", CheckStatusWarn) {
		t.Fatalf("expected feedback backlog warning, got %+v", report.Items)
	}
	for _, text := range []string{"待处理超过48小时1条", "待处理总量51条超过50条"} {
		if !hasMessageContaining(report, "feedback_backlog", text) {
			t.Fatalf("expected feedback backlog message containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForFeedbackBacklogInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Create(&model.UserFeedback{
		UserID:    10,
		Content:   "stale pending feedback",
		Status:    model.FeedbackStatusPending,
		CreatedAt: checkedAt.Add(-ProductionCheckPendingFeedbackWarnAfter - time.Minute),
		UpdatedAt: checkedAt.Add(-ProductionCheckPendingFeedbackWarnAfter - time.Minute),
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "feedback_backlog", CheckStatusFail) ||
		!hasMessageContaining(report, "feedback_backlog", "待处理超过48小时1条") {
		t.Fatalf("expected feedback backlog failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsInviteRewardConfig(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "invite_reward_config", CheckStatusOK) {
		t.Fatalf("expected invite reward config ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForRiskyInviteRewardConfigInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Model(&model.InviteRewardRule{}).
		Where("name = ?", "默认邀请奖励").
		Updates(map[string]any{
			"bind_window_days":          60,
			"daily_reward_limit":        0,
			"daily_ip_reward_limit":     80,
			"daily_device_reward_limit": 80,
			"daily_payer_account_limit": 30,
			"block_same_phone":          false,
			"block_same_payer_account":  false,
		}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "invite_reward_config", CheckStatusWarn) {
		t.Fatalf("expected invite reward config warning, got %+v", report.Items)
	}
	for _, text := range []string{"绑定窗口建议在1到30天之间", "未开启同手机号拦截", "未开启同支付账号拦截"} {
		if !hasMessageContaining(report, "invite_reward_config", text) {
			t.Fatalf("expected invite reward config message containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForRiskyInviteRewardConfigInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Model(&model.InviteRewardRule{}).
		Where("name = ?", "默认邀请奖励").
		Update("block_same_phone", false).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "invite_reward_config", CheckStatusFail) ||
		!hasMessageContaining(report, "invite_reward_config", "未开启同手机号拦截") {
		t.Fatalf("expected invite reward config failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanAITaskBacklog(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	startedAt := now.Add(-time.Minute)
	if err := db.Create(&[]model.AITask{
		{
			UserID:       10,
			TaskType:     model.TaskTypeTextGen,
			Status:       model.TaskStatusPending,
			RefundStatus: model.TaskRefundNone,
			CreatedAt:    now.Add(-5 * time.Minute),
			UpdatedAt:    now.Add(-5 * time.Minute),
		},
		{
			UserID:       10,
			TaskType:     model.TaskTypeImageGen,
			Status:       model.TaskStatusProcessing,
			StartedAt:    &startedAt,
			RefundStatus: model.TaskRefundNone,
			CreatedAt:    now.Add(-10 * time.Minute),
			UpdatedAt:    now.Add(-time.Minute),
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_task_backlog", CheckStatusOK) {
		t.Fatalf("expected ai task backlog ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForAITaskBacklogInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	startedAt := now.Add(-ProductionCheckProcessingAITaskWarnAfter - time.Minute)
	if err := db.Create(&[]model.AITask{
		{
			UserID:       10,
			TaskType:     model.TaskTypeTextGen,
			Status:       model.TaskStatusPending,
			RefundStatus: model.TaskRefundNone,
			CreatedAt:    now.Add(-ProductionCheckPendingAITaskWarnAfter - time.Minute),
			UpdatedAt:    now.Add(-ProductionCheckPendingAITaskWarnAfter - time.Minute),
		},
		{
			UserID:       10,
			TaskType:     model.TaskTypeImageGen,
			Status:       model.TaskStatusProcessing,
			StartedAt:    &startedAt,
			RefundStatus: model.TaskRefundNone,
			CreatedAt:    now.Add(-ProductionCheckProcessingAITaskWarnAfter - time.Minute),
			UpdatedAt:    now.Add(-ProductionCheckProcessingAITaskWarnAfter - time.Minute),
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_task_backlog", CheckStatusWarn) {
		t.Fatalf("expected ai task backlog warning, got %+v", report.Items)
	}
	for _, text := range []string{"等待超过30分钟1个", "处理超过2小时1个"} {
		if !hasMessageContaining(report, "ai_task_backlog", text) {
			t.Fatalf("expected ai task backlog message containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForAITaskBacklogInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Create(&model.AITask{
		UserID:       10,
		TaskType:     model.TaskTypeTextGen,
		Status:       model.TaskStatusPending,
		RefundStatus: model.TaskRefundNone,
		CreatedAt:    checkedAt.Add(-ProductionCheckPendingAITaskWarnAfter - time.Minute),
		UpdatedAt:    checkedAt.Add(-ProductionCheckPendingAITaskWarnAfter - time.Minute),
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "ai_task_backlog", CheckStatusFail) ||
		!hasMessageContaining(report, "ai_task_backlog", "等待超过30分钟1个") {
		t.Fatalf("expected ai task backlog failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanAITaskOutputs(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	mediaTask := model.AITask{
		UserID:       10,
		TaskType:     model.TaskTypeImageGen,
		Status:       model.TaskStatusSucceeded,
		OutputAssets: `[1]`,
		ResultURL:    "https://cdn.ai-xcx.localprod.com/media/results/image.png",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := db.Create(&mediaTask).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserAsset{
		UserID:      mediaTask.UserID,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceAITask,
		SourceID:    mediaTask.ID,
		Title:       "AI图片",
		URL:         mediaTask.ResultURL,
		AuditStatus: model.AssetAuditApproved,
		CreatedAt:   now,
		UpdatedAt:   now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	textTask := model.AITask{
		UserID:    10,
		TaskType:  model.TaskTypeTextGen,
		Status:    model.TaskStatusSucceeded,
		ResultURL: "文案结果",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := db.Create(&textTask).Error; err != nil {
		t.Fatal(err)
	}
	seedProviderCallLog(t, db, mediaTask.ID, model.ChannelOfficial, true)
	seedProviderCallLog(t, db, textTask.ID, model.ChannelOfficial, true)
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_task_outputs", CheckStatusOK) {
		t.Fatalf("expected ai task outputs ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForAITaskOutputIssuesInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	tasks := []model.AITask{
		{
			UserID:    10,
			TaskType:  model.TaskTypeImageGen,
			Status:    model.TaskStatusSucceeded,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			UserID:       10,
			TaskType:     model.TaskTypeVideoGen,
			Status:       model.TaskStatusSucceeded,
			OutputAssets: `[]`,
			ResultURL:    "https://cdn.ai-xcx.localprod.com/media/results/video.mp4",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
	}
	if err := db.Create(&tasks).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_task_outputs", CheckStatusWarn) {
		t.Fatalf("expected ai task outputs warning, got %+v", report.Items)
	}
	for _, text := range []string{"成功任务缺结果1个", "成功媒体任务缺outputAssets2个", "成功媒体任务缺作品资产2个"} {
		if !hasMessageContaining(report, "ai_task_outputs", text) {
			t.Fatalf("expected ai task outputs message containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForAITaskOutputIssuesInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Create(&model.AITask{
		UserID:    10,
		TaskType:  model.TaskTypeImageGen,
		Status:    model.TaskStatusSucceeded,
		CreatedAt: checkedAt,
		UpdatedAt: checkedAt,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_task_outputs", CheckStatusFail) ||
		!hasMessageContaining(report, "ai_task_outputs", "成功任务缺结果1个") {
		t.Fatalf("expected ai task outputs production failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanCommerceSuiteIntegrity(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	task := seedProductionCheckCommerceSuiteTask(t, db, 3)
	seedProductionCheckCommerceSuiteAssets(t, db, task, 3)
	seedProductionCheckCommerceSuiteLogs(t, db, task, 3)
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "commerce_suite_integrity", CheckStatusOK) {
		t.Fatalf("expected commerce suite integrity ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForCommerceSuiteIntegrityIssuesInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	task := seedProductionCheckCommerceSuiteTask(t, db, 3)
	task.ResultURL = `{"kind":"commerce_suite","toolCode":"commerce_set","generated":2,"items":[{"index":1,"label":"白底图","url":"https://cdn.ai-xcx.localprod.com/media/commerce/1.png"},{"index":2,"label":"场景图","url":""}]}`
	task.OutputAssets = `[1]`
	if err := db.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckCommerceSuiteAssets(t, db, task, 2)
	seedProductionCheckCommerceSuiteLogs(t, db, task, 1)
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "commerce_suite_integrity", CheckStatusWarn) {
		t.Fatalf("expected commerce suite integrity warning, got %+v", report.Items)
	}
	for _, text := range []string{
		"manifest.items数量2不等于目标3",
		"manifest.generated数量2不等于目标3",
		"outputAssets数量1不等于目标3",
		"作品资产数量2不等于目标3",
		"成功suite_item日志1条不等于目标3",
	} {
		if !hasMessageContaining(report, "commerce_suite_integrity", text) {
			t.Fatalf("expected commerce suite integrity message containing %q, got %+v", text, report.Items)
		}
	}
	if !hasMessageContaining(report, "commerce_suite_integrity", "manifest空图片URL1张") {
		t.Fatalf("expected empty manifest URL warning, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForCommerceSuiteIntegrityIssuesInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	task := seedProductionCheckCommerceSuiteTask(t, db, 3)
	task.ResultURL = "https://cdn.ai-xcx.localprod.com/media/commerce/not-manifest.png"
	if err := db.Save(&task).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckCommerceSuiteAssets(t, db, task, 3)
	seedProductionCheckCommerceSuiteLogs(t, db, task, 3)
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "commerce_suite_integrity", CheckStatusFail) ||
		!hasMessageContaining(report, "commerce_suite_integrity", "resultUrl不是commerce_suite JSON") {
		t.Fatalf("expected commerce suite integrity production failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanAIProviderCallLogs(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	task := model.AITask{
		UserID:    10,
		TaskType:  model.TaskTypeTextGen,
		Status:    model.TaskStatusSucceeded,
		ResultURL: "文案结果",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	seedProviderCallLog(t, db, task.ID, model.ChannelOfficial, true)
	if err := db.Create(&model.ProviderCallLog{
		TaskID:        0,
		ProviderID:    1,
		ChannelType:   model.ChannelMock,
		PointsCharged: 0,
		LatencyMS:     12,
		Success:       true,
		CreatedAt:     now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_provider_call_logs", CheckStatusOK) {
		t.Fatalf("expected ai provider call logs ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForAIProviderCallLogIssuesInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	tasks := []model.AITask{
		{
			UserID:    10,
			TaskType:  model.TaskTypeTextGen,
			Status:    model.TaskStatusSucceeded,
			ResultURL: "文案结果",
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			UserID:       10,
			TaskType:     model.TaskTypeImageGen,
			Status:       model.TaskStatusSucceeded,
			OutputAssets: `[1]`,
			ResultURL:    "https://cdn.ai-xcx.localprod.com/media/results/image.png",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		{
			UserID:    10,
			TaskType:  model.TaskTypeTextGen,
			Status:    model.TaskStatusSucceeded,
			ResultURL: "另一条文案结果",
			CreatedAt: now,
			UpdatedAt: now,
		},
	}
	if err := db.Create(&tasks).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserAsset{
		UserID:      tasks[1].UserID,
		AssetType:   model.AssetTypeImage,
		SourceType:  model.AssetSourceAITask,
		SourceID:    tasks[1].ID,
		Title:       "AI图片",
		URL:         tasks[1].ResultURL,
		AuditStatus: model.AssetAuditApproved,
		CreatedAt:   now,
		UpdatedAt:   now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProviderCallLog(t, db, tasks[1].ID, model.ChannelMock, true)
	if err := db.Create(&model.ProviderCallLog{
		TaskID:        tasks[2].ID,
		ProviderID:    0,
		ChannelType:   "",
		PointsCharged: 1,
		LatencyMS:     20,
		Success:       true,
		CreatedAt:     now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_provider_call_logs", CheckStatusWarn) {
		t.Fatalf("expected ai provider call logs warning, got %+v", report.Items)
	}
	for _, text := range []string{"成功任务缺成功调用日志1个", "成功任务含mock调用日志1个", "成功调用日志缺渠道身份1个"} {
		if !hasMessageContaining(report, "ai_provider_call_logs", text) {
			t.Fatalf("expected ai provider call logs message containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForAIProviderCallLogIssuesInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	task := model.AITask{
		UserID:    10,
		TaskType:  model.TaskTypeTextGen,
		Status:    model.TaskStatusSucceeded,
		ResultURL: "文案结果",
		CreatedAt: checkedAt,
		UpdatedAt: checkedAt,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "ai_provider_call_logs", CheckStatusFail) ||
		!hasMessageContaining(report, "ai_provider_call_logs", "成功任务缺成功调用日志1个") {
		t.Fatalf("expected ai provider call logs production failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanAuditLogRetention(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Create(&model.AdminAuditLog{
		AdminUserID:   1,
		AdminUserName: "admin",
		Action:        "update",
		ResourceType:  "system",
		RequestPath:   "/admin/system",
		RequestMethod: "PUT",
		CreatedAt:     now.AddDate(0, 0, -DefaultAuditRetentionDays+1),
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "audit_log_retention", CheckStatusOK) {
		t.Fatalf("expected audit log retention ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForExpiredAuditLogsInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Create(&model.AdminAuditLog{
		AdminUserID:   1,
		AdminUserName: "admin",
		Action:        "update",
		ResourceType:  "system",
		RequestPath:   "/admin/system",
		RequestMethod: "PUT",
		CreatedAt:     now.AddDate(0, 0, -DefaultAuditRetentionDays-1),
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "audit_log_retention", CheckStatusWarn) ||
		!hasMessageContaining(report, "audit_log_retention", "超过180天保留期的审计日志1条") {
		t.Fatalf("expected audit log retention warning, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForExpiredAuditLogsInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Create(&model.AdminAuditLog{
		AdminUserID:   1,
		AdminUserName: "admin",
		Action:        "update",
		ResourceType:  "system",
		RequestPath:   "/admin/system",
		RequestMethod: "PUT",
		CreatedAt:     checkedAt.AddDate(0, 0, -DefaultAuditRetentionDays-1),
	}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "audit_log_retention", CheckStatusFail) ||
		!hasMessageContaining(report, "audit_log_retention", "超过180天保留期的审计日志1条") {
		t.Fatalf("expected audit log retention failure, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForInvalidSeedContentFieldsInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Model(&model.AppTemplate{}).
		Where("template_key = ?", "poster").
		Update("prompt_template", "").Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "seed_content", CheckStatusWarn) ||
		!hasMessageContaining(report, "seed_content", "模板基础字段缺失1个") {
		t.Fatalf("expected seed content warning, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForInvalidSeedContentFieldsInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Model(&model.VIPPlan{}).
		Where("plan_key = ?", "monthly").
		Update("duration_days", 0).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasCheckStatus(report, "seed_content", CheckStatusFail) ||
		!hasMessageContaining(report, "seed_content", "VIP套餐基础字段缺失1个") {
		t.Fatalf("expected seed content failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsCleanContentMediaURLs(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	cfg.Storage = productionObjectStorageConfig()
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "content_media_urls", CheckStatusOK) {
		t.Fatalf("expected content media url check ok, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForContentMediaURLIssuesInDebug(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Model(&model.AppTool{}).
		Where("tool_key = ?", "text").
		Update("cover_url", "").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.AppTemplate{}).
		Where("template_key = ?", "poster").
		Updates(map[string]any{
			"cover_url":    "http://api.local/uploads/templates/poster-cover.png",
			"preview_urls": `["http://api.local/uploads/templates/poster-preview.png"]`,
		}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "content_media_urls", CheckStatusWarn) {
		t.Fatalf("expected content media url warning, got %+v", report.Items)
	}
	for _, text := range []string{"工具封面缺失1个", "模板封面本地地址1个", "模板预览图本地地址1个"} {
		if !hasMessageContaining(report, "content_media_urls", text) {
			t.Fatalf("expected content media url warning containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckFailsForInvalidContentMediaURLsInProduction(t *testing.T) {
	db := productionCheckDB(t)
	checkedAt := time.Now()
	testedAt := checkedAt.Add(-time.Minute)
	if err := db.Create(&model.AIProvider{
		Name:            "Real",
		Capability:      model.TaskTypeTextGen,
		ChannelType:     model.ChannelOfficial,
		BaseURL:         "https://api.ai-xcx.localprod.com/v1",
		TimeoutMS:       15000,
		HealthStatus:    model.HealthHealthy,
		LastTestAt:      &testedAt,
		LastHealthCheck: &checkedAt,
		Enabled:         true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	if err := db.Model(&model.AppTool{}).
		Where("tool_key = ?", "text").
		Update("cover_url", "http://cdn.ai-xcx.localprod.com/media/tools/text.png").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.AppTemplate{}).
		Where("template_key = ?", "poster").
		Updates(map[string]any{
			"cover_url":    "https://other-cdn.ai-xcx.localprod.com/media/templates/poster-cover.png",
			"preview_urls": "http://cdn.ai-xcx.localprod.com/media/templates/poster-preview.png,https://other-cdn.ai-xcx.localprod.com/media/templates/poster-preview-2.png",
		}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := productionCheckProductionConfig()
	cfg.Storage = productionObjectStorageConfig()
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	for _, text := range []string{
		"工具封面非HTTPS1个",
		"模板预览图非HTTPS1个",
		"工具封面未使用storage.public_url前缀1个",
		"模板封面未使用storage.public_url前缀1个",
		"模板预览图未使用storage.public_url前缀2个",
	} {
		if !hasMessageContaining(report, "content_media_urls", text) {
			t.Fatalf("expected content media url failure containing %q, got %+v", text, report.Items)
		}
	}
}

func TestProductionCheckUsesDynamicAuditLogRetentionSetting(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	now := time.Now()
	if err := db.Create(&model.AdminAuditLog{
		AdminUserID:   1,
		AdminUserName: "admin",
		Action:        "update",
		ResourceType:  "system",
		RequestPath:   "/admin/system",
		RequestMethod: "PUT",
		CreatedAt:     now.AddDate(0, 0, -31),
	}).Error; err != nil {
		t.Fatal(err)
	}
	setting := NewSettingService(db)
	if err := setting.Save(SettingGroupSystem, struct {
		AuditRetentionDays int `json:"auditRetentionDays"`
	}{AuditRetentionDays: 30}, 1, "admin"); err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	report := runProductionCheckWithSettingsAndFakeRedis(cfg, db, setting)
	if !hasCheckStatus(report, "audit_log_retention", CheckStatusWarn) ||
		!hasMessageContaining(report, "audit_log_retention", "超过30天保留期的审计日志1条") {
		t.Fatalf("expected dynamic audit retention warning, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForMissingWechatV3Materials(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	cfg.Payment.Wechat = payment.ProviderConfig{
		Enabled:             true,
		Protocol:            "wechat_v3",
		AppID:               "wx-app",
		Merchant:            "mch-id",
		MchID:               "mch-id",
		NotifyURL:           "https://api.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
		CertificateSerialNo: "merchant-serial",
		APIv3Key:            "12345678901234567890123456789012",
		PlatformSerialNo:    "platform-serial",
	}
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	if !hasMessageContaining(report, "payment_wechat_materials", "商户私钥") {
		t.Fatalf("expected wechat material failure, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsAlipayAppInlineMaterials(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	cfg.Payment.Alipay = payment.ProviderConfig{
		Enabled:              true,
		Protocol:             "alipay_app",
		AppID:                "ali-app",
		Merchant:             "seller-id",
		NotifyURL:            "https://api.ai-xcx.localprod.com/api/v1/pay/alipay/notify",
		PrivateKeyPEM:        testPaymentPrivateKeyPEM,
		PlatformPublicKeyPEM: testPaymentPublicKeyPEM,
	}
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusWarn {
		t.Fatalf("expected warn report from local defaults, got %+v", report)
	}
	if !hasCheckStatus(report, "payment_alipay_protocol", CheckStatusOK) ||
		!hasCheckStatus(report, "payment_alipay_credentials", CheckStatusOK) ||
		!hasCheckStatus(report, "payment_alipay_materials", CheckStatusOK) {
		t.Fatalf("expected alipay official payment checks to pass, got %+v", report.Items)
	}
}

func TestProductionCheckWarnsForPaymentCertificateExpiringSoon(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	cfg.Payment.Wechat = payment.ProviderConfig{
		Enabled:             true,
		Protocol:            "wechat_v3",
		AppID:               "wx-app",
		Merchant:            "mch-id",
		MchID:               "mch-id",
		NotifyURL:           "https://api.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
		CertificateSerialNo: "merchant-serial",
		PrivateKeyPEM:       testPaymentPrivateKeyPEM,
		APIv3Key:            "12345678901234567890123456789012",
		PlatformSerialNo:    "platform-serial",
		PlatformCertPEM:     testPaymentCertificatePEM(t, time.Now().Add(-time.Hour), time.Now().Add(7*24*time.Hour)),
	}
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "payment_wechat_certificate_expiry", CheckStatusWarn) ||
		!hasMessageContaining(report, "payment_wechat_certificate_expiry", "请提前轮换平台证书") {
		t.Fatalf("expected expiring certificate warning, got %+v", report.Items)
	}
}

func TestProductionCheckReadsPaymentCertificateFromPath(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	certPath := t.TempDir() + "/platform-cert.pem"
	if err := os.WriteFile(certPath, []byte(testPaymentCertificatePEM(t, time.Now().Add(-time.Hour), time.Now().Add(90*24*time.Hour))), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := baseProductionCheckConfig("debug")
	cfg.Payment.Alipay = payment.ProviderConfig{
		Enabled:          true,
		Protocol:         "alipay_app",
		AppID:            "ali-app",
		Merchant:         "seller-id",
		NotifyURL:        "https://api.ai-xcx.localprod.com/api/v1/pay/alipay/notify",
		PrivateKeyPEM:    testPaymentPrivateKeyPEM,
		PlatformCertPath: certPath,
	}
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "payment_alipay_certificate_expiry", CheckStatusOK) ||
		!hasMessageContaining(report, "payment_alipay_certificate_expiry", "platform_cert_path") {
		t.Fatalf("expected certificate path expiry check to pass, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForExpiredPaymentCertificateInProduction(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	cfg.Storage = productionObjectStorageConfig()
	cfg.Payment.Alipay = payment.ProviderConfig{
		Enabled:         true,
		Protocol:        "alipay_app",
		AppID:           "ali-app",
		Merchant:        "seller-id",
		NotifyURL:       "https://api.ai-xcx.localprod.com/api/v1/pay/alipay/notify",
		PrivateKeyPEM:   testPaymentPrivateKeyPEM,
		PlatformCertPEM: testPaymentCertificatePEM(t, time.Now().Add(-48*time.Hour), time.Now().Add(-time.Hour)),
	}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "payment_alipay_certificate_expiry", CheckStatusFail) ||
		!hasMessageContaining(report, "payment_alipay_certificate_expiry", "证书已过期") {
		t.Fatalf("expected expired certificate failure, got %+v", report.Items)
	}
}

func TestProductionCheckSkipsPaymentCertificateExpiryForPlatformPublicKey(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	cfg.Payment.Wechat = payment.ProviderConfig{
		Enabled:              true,
		Protocol:             "wechat_v3",
		AppID:                "wx-app",
		Merchant:             "mch-id",
		MchID:                "mch-id",
		NotifyURL:            "https://api.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
		CertificateSerialNo:  "merchant-serial",
		PrivateKeyPEM:        testPaymentPrivateKeyPEM,
		APIv3Key:             "12345678901234567890123456789012",
		PlatformSerialNo:     "platform-public-key-serial",
		PlatformPublicKeyPEM: testPaymentPublicKeyPEM,
	}
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "payment_wechat_certificate_expiry", CheckStatusOK) ||
		!hasMessageContaining(report, "payment_wechat_certificate_expiry", "当前使用平台公钥验签") {
		t.Fatalf("expected platform public key certificate expiry skip, got %+v", report.Items)
	}
}

func TestProductionCheckAcceptsProductionObjectStorageRuntime(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := baseProductionCheckConfig("debug")
	cfg.Storage = productionObjectStorageConfig()
	report := runProductionCheckWithFakeRedis(cfg, db)
	if !hasCheckStatus(report, "storage", CheckStatusOK) {
		t.Fatalf("expected storage ok, got %+v", report.Items)
	}
}

func TestProductionCheckFailsForInvalidProductionObjectStorageRuntime(t *testing.T) {
	db := productionCheckDB(t)
	seedProductionCheckReadyData(t, db)
	createProductionCheckUser(t, db, "admin", "changed-admin-password", "1")
	cfg := productionCheckProductionConfig()
	cfg.Storage = config.StorageConfig{
		Driver:                "s3",
		Endpoint:              "http://s3.ai-xcx.localprod.com",
		Bucket:                "media",
		Region:                "us-east-1",
		AccessKey:             "AKIDLOCALPROD",
		SecretKey:             "secret-key",
		PublicURL:             "http://cdn.ai-xcx.localprod.com/media",
		PresignExpiresSeconds: 7200,
		MaxImageSizeBytes:     60 * 1024 * 1024,
		MaxVideoSizeBytes:     600 * 1024 * 1024,
	}
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	report := runProductionCheckWithFakeRedis(cfg, db)
	if report.Status != CheckStatusFail {
		t.Fatalf("expected fail report, got %+v", report)
	}
	for _, text := range []string{
		"storage.endpoint生产环境必须使用HTTPS",
		"storage.public_url生产环境必须使用HTTPS",
		"storage.presign_expires_seconds生产建议在1到3600之间",
		"storage.max_image_size_bytes生产建议在1到52428800之间",
		"storage.max_video_size_bytes生产建议在1到524288000之间",
		"storage.lifecycle_enabled生产环境必须开启",
		"storage.lifecycle_retention_days生产建议不少于30天",
	} {
		if !hasMessageContaining(report, "storage", text) {
			t.Fatalf("expected storage failure containing %q, got %+v", text, report.Items)
		}
	}
}

func productionCheckDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Role{}, &model.UserRole{}, &model.Menu{}, &model.MenuButton{}, &model.RoleMenu{}, &model.RoleButton{}, &model.AppUser{}, &model.AppUserAuth{}, &model.AIProvider{}, &model.AITask{}, &model.ProviderCallLog{}, &model.UserAsset{}, &model.UserFeedback{}, &model.UserNotification{}, &model.UserMembership{}, &model.UserPointsAccount{}, &model.UserPointsLedger{}, &model.AdminAuditLog{}, &model.InviteRewardRule{}, &model.AppTool{}, &model.AppTemplate{}, &model.VIPPlan{}, &model.VIPOrder{}, &model.SystemSetting{}, &model.SystemSettingAudit{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func productionCheckDBWithoutLastTestAt(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE ai_providers (
		id integer primary key autoincrement,
		name text,
		capability text,
		channel_type text,
		base_url text,
		timeout_ms integer,
		rate_limit_qps real,
		secret_ref text,
		config_json text,
		health_status text,
		last_health_check datetime,
		enabled boolean,
		created_at datetime,
		updated_at datetime
	)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Role{}, &model.UserRole{}, &model.Menu{}, &model.MenuButton{}, &model.RoleMenu{}, &model.RoleButton{}, &model.AppUser{}, &model.AppUserAuth{}, &model.AITask{}, &model.ProviderCallLog{}, &model.UserAsset{}, &model.UserFeedback{}, &model.UserNotification{}, &model.UserMembership{}, &model.UserPointsAccount{}, &model.UserPointsLedger{}, &model.AdminAuditLog{}, &model.InviteRewardRule{}, &model.AppTool{}, &model.AppTemplate{}, &model.VIPPlan{}, &model.VIPOrder{}, &model.SystemSetting{}, &model.SystemSettingAudit{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func createProductionCheckUser(t *testing.T, db *gorm.DB, username string, password string, status string) model.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	user := model.User{Username: username, Password: string(hash), Status: statusPtr(status)}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	grantProductionCheckAdminRBAC(t, db, user.ID)
	return user
}

func grantProductionCheckAdminRBAC(t *testing.T, db *gorm.DB, userID uint) {
	t.Helper()
	role := model.Role{RoleName: "管理员", RoleCode: "R_TEST_ADMIN", Status: statusPtr("1")}
	if err := db.Where("role_code = ?", role.RoleCode).FirstOrCreate(&role, role).Error; err != nil {
		t.Fatal(err)
	}
	if err := SeedSystemMenus(db); err != nil {
		t.Fatal(err)
	}
	if err := db.FirstOrCreate(&model.UserRole{UserID: userID, RoleID: role.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := grantProductionCheckRoleAllMenusAndButtons(db, role.ID); err != nil {
		t.Fatal(err)
	}
}

func grantProductionCheckRoleAllMenusAndButtons(db *gorm.DB, roleID uint) error {
	var menus []model.Menu
	if err := db.Find(&menus).Error; err != nil {
		return err
	}
	for _, menu := range menus {
		if err := db.FirstOrCreate(&model.RoleMenu{RoleID: roleID, MenuID: menu.ID}).Error; err != nil {
			return err
		}
	}
	var buttons []model.MenuButton
	if err := db.Find(&buttons).Error; err != nil {
		return err
	}
	for _, button := range buttons {
		if err := db.FirstOrCreate(&model.RoleButton{RoleID: roleID, MenuID: button.MenuID, ButtonCode: button.Code}).Error; err != nil {
			return err
		}
	}
	return nil
}

func statusPtr(status string) *string {
	if status == "" {
		return nil
	}
	return &status
}

func stringPtr(value string) *string {
	return &value
}

func seedProductionCheckReadyData(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := db.Create(&model.AIProvider{Name: "Mock", Capability: model.TaskTypeTextGen, ChannelType: model.ChannelMock, Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}
	seedProductionCheckContent(t, db)
}

func seedMockAppUserAuth(t *testing.T, db *gorm.DB) {
	t.Helper()
	user := model.AppUser{
		ID:     AppUserIDBase,
		OpenID: "mock_local",
		Status: model.AppUserStatusEnabled,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AppUserAuth{
		UserID:         user.ID,
		Provider:       model.AppAuthProviderMock,
		ProviderUserID: user.OpenID,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

func seedMockPaidAndRefundedOrders(t *testing.T, db *gorm.DB) {
	t.Helper()
	now := time.Now()
	orders := []model.VIPOrder{
		{
			OrderNo:       "VIPMOCKPAID",
			UserID:        10,
			PlanID:        1,
			PayChannel:    payment.ChannelMock,
			AmountCents:   6800,
			Status:        model.VIPOrderStatusPaid,
			TransactionID: "mock_VIPMOCKPAID",
			RefundStatus:  model.VIPRefundStatusNone,
			PaidAt:        &now,
			CreatedAt:     now,
			UpdatedAt:     now,
		},
		{
			OrderNo:       "VIPMOCKREFUNDED",
			UserID:        10,
			PlanID:        1,
			PayChannel:    payment.ChannelMock,
			AmountCents:   6800,
			Status:        model.VIPOrderStatusPaid,
			TransactionID: "mock_VIPMOCKREFUNDED",
			RefundStatus:  model.VIPRefundStatusRefunded,
			RefundNo:      "RFVIPMOCKREFUNDED",
			RefundID:      "mock-refund-1",
			RefundAmount:  6800,
			PaidAt:        &now,
			RefundedAt:    &now,
			CreatedAt:     now,
			UpdatedAt:     now,
		},
		{
			OrderNo:      "VIPMOCKPENDING",
			UserID:       10,
			PlanID:       1,
			PayChannel:   payment.ChannelMock,
			AmountCents:  6800,
			Status:       model.VIPOrderStatusPending,
			RefundStatus: model.VIPRefundStatusNone,
			CreatedAt:    now,
			UpdatedAt:    now,
		},
	}
	if err := db.Create(&orders).Error; err != nil {
		t.Fatal(err)
	}
}

func seedProviderCallLog(t *testing.T, db *gorm.DB, taskID uint, channelType string, success bool) model.ProviderCallLog {
	t.Helper()
	log := model.ProviderCallLog{
		TaskID:        taskID,
		ProviderID:    1,
		ChannelType:   channelType,
		PointsCharged: 1,
		LatencyMS:     20,
		Success:       success,
		CreatedAt:     time.Now(),
	}
	if err := db.Create(&log).Error; err != nil {
		t.Fatal(err)
	}
	return log
}

func seedProductionCheckCommerceSuiteTask(t *testing.T, db *gorm.DB, outputCount int) model.AITask {
	t.Helper()
	if outputCount <= 0 {
		outputCount = 3
	}
	items := make([]map[string]any, 0, outputCount)
	for i := 0; i < outputCount; i++ {
		items = append(items, map[string]any{
			"index": i + 1,
			"label": "套图",
			"url":   "https://cdn.ai-xcx.localprod.com/media/commerce/" + strconv.Itoa(i+1) + ".png",
		})
	}
	manifest, _ := json.Marshal(map[string]any{
		"kind":      "commerce_suite",
		"toolCode":  "commerce_set",
		"ratio":     "1:1",
		"generated": outputCount,
		"items":     items,
	})
	outputAssets := make([]uint, 0, outputCount)
	for i := 0; i < outputCount; i++ {
		outputAssets = append(outputAssets, uint(i+1))
	}
	outputAssetsJSON, _ := json.Marshal(outputAssets)
	task := model.AITask{
		UserID:       10,
		TaskType:     model.TaskTypeImageGen,
		ToolCode:     "commerce_set",
		ProviderID:   1,
		Status:       model.TaskStatusSucceeded,
		InputParams:  `{"prompt":"生成商品套图","toolCode":"commerce_set","ratio":"1:1","outputCount":3,"structure":[{"key":"white","label":"白底图","count":1},{"key":"scene","label":"场景图","count":2}]}`,
		OutputAssets: string(outputAssetsJSON),
		ResultURL:    string(manifest),
		CostPoints:   30,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if outputCount != 3 {
		task.InputParams = `{"prompt":"生成商品套图","toolCode":"commerce_set","ratio":"1:1","outputCount":` + strconv.Itoa(outputCount) + `,"structure":[{"key":"suite","label":"套图","count":` + strconv.Itoa(outputCount) + `}]}`
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	return task
}

func seedProductionCheckCommerceSuiteAssets(t *testing.T, db *gorm.DB, task model.AITask, count int) {
	t.Helper()
	assets := make([]model.UserAsset, 0, count)
	for i := 0; i < count; i++ {
		sourceType := model.AssetSourceAITask
		sourceID := task.ID
		if i > 0 {
			sourceType = model.AssetSourceAITaskSuite
			sourceID = task.ID*1000 + uint(i+1)
		}
		assets = append(assets, model.UserAsset{
			UserID:      task.UserID,
			AssetType:   model.AssetTypeImage,
			SourceType:  sourceType,
			SourceID:    sourceID,
			Title:       "电商套图-" + strconv.Itoa(i+1),
			URL:         "https://cdn.ai-xcx.localprod.com/media/commerce/" + strconv.Itoa(i+1) + ".png",
			ThumbURL:    "https://cdn.ai-xcx.localprod.com/media/commerce/" + strconv.Itoa(i+1) + ".png",
			Visibility:  model.AssetVisibilityPrivate,
			AuditStatus: model.AssetAuditPending,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		})
	}
	if len(assets) > 0 {
		if err := db.Create(&assets).Error; err != nil {
			t.Fatal(err)
		}
	}
}

func seedProductionCheckCommerceSuiteLogs(t *testing.T, db *gorm.DB, task model.AITask, suiteCount int) {
	t.Helper()
	logs := make([]model.ProviderCallLog, 0, suiteCount+1)
	for i := 0; i < suiteCount; i++ {
		logs = append(logs, model.ProviderCallLog{
			TaskID:        task.ID,
			ProviderID:    1,
			CallType:      model.ProviderCallTypeSuiteItem,
			ResultURL:     "https://cdn.ai-xcx.localprod.com/media/commerce/" + strconv.Itoa(i+1) + ".png",
			SuiteIndex:    i + 1,
			SuiteTotal:    suiteCount,
			SuiteKey:      "suite",
			SuiteLabel:    "套图",
			ChannelType:   model.ChannelOfficial,
			ActualCost:    0.01,
			PointsCharged: 0,
			LatencyMS:     1000,
			Success:       true,
			CreatedAt:     time.Now(),
		})
	}
	logs = append(logs, model.ProviderCallLog{
		TaskID:         task.ID,
		ProviderID:     1,
		ProviderTaskID: "provider-suite-task",
		CallType:       model.ProviderCallTypeTaskSummary,
		ChannelType:    model.ChannelOfficial,
		PointsCharged:  task.CostPoints,
		LatencyMS:      3000,
		Success:        true,
		CreatedAt:      time.Now(),
	})
	if err := db.Create(&logs).Error; err != nil {
		t.Fatal(err)
	}
}

func seedPointsAccountAnomalies(t *testing.T, db *gorm.DB) {
	t.Helper()
	now := time.Now()
	accounts := []model.UserPointsAccount{
		{UserID: 2001, Balance: -10, Frozen: 0, CreatedAt: now, UpdatedAt: now},
		{UserID: 2002, Balance: 50, Frozen: 5, CreatedAt: now, UpdatedAt: now},
		{UserID: 2003, Balance: 100, Frozen: 0, CreatedAt: now, UpdatedAt: now},
	}
	if err := db.Create(&accounts).Error; err != nil {
		t.Fatal(err)
	}
	ledgers := []model.UserPointsLedger{
		{
			UserID:       2001,
			BizType:      PointsBizManual,
			BizID:        "negative",
			ChangeAmount: -10,
			BalanceAfter: -10,
			Remark:       "负余额测试",
			CreatedAt:    now,
		},
		{
			UserID:       2002,
			BizType:      PointsBizManual,
			BizID:        "frozen",
			ChangeAmount: 50,
			BalanceAfter: 50,
			Remark:       "冻结余额测试",
			CreatedAt:    now,
		},
		{
			UserID:       2003,
			BizType:      PointsBizManual,
			BizID:        "drift",
			ChangeAmount: 1500,
			BalanceAfter: 90,
			Remark:       "余额漂移和大额变动测试",
			CreatedAt:    now,
		},
	}
	if err := db.Create(&ledgers).Error; err != nil {
		t.Fatal(err)
	}
}

func seedProductionCheckContent(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := db.Create(&model.AppTool{
		ToolKey:      "text",
		Label:        "文案",
		CoverURL:     "https://cdn.ai-xcx.localprod.com/media/tools/text.png",
		Type:         model.TaskTypeTextGen,
		ParamsSchema: `{"prompt":{"type":"string","required":true}}`,
		Status:       model.ContentStatusEnabled,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AppTemplate{
		TemplateKey:    "poster",
		Title:          "海报",
		CoverURL:       "https://cdn.ai-xcx.localprod.com/media/templates/poster-cover.png",
		PreviewURLs:    "https://cdn.ai-xcx.localprod.com/media/templates/poster-preview.png",
		TaskType:       model.TaskTypeImageGen,
		PromptTemplate: "生成海报：{{prompt}}",
		Status:         model.ContentStatusEnabled,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.VIPPlan{
		PlanKey:      "monthly",
		Name:         "月卡",
		MemberType:   "vip",
		PriceCents:   990,
		DurationDays: 31,
		Status:       model.ContentStatusEnabled,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.InviteRewardRule{
		Name:                   "默认邀请奖励",
		RewardPoints:           30,
		BindWindowDays:         defaultInviteRewardBindWindowDays,
		DailyRewardLimit:       defaultInviteRewardDailyLimit,
		DailyIPRewardLimit:     defaultInviteRewardDailyIPLimit,
		DailyDeviceRewardLimit: defaultInviteRewardDailyDeviceLimit,
		DailyPayerAccountLimit: defaultInviteRewardDailyPayerLimit,
		BlockSamePhone:         true,
		BlockSamePayerAccount:  true,
		Enabled:                true,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

func productionCheckProductionConfig() config.Config {
	cfg := baseProductionCheckConfig("production")
	cfg.MySQL.DSN = "app:secret@tcp(mysql.internal:3306)/ai_xcx_admin?charset=utf8mb4&parseTime=True&loc=Local"
	cfg.JWT.Secret = "abcdefghijklmnopqrstuvwxyz123456"
	cfg.WechatMiniApp = config.WechatMiniAppConfig{
		AppID:           "wx-app",
		Secret:          "wx-secret",
		AllowMockLogin:  false,
		RequestDomains:  []string{"https://api.ai-xcx.localprod.com"},
		UploadDomains:   []string{"https://upload.ai-xcx.localprod.com"},
		DownloadDomains: []string{"https://cdn.ai-xcx.localprod.com"},
		SocketDomains:   []string{"wss://socket.ai-xcx.localprod.com"},
	}
	return cfg
}

func baseProductionCheckConfig(mode string) config.Config {
	return config.Config{
		Server:        config.ServerConfig{Mode: mode},
		Redis:         config.RedisConfig{Addr: "127.0.0.1:6379"},
		JWT:           config.JWTConfig{Secret: config.DefaultJWTSecret, ExpireHour: 24},
		Storage:       config.StorageConfig{Driver: "local", MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
		WechatMiniApp: config.WechatMiniAppConfig{AllowMockLogin: true},
	}
}

func productionObjectStorageConfig() config.StorageConfig {
	return config.StorageConfig{
		Driver:                 "s3",
		Endpoint:               "https://s3.ai-xcx.localprod.com",
		Bucket:                 "media",
		Region:                 "us-east-1",
		AccessKey:              "AKIDLOCALPROD",
		SecretKey:              "secret-key",
		PublicURL:              "https://cdn.ai-xcx.localprod.com/media",
		PresignExpiresSeconds:  900,
		MaxImageSizeBytes:      10 * 1024 * 1024,
		MaxVideoSizeBytes:      100 * 1024 * 1024,
		LifecycleEnabled:       true,
		LifecycleRetentionDays: 30,
	}
}

func runProductionCheckWithFakeRedis(cfg config.Config, db *gorm.DB) ProductionCheckReport {
	svc := NewProductionCheckService(cfg, db)
	svc.redisPing = func(context.Context, config.RedisConfig) error { return nil }
	return svc.Run(context.Background())
}

func runProductionCheckWithSettingsAndFakeRedis(cfg config.Config, db *gorm.DB, setting *SettingService) ProductionCheckReport {
	svc := NewProductionCheckServiceWithSettings(cfg, db, setting)
	svc.redisPing = func(context.Context, config.RedisConfig) error { return nil }
	return svc.Run(context.Background())
}

const testPaymentPrivateKeyPEM = "-----BEGIN PRIVATE KEY-----\nTEST\n-----END PRIVATE KEY-----"
const testPaymentPublicKeyPEM = "-----BEGIN PUBLIC KEY-----\nTEST\n-----END PUBLIC KEY-----"

func testPaymentCertificatePEM(t *testing.T, notBefore time.Time, notAfter time.Time) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject: pkix.Name{
			CommonName: "AI XCX Payment Platform Test",
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func hasCheckStatus(report ProductionCheckReport, key string, status string) bool {
	for _, item := range report.Items {
		if item.Key == key && item.Status == status {
			return true
		}
	}
	return false
}

func hasMessageContaining(report ProductionCheckReport, key string, text string) bool {
	for _, item := range report.Items {
		if item.Key == key && strings.Contains(item.Message, text) {
			return true
		}
	}
	return false
}
