package config

import (
	"os"
	"strings"
	"testing"

	"ai-xcx-admin/internal/payment"
)

const testPrivateKeyPEM = "-----BEGIN PRIVATE KEY-----\nTEST\n-----END PRIVATE KEY-----"
const testPublicKeyPEM = "-----BEGIN PUBLIC KEY-----\nTEST\n-----END PUBLIC KEY-----"

func TestValidateRuntimeAllowsLocalDefaultsInDebug(t *testing.T) {
	cfg := Config{
		Server:  ServerConfig{Mode: "debug"},
		JWT:     JWTConfig{Secret: DefaultJWTSecret, ExpireHour: 24},
		Storage: StorageConfig{MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
	}
	if err := cfg.ValidateRuntime(); err != nil {
		t.Fatalf("ValidateRuntime() error = %v", err)
	}
}

func TestValidateRuntimeRejectsDefaultSecretInProduction(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := Config{
		Server:  ServerConfig{Mode: "production"},
		JWT:     JWTConfig{Secret: DefaultJWTSecret, ExpireHour: 24},
		Storage: StorageConfig{MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
	}
	err := cfg.ValidateRuntime()
	if err == nil || !strings.Contains(err.Error(), "jwt.secret") {
		t.Fatalf("ValidateRuntime() expected jwt.secret error, got %v", err)
	}
}

func TestValidateRuntimeRequiresProviderSecretInProduction(t *testing.T) {
	old := os.Getenv("AI_PROVIDER_SECRET")
	_ = os.Unsetenv("AI_PROVIDER_SECRET")
	t.Cleanup(func() { _ = os.Setenv("AI_PROVIDER_SECRET", old) })
	cfg := Config{
		Server:  ServerConfig{Mode: "release"},
		JWT:     JWTConfig{Secret: "abcdefghijklmnopqrstuvwxyz123456", ExpireHour: 24},
		Storage: StorageConfig{MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
	}
	err := cfg.ValidateRuntime()
	if err == nil || !strings.Contains(err.Error(), "AI_PROVIDER_SECRET") {
		t.Fatalf("ValidateRuntime() expected AI_PROVIDER_SECRET error, got %v", err)
	}
}

func TestValidateRuntimeRequiresLongProviderSecretInProduction(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "short-secret")
	cfg := productionBaseConfig()
	err := cfg.ValidateRuntime()
	if err == nil || !strings.Contains(err.Error(), "AI_PROVIDER_SECRET长度必须不少于32位") {
		t.Fatalf("ValidateRuntime() expected AI_PROVIDER_SECRET length error, got %v", err)
	}
}

func TestValidateRuntimeRequiresMySQLAndRedisInProduction(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := productionBaseConfig()
	cfg.MySQL.DSN = ""
	cfg.Redis.Addr = ""
	cfg.Redis.DB = -1
	err := cfg.ValidateRuntime()
	if err == nil ||
		!strings.Contains(err.Error(), "mysql.dsn") ||
		!strings.Contains(err.Error(), "redis.addr") ||
		!strings.Contains(err.Error(), "redis.db") {
		t.Fatalf("ValidateRuntime() expected mysql/redis errors, got %v", err)
	}
}

func TestValidateRuntimeRequiresProductionMySQLDSNOptions(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := productionBaseConfig()
	cfg.MySQL.DSN = "app:secret@tcp(mysql.internal:3306)/ai_xcx_admin"
	err := cfg.ValidateRuntime()
	if err == nil ||
		!strings.Contains(err.Error(), "charset=utf8mb4") ||
		!strings.Contains(err.Error(), "parseTime=True") ||
		!strings.Contains(err.Error(), "loc=Local") {
		t.Fatalf("ValidateRuntime() expected mysql dsn option errors, got %v", err)
	}
}

func TestValidateRuntimeRequiresProductionMiniappDomains(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := productionBaseConfig()
	cfg.WechatMiniApp.RequestDomains = nil
	cfg.WechatMiniApp.UploadDomains = nil
	cfg.WechatMiniApp.DownloadDomains = nil
	err := cfg.ValidateRuntime()
	if err == nil ||
		!strings.Contains(err.Error(), "wechat_miniapp.request_domains不能为空") ||
		!strings.Contains(err.Error(), "wechat_miniapp.upload_domains不能为空") ||
		!strings.Contains(err.Error(), "wechat_miniapp.download_domains不能为空") {
		t.Fatalf("ValidateRuntime() expected miniapp domain errors, got %v", err)
	}
}

func TestValidateRuntimeRejectsInvalidProductionMiniappDomains(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := productionBaseConfig()
	cfg.WechatMiniApp.RequestDomains = []string{"http://api.ai-xcx.localprod.com"}
	cfg.WechatMiniApp.UploadDomains = []string{"https://127.0.0.1"}
	cfg.WechatMiniApp.DownloadDomains = []string{"https://cdn.example.com"}
	cfg.WechatMiniApp.SocketDomains = []string{"https://socket.ai-xcx.localprod.com", "wss://socket.example.com"}
	err := cfg.ValidateRuntime()
	if err == nil ||
		!strings.Contains(err.Error(), "wechat_miniapp.request_domains必须是HTTPS公网地址") ||
		!strings.Contains(err.Error(), "wechat_miniapp.upload_domains必须是HTTPS公网地址") ||
		!strings.Contains(err.Error(), "wechat_miniapp.download_domains不能使用示例或占位域名") ||
		!strings.Contains(err.Error(), "wechat_miniapp.socket_domains必须使用 WSS 地址") ||
		!strings.Contains(err.Error(), "wechat_miniapp.socket_domains不能使用示例或占位域名") {
		t.Fatalf("ValidateRuntime() expected invalid miniapp domain errors, got %v", err)
	}
}

func TestValidateRuntimeRejectsInvalidProductionMySQLDSN(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := productionBaseConfig()
	cfg.MySQL.DSN = "%"
	err := cfg.ValidateRuntime()
	if err == nil || !strings.Contains(err.Error(), "mysql.dsn格式无效") {
		t.Fatalf("ValidateRuntime() expected mysql dsn format error, got %v", err)
	}
}

func TestValidateRuntimeValidatesTrustedProxies(t *testing.T) {
	cfg := Config{
		Server:  ServerConfig{Mode: "debug", TrustedProxies: []string{"127.0.0.1", "10.0.0.0/8", "::1"}},
		JWT:     JWTConfig{Secret: DefaultJWTSecret, ExpireHour: 24},
		Storage: StorageConfig{MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
	}
	if err := cfg.ValidateRuntime(); err != nil {
		t.Fatalf("ValidateRuntime() error = %v", err)
	}

	cfg.Server.TrustedProxies = []string{"0.0.0.0/0", "not-a-proxy"}
	err := cfg.ValidateRuntime()
	if err == nil ||
		!strings.Contains(err.Error(), "server.trusted_proxies不能信任全网代理") ||
		!strings.Contains(err.Error(), "server.trusted_proxies包含无效IP或CIDR") {
		t.Fatalf("ValidateRuntime() expected trusted proxy errors, got %v", err)
	}
}

func TestValidateRuntimeValidatesAllowedOrigins(t *testing.T) {
	cfg := Config{
		Server:  ServerConfig{Mode: "debug", AllowedOrigins: []string{"*", "http://localhost:9527"}},
		JWT:     JWTConfig{Secret: DefaultJWTSecret, ExpireHour: 24},
		Storage: StorageConfig{MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
	}
	if err := cfg.ValidateRuntime(); err != nil {
		t.Fatalf("ValidateRuntime() error = %v", err)
	}

	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg = productionBaseConfig()
	cfg.Server.AllowedOrigins = []string{
		"*",
		"http://admin.ai-xcx.localprod.com",
		"https://localhost:9527",
		"https://admin.example.com",
		"https://admin.ai-xcx.localprod.com/path",
	}
	err := cfg.ValidateRuntime()
	if err == nil ||
		!strings.Contains(err.Error(), "生产环境server.allowed_origins不能包含*") ||
		!strings.Contains(err.Error(), "生产环境server.allowed_origins必须使用HTTPS") ||
		!strings.Contains(err.Error(), "生产环境server.allowed_origins必须是公网Origin") ||
		!strings.Contains(err.Error(), "生产环境server.allowed_origins不能使用示例或占位域名") ||
		!strings.Contains(err.Error(), "server.allowed_origins包含无效Origin") {
		t.Fatalf("ValidateRuntime() expected allowed origin errors, got %v", err)
	}
}

func TestValidateRuntimeRequiresWechatMiniAppConfigInProduction(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := Config{
		Server:        ServerConfig{Mode: "release"},
		JWT:           JWTConfig{Secret: "abcdefghijklmnopqrstuvwxyz123456", ExpireHour: 24},
		Storage:       StorageConfig{MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
		WechatMiniApp: WechatMiniAppConfig{AllowMockLogin: true},
	}
	err := cfg.ValidateRuntime()
	if err == nil ||
		!strings.Contains(err.Error(), "wechat_miniapp.allow_mock_login") ||
		!strings.Contains(err.Error(), "wechat_miniapp.app_id") ||
		!strings.Contains(err.Error(), "wechat_miniapp.secret") {
		t.Fatalf("ValidateRuntime() expected wechat_miniapp errors, got %v", err)
	}
}

func TestValidateRuntimeRequiresEnabledPaymentCredentials(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := Config{
		Server:  ServerConfig{Mode: "prod"},
		JWT:     JWTConfig{Secret: "abcdefghijklmnopqrstuvwxyz123456", ExpireHour: 24},
		Storage: StorageConfig{MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
		Payment: payment.Config{
			Wechat: payment.ProviderConfig{Enabled: true},
		},
	}
	err := cfg.ValidateRuntime()
	if err == nil || !strings.Contains(err.Error(), "payment.wechat") {
		t.Fatalf("ValidateRuntime() expected payment.wechat error, got %v", err)
	}
}

func TestValidateRuntimeRejectsUnsignedDevPaymentNotifyInProduction(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := Config{
		Server:  ServerConfig{Mode: "prod"},
		JWT:     JWTConfig{Secret: "abcdefghijklmnopqrstuvwxyz123456", ExpireHour: 24},
		Storage: StorageConfig{MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
		Payment: payment.Config{
			Wechat: payment.ProviderConfig{
				Enabled:                true,
				AppID:                  "wx-app-id",
				Merchant:               "merchant-id",
				Secret:                 "payment-secret",
				NotifyURL:              "/api/v1/pay/wechat/notify",
				AllowUnsignedDevNotify: true,
			},
		},
	}
	err := cfg.ValidateRuntime()
	if err == nil || !strings.Contains(err.Error(), "allow_unsigned_dev_notify") {
		t.Fatalf("ValidateRuntime() expected allow_unsigned_dev_notify error, got %v", err)
	}
}

func TestValidateRuntimeRejectsSignedJSONPaymentProtocolInProduction(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := productionBaseConfig()
	cfg.Payment.Wechat = payment.ProviderConfig{
		Enabled:                true,
		Protocol:               "signed_json",
		AppID:                  "wx-app-id",
		Merchant:               "merchant-id",
		Secret:                 "payment-secret",
		NotifyURL:              "https://api.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
		NotifyToleranceSeconds: 300,
	}
	err := cfg.ValidateRuntime()
	if err == nil || !strings.Contains(err.Error(), "payment.wechat.protocol必须为wechat_v3") {
		t.Fatalf("ValidateRuntime() expected wechat protocol error, got %v", err)
	}

	cfg = productionBaseConfig()
	cfg.Payment.Alipay = payment.ProviderConfig{
		Enabled:                true,
		Protocol:               "signed_json",
		AppID:                  "ali-app-id",
		Merchant:               "seller-id",
		Secret:                 "payment-secret",
		NotifyURL:              "https://api.ai-xcx.localprod.com/api/v1/pay/alipay/notify",
		NotifyToleranceSeconds: 300,
	}
	err = cfg.ValidateRuntime()
	if err == nil || !strings.Contains(err.Error(), "payment.alipay.protocol必须为alipay_app") {
		t.Fatalf("ValidateRuntime() expected alipay protocol error, got %v", err)
	}
}

func TestValidateRuntimeRejectsNonPublicPaymentNotifyURLInProduction(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	for _, notifyURL := range []string{
		"http://api.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
		"https://localhost/api/v1/pay/wechat/notify",
		"https://127.0.0.1/api/v1/pay/wechat/notify",
		"https://10.0.0.8/api/v1/pay/wechat/notify",
	} {
		cfg := productionBaseConfig()
		cfg.Payment.Wechat = payment.ProviderConfig{
			Enabled:                true,
			Protocol:               "wechat_v3",
			AppID:                  "wx-app-id",
			Merchant:               "mch-id",
			MchID:                  "mch-id",
			NotifyURL:              notifyURL,
			CertificateSerialNo:    "merchant-serial",
			PrivateKeyPEM:          testPrivateKeyPEM,
			APIv3Key:               "12345678901234567890123456789012",
			PlatformPublicKeyPEM:   testPublicKeyPEM,
			NotifyToleranceSeconds: 300,
		}
		err := cfg.ValidateRuntime()
		if err == nil || !strings.Contains(err.Error(), "payment.wechat.notify_url必须是HTTPS公网地址") {
			t.Fatalf("ValidateRuntime() expected notify_url error for %s, got %v", notifyURL, err)
		}
	}
}

func TestValidateRuntimeRejectsNonPublicProductionGatewayURLs(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	for _, tt := range []struct {
		name     string
		mutate   func(*Config)
		expected string
	}{
		{
			name: "wechat code2session http",
			mutate: func(cfg *Config) {
				cfg.WechatMiniApp.Code2SessionURL = "http://api.weixin.qq.com/sns/jscode2session"
			},
			expected: "wechat_miniapp.code2session_url必须是HTTPS公网地址",
		},
		{
			name: "wechat payment base url localhost",
			mutate: func(cfg *Config) {
				cfg.Payment.Wechat = validWechatV3PaymentConfig()
				cfg.Payment.Wechat.BaseURL = "https://127.0.0.1"
			},
			expected: "payment.wechat.base_url必须是HTTPS公网地址",
		},
		{
			name: "alipay gateway placeholder",
			mutate: func(cfg *Config) {
				cfg.Payment.Alipay = validAlipayAppPaymentConfig()
				cfg.Payment.Alipay.BaseURL = "https://openapi.example.com/gateway.do"
			},
			expected: "payment.alipay.base_url不能使用示例或占位域名",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := productionBaseConfig()
			tt.mutate(&cfg)
			err := cfg.ValidateRuntime()
			if err == nil || !strings.Contains(err.Error(), tt.expected) {
				t.Fatalf("ValidateRuntime() expected %q, got %v", tt.expected, err)
			}
		})
	}
}

func TestValidateRuntimeRejectsProductionPlaceholderValues(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "CHANGE_ME_TO_REAL_AI_PROVIDER_SECRET_32_BYTES")
	cfg := productionBaseConfig()
	cfg.MySQL.DSN = "app:CHANGE_ME@tcp(mysql.internal:3306)/ai_xcx_admin?charset=utf8mb4&parseTime=True&loc=Local"
	cfg.Redis.Password = "CHANGE_ME_REDIS_PASSWORD"
	cfg.JWT.Secret = "CHANGE_ME_TO_A_RANDOM_32_PLUS_CHARACTER_SECRET"
	cfg.WechatMiniApp = WechatMiniAppConfig{
		AppID:           "CHANGE_ME_WECHAT_MINIAPP_APPID",
		Secret:          "CHANGE_ME_WECHAT_MINIAPP_SECRET",
		Code2SessionURL: "https://api.example.com/sns/jscode2session",
		AllowMockLogin:  false,
	}
	cfg.Payment.Wechat = payment.ProviderConfig{
		Enabled:                true,
		Protocol:               "wechat_v3",
		AppID:                  "CHANGE_ME",
		Merchant:               "CHANGE_ME",
		MchID:                  "CHANGE_ME",
		NotifyURL:              "https://api.example.com/api/v1/pay/wechat/notify",
		CertificateSerialNo:    "CHANGE_ME",
		PrivateKeyPEM:          "CHANGE_ME_PRIVATE_KEY",
		APIv3Key:               "CHANGE_ME_32_BYTE_API_V3_KEY",
		BaseURL:                "https://pay.example.com",
		PlatformPublicKeyPEM:   "CHANGE_ME_PUBLIC_KEY",
		NotifyToleranceSeconds: 300,
	}
	cfg.Storage = StorageConfig{
		Driver:                "s3",
		Endpoint:              "https://s3.example.com",
		Bucket:                "CHANGE_ME_BUCKET",
		Region:                "CHANGE_ME_REGION",
		AccessKey:             "CHANGE_ME_ACCESS_KEY",
		SecretKey:             "CHANGE_ME_SECRET_KEY",
		PublicURL:             "https://cdn.example.com/media",
		PresignExpiresSeconds: 900,
		MaxImageSizeBytes:     10 * 1024 * 1024,
		MaxVideoSizeBytes:     100 * 1024 * 1024,
	}
	err := cfg.ValidateRuntime()
	if err == nil {
		t.Fatal("ValidateRuntime() expected placeholder errors, got nil")
	}
	for _, text := range []string{
		"mysql.dsn不能包含占位值",
		"redis.password不能使用占位值",
		"jwt.secret",
		"AI_PROVIDER_SECRET不能使用占位值",
		"wechat_miniapp.app_id不能使用占位值",
		"wechat_miniapp.secret不能使用占位值",
		"wechat_miniapp.code2session_url不能使用示例或占位域名",
		"payment.wechat.app_id不能使用占位值",
		"payment.wechat.notify_url不能使用示例或占位域名",
		"payment.wechat.base_url不能使用示例或占位域名",
		"payment.wechat.private_key_path不能使用占位值",
		"storage.endpoint生产环境不能使用示例或占位域名",
		"storage.access_key不能使用占位值",
	} {
		if !strings.Contains(err.Error(), text) {
			t.Fatalf("ValidateRuntime() expected error containing %q, got %v", text, err)
		}
	}
}

func TestValidateRuntimeRequiresWechatV3Credentials(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := Config{
		Server:  ServerConfig{Mode: "prod"},
		JWT:     JWTConfig{Secret: "abcdefghijklmnopqrstuvwxyz123456", ExpireHour: 24},
		Storage: StorageConfig{MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
		Payment: payment.Config{
			Wechat: payment.ProviderConfig{
				Enabled:   true,
				Protocol:  "wechat_v3",
				AppID:     "wx-app-id",
				Merchant:  "merchant-id",
				NotifyURL: "https://api.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
			},
		},
	}
	err := cfg.ValidateRuntime()
	if err == nil ||
		!strings.Contains(err.Error(), "api_v3_key") ||
		!strings.Contains(err.Error(), "private_key_path") ||
		!strings.Contains(err.Error(), "platform_cert_path") {
		t.Fatalf("ValidateRuntime() expected wechat v3 credential errors, got %v", err)
	}
}

func TestValidateRuntimeRequiresAlipayAppCredentials(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := Config{
		Server:        ServerConfig{Mode: "prod"},
		JWT:           JWTConfig{Secret: "abcdefghijklmnopqrstuvwxyz123456", ExpireHour: 24},
		Storage:       StorageConfig{MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
		WechatMiniApp: WechatMiniAppConfig{AppID: "wx-app", Secret: "wx-secret", AllowMockLogin: false},
		Payment: payment.Config{
			Alipay: payment.ProviderConfig{
				Enabled:   true,
				Protocol:  "alipay_app",
				AppID:     "ali-app-id",
				Merchant:  "merchant-id",
				NotifyURL: "https://api.ai-xcx.localprod.com/api/v1/pay/alipay/notify",
			},
		},
	}
	err := cfg.ValidateRuntime()
	if err == nil ||
		!strings.Contains(err.Error(), "payment.alipay.private_key_path") ||
		!strings.Contains(err.Error(), "payment.alipay.platform_public_key_path") {
		t.Fatalf("ValidateRuntime() expected alipay credential errors, got %v", err)
	}
}

func TestValidateRuntimeRejectsUnreadablePaymentMaterialPaths(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := productionBaseConfig()
	cfg.Payment.Wechat = payment.ProviderConfig{
		Enabled:                true,
		Protocol:               "wechat_v3",
		AppID:                  "wx-app-id",
		Merchant:               "mch-id",
		MchID:                  "mch-id",
		NotifyURL:              "https://api.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
		CertificateSerialNo:    "merchant-serial",
		PrivateKeyPath:         "/tmp/ai-xcx-missing-wechat-private-key.pem",
		APIv3Key:               "12345678901234567890123456789012",
		PlatformPublicKeyPEM:   testPublicKeyPEM,
		NotifyToleranceSeconds: 300,
	}
	err := cfg.ValidateRuntime()
	if err == nil || !strings.Contains(err.Error(), "payment.wechat.private_key_path不可读取") {
		t.Fatalf("ValidateRuntime() expected unreadable private key path error, got %v", err)
	}
}

func TestValidateRuntimeRejectsEmptyPaymentMaterialPath(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	emptyPath := t.TempDir() + "/empty.pem"
	if err := os.WriteFile(emptyPath, []byte(" \n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := productionBaseConfig()
	cfg.Payment.Alipay = payment.ProviderConfig{
		Enabled:                true,
		Protocol:               "alipay_app",
		AppID:                  "ali-app-id",
		Merchant:               "seller-id",
		NotifyURL:              "https://api.ai-xcx.localprod.com/api/v1/pay/alipay/notify",
		PrivateKeyPEM:          testPrivateKeyPEM,
		PlatformPublicKeyPath:  emptyPath,
		NotifyToleranceSeconds: 300,
	}
	err := cfg.ValidateRuntime()
	if err == nil || !strings.Contains(err.Error(), "payment.alipay.platform_public_key_path为空文件") {
		t.Fatalf("ValidateRuntime() expected empty public key path error, got %v", err)
	}
}

func TestValidateRuntimeDoesNotRequireLegacySecretForOfficialPaymentProtocols(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := productionBaseConfig()
	cfg.Payment = payment.Config{
		Wechat: payment.ProviderConfig{
			Enabled:                true,
			Protocol:               "wechat_v3",
			AppID:                  "wx-app-id",
			Merchant:               "mch-id",
			MchID:                  "mch-id",
			NotifyURL:              "https://api.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
			CertificateSerialNo:    "merchant-serial",
			PrivateKeyPEM:          testPrivateKeyPEM,
			APIv3Key:               "12345678901234567890123456789012",
			PlatformPublicKeyPEM:   testPublicKeyPEM,
			NotifyToleranceSeconds: 300,
		},
		Alipay: payment.ProviderConfig{
			Enabled:                true,
			Protocol:               "alipay_app",
			AppID:                  "ali-app-id",
			Merchant:               "seller-id",
			NotifyURL:              "https://api.ai-xcx.localprod.com/api/v1/pay/alipay/notify",
			PrivateKeyPEM:          testPrivateKeyPEM,
			PlatformPublicKeyPEM:   testPublicKeyPEM,
			NotifyToleranceSeconds: 300,
		},
	}
	if err := cfg.ValidateRuntime(); err != nil {
		t.Fatalf("ValidateRuntime() should not require legacy secret for official payment protocols, got %v", err)
	}
}

func TestValidateRuntimeRequiresObjectStorageConfig(t *testing.T) {
	cfg := Config{
		Server:  ServerConfig{Mode: "debug"},
		JWT:     JWTConfig{Secret: DefaultJWTSecret, ExpireHour: 24},
		Storage: StorageConfig{Driver: "s3", MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
	}
	err := cfg.ValidateRuntime()
	if err == nil || !strings.Contains(err.Error(), "storage.endpoint") || !strings.Contains(err.Error(), "storage.public_url") {
		t.Fatalf("ValidateRuntime() expected object storage errors, got %v", err)
	}
}

func TestValidateRuntimeAllowsObjectStorageConfig(t *testing.T) {
	cfg := Config{
		Server: ServerConfig{Mode: "debug"},
		JWT:    JWTConfig{Secret: DefaultJWTSecret, ExpireHour: 24},
		Storage: StorageConfig{
			Driver:                "minio",
			Endpoint:              "http://127.0.0.1:9000",
			Bucket:                "media",
			Region:                "us-east-1",
			AccessKey:             "minio",
			SecretKey:             "minio-secret",
			PublicURL:             "http://127.0.0.1:9000/media",
			PresignExpiresSeconds: 900,
			MaxImageSizeBytes:     1,
			MaxVideoSizeBytes:     1,
		},
	}
	if err := cfg.ValidateRuntime(); err != nil {
		t.Fatalf("ValidateRuntime() error = %v", err)
	}
}

func TestValidateRuntimeRequiresProductionObjectStorageSafety(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := productionBaseConfig()
	cfg.Storage = StorageConfig{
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
	err := cfg.ValidateRuntime()
	if err == nil ||
		!strings.Contains(err.Error(), "storage.endpoint生产环境必须使用HTTPS") ||
		!strings.Contains(err.Error(), "storage.public_url生产环境必须使用HTTPS") ||
		!strings.Contains(err.Error(), "storage.presign_expires_seconds生产环境必须在1到3600之间") ||
		!strings.Contains(err.Error(), "storage.max_image_size_bytes生产环境必须在1到52428800之间") ||
		!strings.Contains(err.Error(), "storage.max_video_size_bytes生产环境必须在1到524288000之间") ||
		!strings.Contains(err.Error(), "storage.lifecycle_enabled生产环境必须开启") ||
		!strings.Contains(err.Error(), "storage.lifecycle_retention_days生产环境必须不少于30天") {
		t.Fatalf("ValidateRuntime() expected production object storage safety errors, got %v", err)
	}
}

func TestValidateRuntimeAllowsProductionObjectStorageSafety(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "provider-secret-with-enough-length")
	cfg := productionBaseConfig()
	cfg.Storage = StorageConfig{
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
	if err := cfg.ValidateRuntime(); err != nil {
		t.Fatalf("ValidateRuntime() error = %v", err)
	}
}

func validWechatV3PaymentConfig() payment.ProviderConfig {
	return payment.ProviderConfig{
		Enabled:                true,
		Protocol:               "wechat_v3",
		AppID:                  "wx-app-id",
		Merchant:               "mch-id",
		MchID:                  "mch-id",
		NotifyURL:              "https://api.ai-xcx.localprod.com/api/v1/pay/wechat/notify",
		CertificateSerialNo:    "merchant-serial",
		PrivateKeyPEM:          testPrivateKeyPEM,
		APIv3Key:               "12345678901234567890123456789012",
		PlatformPublicKeyPEM:   testPublicKeyPEM,
		NotifyToleranceSeconds: 300,
	}
}

func validAlipayAppPaymentConfig() payment.ProviderConfig {
	return payment.ProviderConfig{
		Enabled:                true,
		Protocol:               "alipay_app",
		AppID:                  "ali-app-id",
		Merchant:               "seller-id",
		NotifyURL:              "https://api.ai-xcx.localprod.com/api/v1/pay/alipay/notify",
		PrivateKeyPEM:          testPrivateKeyPEM,
		PlatformPublicKeyPEM:   testPublicKeyPEM,
		NotifyToleranceSeconds: 300,
	}
}

func productionBaseConfig() Config {
	return Config{
		Server:  ServerConfig{Mode: "prod"},
		MySQL:   MySQLConfig{DSN: "app:secret@tcp(mysql.internal:3306)/ai_xcx_admin?charset=utf8mb4&parseTime=True&loc=Local"},
		Redis:   RedisConfig{Addr: "redis.internal:6379", DB: 0},
		JWT:     JWTConfig{Secret: "abcdefghijklmnopqrstuvwxyz123456", ExpireHour: 24},
		Storage: StorageConfig{MaxImageSizeBytes: 1, MaxVideoSizeBytes: 1},
		WechatMiniApp: WechatMiniAppConfig{
			AppID:           "wx-app",
			Secret:          "wx-secret",
			AllowMockLogin:  false,
			RequestDomains:  []string{"https://api.ai-xcx.localprod.com"},
			UploadDomains:   []string{"https://upload.ai-xcx.localprod.com"},
			DownloadDomains: []string{"https://cdn.ai-xcx.localprod.com"},
			SocketDomains:   []string{"wss://socket.ai-xcx.localprod.com"},
		},
	}
}
