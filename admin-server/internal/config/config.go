package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/spf13/viper"

	"ai-xcx-admin/internal/payment"
)

const DefaultJWTSecret = "change-me-in-production-please"
const DefaultStoragePresignExpiresSeconds = 900

type Config struct {
	Server        ServerConfig        `mapstructure:"server"`
	MySQL         MySQLConfig         `mapstructure:"mysql"`
	Redis         RedisConfig         `mapstructure:"redis"`
	JWT           JWTConfig           `mapstructure:"jwt"`
	WechatMiniApp WechatMiniAppConfig `mapstructure:"wechat_miniapp"`
	Payment       payment.Config      `mapstructure:"payment"`
	Storage       StorageConfig       `mapstructure:"storage"`
}

type ServerConfig struct {
	Port           string   `mapstructure:"port"`
	Mode           string   `mapstructure:"mode"`
	TrustedProxies []string `mapstructure:"trusted_proxies"`
	AllowedOrigins []string `mapstructure:"allowed_origins"`
}

type MySQLConfig struct {
	DSN string `mapstructure:"dsn"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type JWTConfig struct {
	Secret     string `mapstructure:"secret"`
	ExpireHour int    `mapstructure:"expire_hour"`
}

type StorageConfig struct {
	Driver                 string `mapstructure:"driver"`
	LocalDir               string `mapstructure:"local_dir"`
	PublicURL              string `mapstructure:"public_url"`
	Endpoint               string `mapstructure:"endpoint"`
	Bucket                 string `mapstructure:"bucket"`
	Region                 string `mapstructure:"region"`
	AccessKey              string `mapstructure:"access_key"`
	SecretKey              string `mapstructure:"secret_key"`
	ForcePathStyle         bool   `mapstructure:"force_path_style"`
	PresignExpiresSeconds  int    `mapstructure:"presign_expires_seconds"`
	MaxImageSizeBytes      int64  `mapstructure:"max_image_size_bytes"`
	MaxVideoSizeBytes      int64  `mapstructure:"max_video_size_bytes"`
	LifecycleEnabled       bool   `mapstructure:"lifecycle_enabled"`
	LifecycleRetentionDays int    `mapstructure:"lifecycle_retention_days"`
}

type WechatMiniAppConfig struct {
	AppID                   string   `mapstructure:"app_id"`
	Secret                  string   `mapstructure:"secret"`
	Code2SessionURL         string   `mapstructure:"code2session_url"`
	AllowMockLogin          bool     `mapstructure:"allow_mock_login"`
	HTTPTimeoutSeconds      int      `mapstructure:"http_timeout_seconds"`
	Code2SessionMaxRetries  int      `mapstructure:"code2session_max_retries"`
	RequestDomains          []string `mapstructure:"request_domains"`
	UploadDomains           []string `mapstructure:"upload_domains"`
	DownloadDomains         []string `mapstructure:"download_domains"`
	SocketDomains           []string `mapstructure:"socket_domains"`
	EnableSubscribeMessage  bool     `mapstructure:"enable_subscribe_message"`
	FeedbackReplyTemplateID string   `mapstructure:"feedback_reply_template_id"`
}

func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.mode", "debug")
	v.SetDefault("jwt.expire_hour", 24)
	v.SetDefault("storage.driver", "local")
	v.SetDefault("storage.local_dir", "uploads")
	v.SetDefault("storage.presign_expires_seconds", DefaultStoragePresignExpiresSeconds)
	v.SetDefault("storage.max_image_size_bytes", 10*1024*1024)
	v.SetDefault("storage.max_video_size_bytes", 100*1024*1024)
	v.SetDefault("storage.lifecycle_retention_days", 30)
	v.SetDefault("wechat_miniapp.code2session_url", "https://api.weixin.qq.com/sns/jscode2session")
	v.SetDefault("wechat_miniapp.allow_mock_login", true)
	v.SetDefault("wechat_miniapp.http_timeout_seconds", 5)
	v.SetDefault("wechat_miniapp.code2session_max_retries", 1)

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c Config) IsProduction() bool {
	mode := strings.ToLower(strings.TrimSpace(c.Server.Mode))
	switch mode {
	case "prod", "production", "release":
		return true
	default:
		return false
	}
}

func (c Config) ValidateRuntime() error {
	var issues []string
	driver := NormalizeStorageDriver(c.Storage.Driver)
	if strings.TrimSpace(c.JWT.Secret) == "" {
		issues = append(issues, "jwt.secret不能为空")
	}
	if c.JWT.ExpireHour <= 0 {
		issues = append(issues, "jwt.expire_hour必须大于0")
	}
	if c.Storage.MaxImageSizeBytes <= 0 {
		issues = append(issues, "storage.max_image_size_bytes必须大于0")
	}
	if c.Storage.MaxVideoSizeBytes <= 0 {
		issues = append(issues, "storage.max_video_size_bytes必须大于0")
	}
	if !isSupportedStorageDriver(driver) {
		issues = append(issues, "storage.driver仅支持local/s3/minio/cos/oss/r2")
	}
	if c.Storage.PresignExpiresSeconds < 0 || c.Storage.PresignExpiresSeconds > 7*24*3600 {
		issues = append(issues, "storage.presign_expires_seconds必须在0到604800之间")
	}
	if c.Storage.LifecycleRetentionDays < 0 {
		issues = append(issues, "storage.lifecycle_retention_days必须大于等于0")
	}
	if c.WechatMiniApp.HTTPTimeoutSeconds < 0 {
		issues = append(issues, "wechat_miniapp.http_timeout_seconds必须大于等于0")
	}
	if c.WechatMiniApp.Code2SessionMaxRetries < 0 || c.WechatMiniApp.Code2SessionMaxRetries > 5 {
		issues = append(issues, "wechat_miniapp.code2session_max_retries必须在0到5之间")
	}
	issues = append(issues, validateTrustedProxies(c.Server.TrustedProxies)...)
	issues = append(issues, validateAllowedOrigins(c.Server.AllowedOrigins, c.IsProduction())...)
	if IsObjectStorageDriver(driver) {
		issues = append(issues, validateObjectStorageConfig(c.Storage)...)
	}
	if c.IsProduction() {
		issues = append(issues, c.validateProduction()...)
	}
	if len(issues) > 0 {
		return errors.New(strings.Join(issues, "; "))
	}
	return nil
}

func (c Config) validateProduction() []string {
	var issues []string
	secret := strings.TrimSpace(c.JWT.Secret)
	issues = append(issues, validateProductionMySQLDSN(c.MySQL.DSN)...)
	if strings.TrimSpace(c.Redis.Addr) == "" {
		issues = append(issues, "生产环境必须配置redis.addr")
	}
	if IsPlaceholderValue(c.Redis.Password) {
		issues = append(issues, "redis.password不能使用占位值")
	}
	if c.Redis.DB < 0 {
		issues = append(issues, "redis.db必须大于等于0")
	}
	if secret == DefaultJWTSecret || len(secret) < 32 || IsPlaceholderValue(secret) {
		issues = append(issues, "生产环境必须配置长度不少于32位的jwt.secret，不能使用默认值")
	}
	providerSecret := strings.TrimSpace(os.Getenv("AI_PROVIDER_SECRET"))
	if providerSecret == "" {
		issues = append(issues, "生产环境必须配置AI_PROVIDER_SECRET用于加密AI渠道密钥")
	} else if len(providerSecret) < 32 {
		issues = append(issues, "生产环境AI_PROVIDER_SECRET长度必须不少于32位")
	} else if IsPlaceholderValue(providerSecret) {
		issues = append(issues, "生产环境AI_PROVIDER_SECRET不能使用占位值")
	}
	if c.WechatMiniApp.AllowMockLogin {
		issues = append(issues, "生产环境禁止开启wechat_miniapp.allow_mock_login")
	}
	if strings.TrimSpace(c.WechatMiniApp.AppID) == "" {
		issues = append(issues, "生产环境必须配置wechat_miniapp.app_id")
	} else if IsPlaceholderValue(c.WechatMiniApp.AppID) {
		issues = append(issues, "wechat_miniapp.app_id不能使用占位值")
	}
	if strings.TrimSpace(c.WechatMiniApp.Secret) == "" {
		issues = append(issues, "生产环境必须配置wechat_miniapp.secret")
	} else if IsPlaceholderValue(c.WechatMiniApp.Secret) {
		issues = append(issues, "wechat_miniapp.secret不能使用占位值")
	}
	if strings.TrimSpace(c.WechatMiniApp.Code2SessionURL) != "" {
		issues = append(issues, ValidateProductionPublicHTTPSURL("wechat_miniapp.code2session_url", c.WechatMiniApp.Code2SessionURL)...)
	}
	issues = append(issues, validateProductionMiniappDomains(c.WechatMiniApp)...)
	issues = append(issues, validatePaymentProvider("wechat", c.Payment.Wechat)...)
	issues = append(issues, validatePaymentProvider("alipay", c.Payment.Alipay)...)
	if IsObjectStorageDriver(c.Storage.Driver) {
		issues = append(issues, validateProductionObjectStorageConfig(c.Storage)...)
	}
	return issues
}

func validateProductionMySQLDSN(dsn string) []string {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return []string{"生产环境必须配置mysql.dsn"}
	}
	cfg, err := mysqlDriver.ParseDSN(dsn)
	if err != nil {
		return []string{"mysql.dsn格式无效: " + err.Error()}
	}
	var issues []string
	if IsPlaceholderValue(dsn) {
		issues = append(issues, "mysql.dsn不能包含占位值")
	}
	query, queryErr := mysqlDSNQuery(dsn)
	if queryErr != nil || !hasQueryValue(query, "charset", "utf8mb4") {
		issues = append(issues, "mysql.dsn必须包含charset=utf8mb4")
	}
	if !cfg.ParseTime {
		issues = append(issues, "mysql.dsn必须包含parseTime=True")
	}
	if cfg.Loc == nil || cfg.Loc.String() != "Local" {
		issues = append(issues, "mysql.dsn必须包含loc=Local")
	}
	return issues
}

func mysqlDSNQuery(dsn string) (url.Values, error) {
	parts := strings.SplitN(dsn, "?", 2)
	if len(parts) != 2 {
		return url.Values{}, nil
	}
	return url.ParseQuery(parts[1])
}

func hasQueryValue(values url.Values, key string, expected string) bool {
	for _, value := range values[key] {
		if strings.EqualFold(strings.TrimSpace(value), expected) {
			return true
		}
	}
	return false
}

func validateTrustedProxies(proxies []string) []string {
	var issues []string
	for _, proxy := range proxies {
		proxy = strings.TrimSpace(proxy)
		if proxy == "" {
			continue
		}
		if proxy == "0.0.0.0/0" || proxy == "::/0" || proxy == "*" {
			issues = append(issues, "server.trusted_proxies不能信任全网代理")
			continue
		}
		if ip := net.ParseIP(proxy); ip != nil {
			continue
		}
		if _, _, err := net.ParseCIDR(proxy); err != nil {
			issues = append(issues, "server.trusted_proxies包含无效IP或CIDR: "+proxy)
		}
	}
	return issues
}

func validateAllowedOrigins(origins []string, production bool) []string {
	var issues []string
	for _, origin := range origins {
		origin = strings.TrimSpace(origin)
		if origin == "" {
			continue
		}
		if origin == "*" {
			if production {
				issues = append(issues, "生产环境server.allowed_origins不能包含*")
			}
			continue
		}
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			issues = append(issues, "server.allowed_origins包含无效Origin: "+origin)
			continue
		}
		scheme := strings.ToLower(parsed.Scheme)
		if scheme != "http" && scheme != "https" {
			issues = append(issues, "server.allowed_origins仅支持HTTP/HTTPS: "+origin)
			continue
		}
		host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
		ip := net.ParseIP(host)
		if production {
			if scheme != "https" {
				issues = append(issues, "生产环境server.allowed_origins必须使用HTTPS: "+origin)
			}
			if host == "localhost" || (ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified())) {
				issues = append(issues, "生产环境server.allowed_origins必须是公网Origin: "+origin)
			}
			if IsPlaceholderHostname(host) {
				issues = append(issues, "生产环境server.allowed_origins不能使用示例或占位域名: "+origin)
			}
		}
	}
	return issues
}

func validatePaymentProvider(name string, provider payment.ProviderConfig) []string {
	if !provider.Enabled {
		return nil
	}
	var issues []string
	if strings.TrimSpace(provider.AppID) == "" {
		issues = append(issues, fmt.Sprintf("payment.%s.app_id不能为空", name))
	} else if IsPlaceholderValue(provider.AppID) {
		issues = append(issues, fmt.Sprintf("payment.%s.app_id不能使用占位值", name))
	}
	if strings.TrimSpace(provider.Merchant) == "" {
		issues = append(issues, fmt.Sprintf("payment.%s.merchant不能为空", name))
	} else if IsPlaceholderValue(provider.Merchant) {
		issues = append(issues, fmt.Sprintf("payment.%s.merchant不能使用占位值", name))
	}
	if requiresLegacyPaymentSecret(name, provider.Protocol) && strings.TrimSpace(provider.Secret) == "" {
		issues = append(issues, fmt.Sprintf("payment.%s.secret不能为空", name))
	} else if strings.TrimSpace(provider.Secret) != "" && IsPlaceholderValue(provider.Secret) {
		issues = append(issues, fmt.Sprintf("payment.%s.secret不能使用占位值", name))
	}
	if strings.TrimSpace(provider.NotifyURL) == "" {
		issues = append(issues, fmt.Sprintf("payment.%s.notify_url不能为空", name))
	} else if notifyIssues := validateProductionPaymentNotifyURL(name, provider.NotifyURL); len(notifyIssues) > 0 {
		issues = append(issues, notifyIssues...)
	}
	if strings.TrimSpace(provider.BaseURL) != "" {
		issues = append(issues, ValidateProductionPublicHTTPSURL(fmt.Sprintf("payment.%s.base_url", name), provider.BaseURL)...)
	}
	if provider.AllowUnsignedDevNotify {
		issues = append(issues, fmt.Sprintf("生产环境禁止开启payment.%s.allow_unsigned_dev_notify", name))
	}
	if provider.NotifyToleranceSeconds < 0 {
		issues = append(issues, fmt.Sprintf("payment.%s.notify_tolerance_seconds必须大于等于0", name))
	}
	if name == "wechat" && !strings.EqualFold(strings.TrimSpace(provider.Protocol), "wechat_v3") {
		issues = append(issues, "生产环境payment.wechat.protocol必须为wechat_v3")
	}
	if name == "wechat" && strings.EqualFold(strings.TrimSpace(provider.Protocol), "wechat_v3") {
		if strings.TrimSpace(provider.MchID) == "" && strings.TrimSpace(provider.Merchant) == "" {
			issues = append(issues, "payment.wechat.mch_id不能为空")
		} else if strings.TrimSpace(provider.MchID) != "" && IsPlaceholderValue(provider.MchID) {
			issues = append(issues, "payment.wechat.mch_id不能使用占位值")
		}
		if strings.TrimSpace(provider.CertificateSerialNo) == "" {
			issues = append(issues, "payment.wechat.certificate_serial_no不能为空")
		} else if IsPlaceholderValue(provider.CertificateSerialNo) {
			issues = append(issues, "payment.wechat.certificate_serial_no不能使用占位值")
		}
		if strings.TrimSpace(provider.APIv3Key) == "" {
			issues = append(issues, "payment.wechat.api_v3_key不能为空")
		} else if IsPlaceholderValue(provider.APIv3Key) {
			issues = append(issues, "payment.wechat.api_v3_key不能使用占位值")
		}
		if strings.TrimSpace(provider.PrivateKeyPath) == "" && strings.TrimSpace(provider.PrivateKeyPEM) == "" {
			issues = append(issues, "payment.wechat.private_key_path不能为空")
		} else if issue := validatePaymentMaterial("payment.wechat.private_key_path", provider.PrivateKeyPath, provider.PrivateKeyPEM); issue != "" {
			issues = append(issues, issue)
		}
		if strings.TrimSpace(provider.PlatformCertPath) == "" &&
			strings.TrimSpace(provider.PlatformCertPEM) == "" &&
			strings.TrimSpace(provider.PlatformPublicKeyPath) == "" &&
			strings.TrimSpace(provider.PlatformPublicKeyPEM) == "" {
			issues = append(issues, "payment.wechat.platform_cert_path不能为空")
		} else if issue := validatePaymentMaterialAny(
			"payment.wechat.platform_cert_path",
			[]paymentMaterialConfig{
				{path: provider.PlatformCertPath, inline: provider.PlatformCertPEM},
				{path: provider.PlatformPublicKeyPath, inline: provider.PlatformPublicKeyPEM},
			},
		); issue != "" {
			issues = append(issues, issue)
		}
	}
	if name == "alipay" && !isAlipayAppProtocol(provider.Protocol) {
		issues = append(issues, "生产环境payment.alipay.protocol必须为alipay_app")
	}
	if name == "alipay" && isAlipayAppProtocol(provider.Protocol) {
		if strings.TrimSpace(provider.PrivateKeyPath) == "" && strings.TrimSpace(provider.PrivateKeyPEM) == "" {
			issues = append(issues, "payment.alipay.private_key_path不能为空")
		} else if issue := validatePaymentMaterial("payment.alipay.private_key_path", provider.PrivateKeyPath, provider.PrivateKeyPEM); issue != "" {
			issues = append(issues, issue)
		}
		if strings.TrimSpace(provider.PlatformPublicKeyPath) == "" &&
			strings.TrimSpace(provider.PlatformPublicKeyPEM) == "" &&
			strings.TrimSpace(provider.PlatformCertPath) == "" &&
			strings.TrimSpace(provider.PlatformCertPEM) == "" {
			issues = append(issues, "payment.alipay.platform_public_key_path不能为空")
		} else if issue := validatePaymentMaterialAny(
			"payment.alipay.platform_public_key_path",
			[]paymentMaterialConfig{
				{path: provider.PlatformPublicKeyPath, inline: provider.PlatformPublicKeyPEM},
				{path: provider.PlatformCertPath, inline: provider.PlatformCertPEM},
			},
		); issue != "" {
			issues = append(issues, issue)
		}
	}
	return issues
}

type paymentMaterialConfig struct {
	path   string
	inline string
}

func validatePaymentMaterial(label string, path string, inline string) string {
	return validatePaymentMaterialAny(label, []paymentMaterialConfig{{path: path, inline: inline}})
}

func validatePaymentMaterialAny(label string, alternatives []paymentMaterialConfig) string {
	for _, alternative := range alternatives {
		inline := strings.TrimSpace(alternative.inline)
		if inline != "" && IsPlaceholderValue(inline) {
			return label + "不能使用占位值"
		}
		if inline != "" {
			return ""
		}
	}
	var pathIssues []string
	for _, alternative := range alternatives {
		path := strings.TrimSpace(alternative.path)
		if path == "" {
			continue
		}
		if IsPlaceholderValue(path) {
			pathIssues = append(pathIssues, label+"不能使用占位路径")
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			pathIssues = append(pathIssues, label+"不可读取: "+err.Error())
			continue
		}
		if strings.TrimSpace(string(raw)) == "" {
			pathIssues = append(pathIssues, label+"为空文件")
			continue
		}
		return ""
	}
	if len(pathIssues) > 0 {
		return strings.Join(pathIssues, "; ")
	}
	return ""
}

func validateProductionPaymentNotifyURL(name string, raw string) []string {
	return ValidateProductionPublicHTTPSURL(fmt.Sprintf("payment.%s.notify_url", name), raw)
}

func ValidateProductionPublicHTTPSURL(field string, raw string) []string {
	if issue := ProductionPublicHTTPSURLIssue(raw); issue != "" {
		return []string{field + issue}
	}
	return nil
}

func validateProductionMiniappDomains(cfg WechatMiniAppConfig) []string {
	var issues []string
	issues = append(issues, validateRequiredProductionHTTPSDomains("wechat_miniapp.request_domains", cfg.RequestDomains)...)
	issues = append(issues, validateRequiredProductionHTTPSDomains("wechat_miniapp.upload_domains", cfg.UploadDomains)...)
	issues = append(issues, validateRequiredProductionHTTPSDomains("wechat_miniapp.download_domains", cfg.DownloadDomains)...)
	issues = append(issues, validateOptionalProductionWSSDomains("wechat_miniapp.socket_domains", cfg.SocketDomains)...)
	return issues
}

func validateRequiredProductionHTTPSDomains(field string, values []string) []string {
	values = cleanStringValues(values)
	if len(values) == 0 {
		return []string{field + "不能为空"}
	}
	var issues []string
	for _, value := range values {
		issues = append(issues, ValidateProductionPublicHTTPSURL(field, value)...)
	}
	return issues
}

func validateOptionalProductionWSSDomains(field string, values []string) []string {
	var issues []string
	for _, value := range cleanStringValues(values) {
		if issue := ProductionPublicWSSURLIssue(value); issue != "" {
			issues = append(issues, field+issue)
		}
	}
	return issues
}

func cleanStringValues(values []string) []string {
	cleaned := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			cleaned = append(cleaned, value)
		}
	}
	return cleaned
}

func ProductionPublicHTTPSURLIssue(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "必须是HTTPS公网地址"
	}
	if !strings.EqualFold(parsed.Scheme, "https") {
		return "必须是HTTPS公网地址"
	}
	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	ip := net.ParseIP(host)
	if host == "" || host == "localhost" || (ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified())) {
		return "必须是HTTPS公网地址"
	}
	if IsPlaceholderHostname(host) {
		return "不能使用示例或占位域名"
	}
	return ""
}

func ProductionPublicWSSURLIssue(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "必须是WSS公网地址"
	}
	if !strings.EqualFold(parsed.Scheme, "wss") {
		return "必须使用 WSS 地址"
	}
	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	ip := net.ParseIP(host)
	if host == "" || host == "localhost" || (ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified())) {
		return "必须是WSS公网地址"
	}
	if IsPlaceholderHostname(host) {
		return "不能使用示例或占位域名"
	}
	return ""
}

func requiresLegacyPaymentSecret(name string, protocol string) bool {
	if name == "wechat" && strings.EqualFold(strings.TrimSpace(protocol), "wechat_v3") {
		return false
	}
	if name == "alipay" && isAlipayAppProtocol(protocol) {
		return false
	}
	return true
}

func isAlipayAppProtocol(protocol string) bool {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "alipay_app", "app", "rsa2", "alipay_rsa2":
		return true
	default:
		return false
	}
}

func NormalizeStorageDriver(driver string) string {
	driver = strings.ToLower(strings.TrimSpace(driver))
	if driver == "" {
		return "local"
	}
	return driver
}

func IsLocalStorageDriver(driver string) bool {
	return NormalizeStorageDriver(driver) == "local"
}

func IsObjectStorageDriver(driver string) bool {
	switch NormalizeStorageDriver(driver) {
	case "s3", "minio", "cos", "oss", "r2":
		return true
	default:
		return false
	}
}

func isSupportedStorageDriver(driver string) bool {
	return IsLocalStorageDriver(driver) || IsObjectStorageDriver(driver)
}

func validateObjectStorageConfig(storage StorageConfig) []string {
	var issues []string
	if strings.TrimSpace(storage.Endpoint) == "" {
		issues = append(issues, "storage.endpoint不能为空")
	} else {
		issues = append(issues, validateStorageHTTPURL("storage.endpoint", storage.Endpoint, false)...)
	}
	if strings.TrimSpace(storage.Bucket) == "" {
		issues = append(issues, "storage.bucket不能为空")
	}
	if strings.TrimSpace(storage.Region) == "" {
		issues = append(issues, "storage.region不能为空")
	}
	if strings.TrimSpace(storage.AccessKey) == "" {
		issues = append(issues, "storage.access_key不能为空")
	}
	if strings.TrimSpace(storage.SecretKey) == "" {
		issues = append(issues, "storage.secret_key不能为空")
	}
	if strings.TrimSpace(storage.PublicURL) == "" {
		issues = append(issues, "storage.public_url不能为空")
	} else {
		issues = append(issues, validateStorageHTTPURL("storage.public_url", storage.PublicURL, false)...)
	}
	return issues
}

func validateProductionObjectStorageConfig(storage StorageConfig) []string {
	var issues []string
	issues = append(issues, validateStorageHTTPURL("storage.endpoint", storage.Endpoint, true)...)
	issues = append(issues, validateStorageHTTPURL("storage.public_url", storage.PublicURL, true)...)
	if IsPlaceholderValue(storage.Bucket) {
		issues = append(issues, "storage.bucket不能使用占位值")
	}
	if IsPlaceholderValue(storage.Region) {
		issues = append(issues, "storage.region不能使用占位值")
	}
	if IsPlaceholderValue(storage.AccessKey) {
		issues = append(issues, "storage.access_key不能使用占位值")
	}
	if IsPlaceholderValue(storage.SecretKey) {
		issues = append(issues, "storage.secret_key不能使用占位值")
	}
	if storage.PresignExpiresSeconds <= 0 || storage.PresignExpiresSeconds > 3600 {
		issues = append(issues, "storage.presign_expires_seconds生产环境必须在1到3600之间")
	}
	if storage.MaxImageSizeBytes <= 0 || storage.MaxImageSizeBytes > 50*1024*1024 {
		issues = append(issues, "storage.max_image_size_bytes生产环境必须在1到52428800之间")
	}
	if storage.MaxVideoSizeBytes <= 0 || storage.MaxVideoSizeBytes > 500*1024*1024 {
		issues = append(issues, "storage.max_video_size_bytes生产环境必须在1到524288000之间")
	}
	if !storage.LifecycleEnabled {
		issues = append(issues, "storage.lifecycle_enabled生产环境必须开启，用于确认对象存储生命周期/清理策略已配置")
	}
	if storage.LifecycleRetentionDays < 30 {
		issues = append(issues, "storage.lifecycle_retention_days生产环境必须不少于30天")
	}
	return issues
}

func validateStorageHTTPURL(field string, raw string, production bool) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return []string{field + "格式无效"}
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return []string{field + "仅支持HTTP/HTTPS"}
	}
	if production && scheme != "https" {
		return []string{field + "生产环境必须使用HTTPS"}
	}
	if production && IsPlaceholderHostname(parsed.Hostname()) {
		return []string{field + "生产环境不能使用示例或占位域名"}
	}
	return nil
}

func IsPlaceholderHostname(host string) bool {
	host = strings.Trim(strings.ToLower(strings.TrimSpace(host)), ".")
	if host == "" {
		return false
	}
	if strings.Contains(host, "placeholder") || strings.Contains(host, "change-me") || strings.Contains(host, "changeme") {
		return true
	}
	for _, suffix := range []string{".example.com", ".example.net", ".example.org", ".example", ".test", ".invalid", ".localhost"} {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	switch host {
	case "example", "example.com", "example.net", "example.org", "test", "invalid", "localhost":
		return true
	default:
		return false
	}
}

func IsPlaceholderValue(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.Trim(value, `"'`)
	if value == "" {
		return false
	}
	normalized := strings.NewReplacer("_", "-", " ", "-").Replace(value)
	for _, marker := range []string{
		"change-me",
		"changeme",
		"replace-me",
		"replaceme",
		"placeholder",
		"example",
		"your-",
		"todo",
	} {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}
