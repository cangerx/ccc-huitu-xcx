package service

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/payment"
)

const (
	CheckStatusOK   = "ok"
	CheckStatusWarn = "warn"
	CheckStatusFail = "fail"

	ProductionCheckPendingAITaskWarnAfter     = 30 * time.Minute
	ProductionCheckProcessingAITaskWarnAfter  = 2 * time.Hour
	ProductionCheckPendingAssetAuditWarnAfter = 24 * time.Hour
	ProductionCheckPendingAssetAuditMaxCount  = 100
	ProductionCheckDeletedAssetRetentionDays  = 30
	ProductionCheckPendingFeedbackWarnAfter   = 48 * time.Hour
	ProductionCheckPendingFeedbackMaxCount    = 50
	ProductionCheckSubscribeDeliveryWarnAfter = 30 * time.Minute
	ProductionCheckPaymentCertExpireWarnAfter = 30 * 24 * time.Hour
)

type ProductionCheckItem struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

type ProductionCheckReport struct {
	Status    string                `json:"status"`
	Mode      string                `json:"mode"`
	CheckedAt time.Time             `json:"checkedAt"`
	Items     []ProductionCheckItem `json:"items"`
}

type ProductionCheckService struct {
	cfg       config.Config
	db        *gorm.DB
	setting   *SettingService
	redisPing func(context.Context, config.RedisConfig) error
}

func NewProductionCheckService(cfg config.Config, db *gorm.DB) *ProductionCheckService {
	return &ProductionCheckService{cfg: cfg, db: db, redisPing: pingRedis}
}

func NewProductionCheckServiceWithSettings(cfg config.Config, db *gorm.DB, setting *SettingService) *ProductionCheckService {
	return &ProductionCheckService{cfg: cfg, db: db, setting: setting, redisPing: pingRedis}
}

func (s *ProductionCheckService) Run(ctx context.Context) ProductionCheckReport {
	effective := *s
	effective.cfg = s.effectiveConfig()
	report := ProductionCheckReport{
		Status:    CheckStatusOK,
		Mode:      strings.TrimSpace(effective.cfg.Server.Mode),
		CheckedAt: time.Now(),
	}
	if report.Mode == "" {
		report.Mode = "debug"
	}
	report.Items = append(report.Items,
		effective.checkRuntimeConfig(),
		effective.checkDatabase(ctx),
		effective.checkRedis(ctx),
		effective.checkJWT(),
		effective.checkAdminCredentials(),
		effective.checkAdminRBAC(),
		effective.checkWechatMiniApp(),
		effective.checkWechatSubscribeMessage(),
		effective.checkWechatSubscribeDelivery(),
		effective.checkAppUserAuthReadiness(),
		effective.checkStorage(),
	)
	report.Items = append(report.Items, effective.checkPayment("wechat", effective.cfg.Payment.Wechat)...)
	report.Items = append(report.Items, effective.checkPayment("alipay", effective.cfg.Payment.Alipay)...)
	report.Items = append(report.Items,
		effective.checkPaymentOperations(),
		effective.checkMockPaymentData(),
		effective.checkPaymentReconciliationFields(),
		effective.checkVIPOrderFulfillment(),
		effective.checkMembershipExpiration(),
		effective.checkPointsAccountAnomalies(),
		effective.checkContentSafety(),
		effective.checkAssetURLs(),
		effective.checkAssetAuditBacklog(),
		effective.checkAssetCleanupBacklog(),
		effective.checkFeedbackBacklog(),
		effective.checkInviteRewardConfig(),
		effective.checkAITaskBacklog(),
		effective.checkAITaskOutputs(),
		effective.checkAIProviderCallLogs(),
		effective.checkCommerceSuiteIntegrity(),
		effective.checkAuditLogRetention(),
		effective.checkAIProviderSecret(),
		effective.checkAIProviders(),
		effective.checkAIImageStorageReadiness(),
		effective.checkSeedContent(),
		effective.checkContentMediaURLs(),
	)
	report.Status = aggregateCheckStatus(report.Items)
	return report
}

func (s *ProductionCheckService) effectiveConfig() config.Config {
	cfg := s.cfg
	if s.setting == nil {
		return cfg
	}
	mergeMiniappSetting(&cfg, s.setting)
	mergePaymentSetting(&cfg, s.setting)
	mergeSystemSetting(&cfg, s.setting)
	return cfg
}

type productionMiniappSetting struct {
	AppID                   string  `json:"appId"`
	AppSecret               string  `json:"appSecret,omitempty"`
	Code2SessionURL         string  `json:"code2SessionUrl"`
	AllowMockLogin          bool    `json:"allowMockLogin"`
	HTTPTimeoutSeconds      int     `json:"httpTimeoutSeconds"`
	Code2SessionMaxRetries  int     `json:"code2SessionMaxRetries"`
	RequestDomains          *string `json:"requestDomains"`
	UploadDomains           *string `json:"uploadDomains"`
	DownloadDomains         *string `json:"downloadDomains"`
	SocketDomains           *string `json:"socketDomains"`
	EnableSubscribeMessage  bool    `json:"enableSubscribeMessage"`
	FeedbackReplyTemplateID string  `json:"feedbackReplyTemplateId"`
}

type productionPaymentSetting struct {
	Wechat productionPaymentProviderSetting `json:"wechat"`
	Alipay productionPaymentProviderSetting `json:"alipay"`
}

type productionPaymentProviderSetting struct {
	Enabled                bool   `json:"enabled"`
	Protocol               string `json:"protocol"`
	AppID                  string `json:"appId"`
	Merchant               string `json:"merchant"`
	MchID                  string `json:"mchId"`
	Secret                 string `json:"secret,omitempty"`
	NotifyURL              string `json:"notifyUrl"`
	AllowUnsignedDevNotify bool   `json:"allowUnsignedDevNotify"`
	NotifyToleranceSeconds int64  `json:"notifyToleranceSeconds"`
	CertificateSerialNo    string `json:"certificateSerialNo"`
	PrivateKeyPath         string `json:"privateKeyPath"`
	PrivateKeyPEM          string `json:"privateKeyPem,omitempty"`
	APIv3Key               string `json:"apiV3Key,omitempty"`
	BaseURL                string `json:"baseUrl"`
	PlatformSerialNo       string `json:"platformSerialNo"`
	PlatformCertPath       string `json:"platformCertPath"`
	PlatformCertPEM        string `json:"platformCertPem,omitempty"`
	PlatformPublicKeyPath  string `json:"platformPublicKeyPath"`
	PlatformPublicKeyPEM   string `json:"platformPublicKeyPem,omitempty"`
}

type productionSystemSetting struct {
	StorageDriver                 string   `json:"storageDriver"`
	StoragePublicURL              string   `json:"storagePublicUrl"`
	StorageEndpoint               string   `json:"storageEndpoint"`
	StorageBucket                 string   `json:"storageBucket"`
	StorageRegion                 string   `json:"storageRegion"`
	StorageAccessKey              string   `json:"storageAccessKey,omitempty"`
	StorageSecretKey              string   `json:"storageSecretKey,omitempty"`
	StorageForcePathStyle         bool     `json:"storageForcePathStyle"`
	StoragePresignExpiresSeconds  int      `json:"storagePresignExpiresSeconds"`
	StorageLifecycleEnabled       bool     `json:"storageLifecycleEnabled"`
	StorageLifecycleRetentionDays int      `json:"storageLifecycleRetentionDays"`
	MaxImageSizeMB                int64    `json:"maxImageSizeMb"`
	MaxVideoSizeMB                int64    `json:"maxVideoSizeMb"`
	AllowedOrigins                []string `json:"allowedOrigins"`
	TrustedProxies                []string `json:"trustedProxies"`
	JWTExpireHour                 int      `json:"jwtExpireHour"`
	ContentSafetyConfig
}

func mergeMiniappSetting(cfg *config.Config, setting *SettingService) {
	var payload productionMiniappSetting
	found, err := setting.Get(SettingGroupMiniapp, &payload)
	if err != nil || !found {
		return
	}
	if value := strings.TrimSpace(payload.AppID); value != "" {
		cfg.WechatMiniApp.AppID = value
	}
	if value := strings.TrimSpace(payload.AppSecret); value != "" {
		cfg.WechatMiniApp.Secret = value
	}
	if value := strings.TrimSpace(payload.Code2SessionURL); value != "" {
		cfg.WechatMiniApp.Code2SessionURL = value
	}
	cfg.WechatMiniApp.AllowMockLogin = payload.AllowMockLogin
	cfg.WechatMiniApp.HTTPTimeoutSeconds = payload.HTTPTimeoutSeconds
	cfg.WechatMiniApp.Code2SessionMaxRetries = payload.Code2SessionMaxRetries
	mergeMiniappDomainSetting(&cfg.WechatMiniApp.RequestDomains, payload.RequestDomains)
	mergeMiniappDomainSetting(&cfg.WechatMiniApp.UploadDomains, payload.UploadDomains)
	mergeMiniappDomainSetting(&cfg.WechatMiniApp.DownloadDomains, payload.DownloadDomains)
	mergeMiniappDomainSetting(&cfg.WechatMiniApp.SocketDomains, payload.SocketDomains)
	cfg.WechatMiniApp.EnableSubscribeMessage = payload.EnableSubscribeMessage
	cfg.WechatMiniApp.FeedbackReplyTemplateID = strings.TrimSpace(payload.FeedbackReplyTemplateID)
}

func mergeMiniappDomainSetting(dst *[]string, raw *string) {
	if raw == nil {
		return
	}
	*dst = splitProductionSettingLines(*raw)
}

func mergePaymentSetting(cfg *config.Config, setting *SettingService) {
	var payload productionPaymentSetting
	found, err := setting.Get(SettingGroupPayment, &payload)
	if err != nil || !found {
		return
	}
	cfg.Payment = payment.Config{
		Wechat: paymentProviderConfigFromSetting(payload.Wechat),
		Alipay: paymentProviderConfigFromSetting(payload.Alipay),
	}
}

func paymentProviderConfigFromSetting(payload productionPaymentProviderSetting) payment.ProviderConfig {
	return payment.ProviderConfig{
		AppID:                  payload.AppID,
		Merchant:               payload.Merchant,
		Secret:                 payload.Secret,
		NotifyURL:              payload.NotifyURL,
		Enabled:                payload.Enabled,
		AllowUnsignedDevNotify: payload.AllowUnsignedDevNotify,
		NotifyToleranceSeconds: payload.NotifyToleranceSeconds,
		Protocol:               payload.Protocol,
		MchID:                  payload.MchID,
		CertificateSerialNo:    payload.CertificateSerialNo,
		PrivateKeyPath:         payload.PrivateKeyPath,
		PrivateKeyPEM:          payload.PrivateKeyPEM,
		APIv3Key:               payload.APIv3Key,
		BaseURL:                payload.BaseURL,
		PlatformSerialNo:       payload.PlatformSerialNo,
		PlatformCertPath:       payload.PlatformCertPath,
		PlatformCertPEM:        payload.PlatformCertPEM,
		PlatformPublicKeyPath:  payload.PlatformPublicKeyPath,
		PlatformPublicKeyPEM:   payload.PlatformPublicKeyPEM,
	}
}

func mergeSystemSetting(cfg *config.Config, setting *SettingService) {
	var payload productionSystemSetting
	found, err := setting.Get(SettingGroupSystem, &payload)
	if err != nil || !found {
		return
	}
	if value := strings.TrimSpace(payload.StorageDriver); value != "" {
		cfg.Storage.Driver = value
	}
	if value := strings.TrimSpace(payload.StoragePublicURL); value != "" {
		cfg.Storage.PublicURL = value
	}
	if value := strings.TrimSpace(payload.StorageEndpoint); value != "" {
		cfg.Storage.Endpoint = value
	}
	if value := strings.TrimSpace(payload.StorageBucket); value != "" {
		cfg.Storage.Bucket = value
	}
	if value := strings.TrimSpace(payload.StorageRegion); value != "" {
		cfg.Storage.Region = value
	}
	if value := strings.TrimSpace(payload.StorageAccessKey); value != "" {
		cfg.Storage.AccessKey = value
	}
	if value := strings.TrimSpace(payload.StorageSecretKey); value != "" {
		cfg.Storage.SecretKey = value
	}
	cfg.Storage.ForcePathStyle = payload.StorageForcePathStyle
	if payload.StoragePresignExpiresSeconds > 0 {
		cfg.Storage.PresignExpiresSeconds = payload.StoragePresignExpiresSeconds
	}
	cfg.Storage.LifecycleEnabled = payload.StorageLifecycleEnabled
	if payload.StorageLifecycleRetentionDays > 0 {
		cfg.Storage.LifecycleRetentionDays = payload.StorageLifecycleRetentionDays
	}
	if payload.MaxImageSizeMB > 0 {
		cfg.Storage.MaxImageSizeBytes = payload.MaxImageSizeMB * 1024 * 1024
	}
	if payload.MaxVideoSizeMB > 0 {
		cfg.Storage.MaxVideoSizeBytes = payload.MaxVideoSizeMB * 1024 * 1024
	}
	if payload.AllowedOrigins != nil {
		cfg.Server.AllowedOrigins = cleanStringSlice(payload.AllowedOrigins)
	}
	if payload.TrustedProxies != nil {
		cfg.Server.TrustedProxies = cleanStringSlice(payload.TrustedProxies)
	}
	if payload.JWTExpireHour > 0 {
		cfg.JWT.ExpireHour = payload.JWTExpireHour
	}
}

func cleanStringSlice(values []string) []string {
	cleaned := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			cleaned = append(cleaned, value)
		}
	}
	return cleaned
}

func splitProductionSettingLines(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ';'
	})
	values := make([]string, 0, len(fields))
	for _, field := range fields {
		if value := strings.TrimSpace(field); value != "" {
			values = append(values, value)
		}
	}
	return values
}

func (s *ProductionCheckService) checkRuntimeConfig() ProductionCheckItem {
	if err := s.cfg.ValidateRuntime(); err != nil {
		return failItem("runtime_config", "运行配置", err.Error())
	}
	return okItem("runtime_config", "运行配置", "配置校验通过")
}

func (s *ProductionCheckService) checkDatabase(ctx context.Context) ProductionCheckItem {
	if s.db == nil {
		return failItem("database", "数据库", "数据库连接未初始化")
	}
	sqlDB, err := s.db.DB()
	if err != nil {
		return failItem("database", "数据库", "读取数据库句柄失败: "+err.Error())
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		return failItem("database", "数据库", "数据库不可用: "+err.Error())
	}
	return okItem("database", "数据库", "数据库连接可用")
}

func (s *ProductionCheckService) checkRedis(ctx context.Context) ProductionCheckItem {
	addr := strings.TrimSpace(s.cfg.Redis.Addr)
	if addr == "" {
		return failItem("redis", "Redis/Asynq", "redis.addr不能为空")
	}
	redisPing := s.redisPing
	if redisPing == nil {
		redisPing = pingRedis
	}
	if err := redisPing(ctx, s.cfg.Redis); err != nil {
		return failItem("redis", "Redis/Asynq", "Redis不可用: "+err.Error())
	}
	return okItem("redis", "Redis/Asynq", "Redis连接可用，Asynq可使用同一配置")
}

func pingRedis(ctx context.Context, cfg config.RedisConfig) error {
	client := redis.NewClient(&redis.Options{
		Addr:     strings.TrimSpace(cfg.Addr),
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	defer client.Close()
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return client.Ping(pingCtx).Err()
}

func (s *ProductionCheckService) checkJWT() ProductionCheckItem {
	secret := strings.TrimSpace(s.cfg.JWT.Secret)
	if secret == "" {
		return failItem("jwt_secret", "JWT密钥", "jwt.secret不能为空")
	}
	if s.cfg.IsProduction() && (secret == config.DefaultJWTSecret || len(secret) < 32) {
		return failItem("jwt_secret", "JWT密钥", "生产环境必须使用32位以上随机jwt.secret")
	}
	if s.cfg.IsProduction() && config.IsPlaceholderValue(secret) {
		return failItem("jwt_secret", "JWT密钥", "生产环境jwt.secret不能使用占位值")
	}
	if secret == config.DefaultJWTSecret {
		return warnItem("jwt_secret", "JWT密钥", "当前使用开发默认密钥，仅适合本地预览")
	}
	return okItem("jwt_secret", "JWT密钥", "JWT密钥已配置")
}

func (s *ProductionCheckService) checkAdminCredentials() ProductionCheckItem {
	if s.db == nil {
		return failItem("admin_credentials", "后台账号安全", "数据库未初始化")
	}
	var users []model.User
	if err := s.db.Select("id", "username", "password", "status").
		Where("status IS NULL OR status <> ?", "2").
		Find(&users).Error; err != nil {
		return failItem("admin_credentials", "后台账号安全", "查询后台账号失败: "+err.Error())
	}
	if len(users) == 0 {
		return failItem("admin_credentials", "后台账号安全", "没有启用的后台账号")
	}
	var risky []string
	for _, user := range users {
		username := strings.TrimSpace(user.Username)
		passwordHash := strings.TrimSpace(user.Password)
		if passwordHash == "" {
			risky = append(risky, username+"密码为空")
			continue
		}
		if username == "admin" && bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte("admin123")) == nil {
			risky = append(risky, "admin仍使用admin123")
			continue
		}
		if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte("123456")) == nil {
			risky = append(risky, username+"仍使用初始密码123456")
		}
	}
	if len(risky) > 0 {
		message := strings.Join(risky, "; ")
		if s.cfg.IsProduction() {
			return failItem("admin_credentials", "后台账号安全", message)
		}
		return warnItem("admin_credentials", "后台账号安全", message+"；仅适合本地预览")
	}
	return okItem("admin_credentials", "后台账号安全", "启用账号未命中默认密码")
}

func (s *ProductionCheckService) checkAdminRBAC() ProductionCheckItem {
	if s.db == nil {
		return failItem("admin_rbac", "后台权限", "数据库未初始化")
	}
	required := []string{"sys_user_role", "sys_role", "sys_role_menu", "sys_role_button", "sys_menu", "sys_menu_button"}
	for _, table := range required {
		if !s.db.Migrator().HasTable(table) {
			return rbacIssueItem(s.cfg.IsProduction(), "缺少权限表"+table+"，请先执行数据库迁移")
		}
	}
	var activeUsers int64
	if err := s.db.Model(&model.User{}).Where("status IS NULL OR status <> ?", "2").Count(&activeUsers).Error; err != nil {
		return failItem("admin_rbac", "后台权限", "查询后台账号失败: "+err.Error())
	}
	if activeUsers == 0 {
		return rbacIssueItem(s.cfg.IsProduction(), "没有启用的后台账号")
	}
	var usersWithoutRoles int64
	if err := s.db.Model(&model.User{}).
		Joins("LEFT JOIN sys_user_role ON sys_user_role.user_id = sys_user.id").
		Where("sys_user.status IS NULL OR sys_user.status <> ?", "2").
		Where("sys_user_role.user_id IS NULL").
		Count(&usersWithoutRoles).Error; err != nil {
		return failItem("admin_rbac", "后台权限", "查询后台账号角色失败: "+err.Error())
	}
	if usersWithoutRoles > 0 {
		return rbacIssueItem(s.cfg.IsProduction(), "存在启用后台账号未绑定角色")
	}
	var rolesWithoutMenus int64
	if err := s.db.Model(&model.Role{}).
		Joins("JOIN sys_user_role ON sys_user_role.role_id = sys_role.id").
		Joins("JOIN sys_user ON sys_user.id = sys_user_role.user_id AND (sys_user.status IS NULL OR sys_user.status <> ?)", "2").
		Joins("LEFT JOIN sys_role_menu ON sys_role_menu.role_id = sys_role.id").
		Where("sys_role.status IS NULL OR sys_role.status <> ?", "2").
		Where("sys_role_menu.role_id IS NULL").
		Distinct("sys_role.id").
		Count(&rolesWithoutMenus).Error; err != nil {
		return failItem("admin_rbac", "后台权限", "查询角色菜单授权失败: "+err.Error())
	}
	if rolesWithoutMenus > 0 {
		return rbacIssueItem(s.cfg.IsProduction(), "存在已绑定启用账号的角色没有菜单授权")
	}
	var rolesWithoutButtons int64
	if err := s.db.Model(&model.Role{}).
		Joins("JOIN sys_user_role ON sys_user_role.role_id = sys_role.id").
		Joins("JOIN sys_user ON sys_user.id = sys_user_role.user_id AND (sys_user.status IS NULL OR sys_user.status <> ?)", "2").
		Joins("LEFT JOIN sys_role_button ON sys_role_button.role_id = sys_role.id").
		Where("sys_role.status IS NULL OR sys_role.status <> ?", "2").
		Where("sys_role_button.role_id IS NULL").
		Distinct("sys_role.id").
		Count(&rolesWithoutButtons).Error; err != nil {
		return failItem("admin_rbac", "后台权限", "查询角色按钮授权失败: "+err.Error())
	}
	if rolesWithoutButtons > 0 {
		return rbacIssueItem(s.cfg.IsProduction(), "存在已绑定启用账号的角色没有按钮授权")
	}
	requiredRoutes, requiredButtons := requiredAdminRBACDefinitions()
	missingRoutes, err := s.missingAdminRBACRoutes(requiredRoutes)
	if err != nil {
		return failItem("admin_rbac", "后台权限", "查询默认菜单失败: "+err.Error())
	}
	missingButtonDefinitions, err := s.missingAdminRBACButtonDefinitions(requiredButtons)
	if err != nil {
		return failItem("admin_rbac", "后台权限", "查询默认按钮定义失败: "+err.Error())
	}
	rolesMissingRoutes, err := s.rolesMissingAdminRBACRoutes(requiredRoutes)
	if err != nil {
		return failItem("admin_rbac", "后台权限", "查询角色默认菜单授权失败: "+err.Error())
	}
	rolesMissingButtons, err := s.rolesMissingAdminRBACButtons(requiredButtons)
	if err != nil {
		return failItem("admin_rbac", "后台权限", "查询角色默认按钮授权失败: "+err.Error())
	}
	if len(missingRoutes) > 0 || len(missingButtonDefinitions) > 0 || len(rolesMissingRoutes) > 0 || len(rolesMissingButtons) > 0 {
		issues := make([]string, 0, 4)
		if len(missingRoutes) > 0 {
			issues = append(issues, "缺少默认菜单: "+strings.Join(limitStrings(missingRoutes, 8), ","))
		}
		if len(missingButtonDefinitions) > 0 {
			issues = append(issues, "缺少默认按钮定义: "+strings.Join(limitStrings(missingButtonDefinitions, 8), ","))
		}
		if len(rolesMissingRoutes) > 0 {
			issues = append(issues, "已绑定启用账号的角色缺默认菜单授权: "+strings.Join(limitStrings(rolesMissingRoutes, 8), ","))
		}
		if len(rolesMissingButtons) > 0 {
			issues = append(issues, "已绑定启用账号的角色缺默认按钮授权: "+strings.Join(limitStrings(rolesMissingButtons, 8), ","))
		}
		return rbacIssueItem(s.cfg.IsProduction(), strings.Join(issues, "；"))
	}
	return okItem("admin_rbac", "后台权限", "启用后台账号已绑定角色，默认业务菜单和按钮权限已覆盖")
}

func rbacIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("admin_rbac", "后台权限", message)
	}
	return warnItem("admin_rbac", "后台权限", message+"；仅适合本地预览")
}

type adminRBACButton struct {
	RouteName  string
	ButtonCode string
}

func requiredAdminRBACDefinitions() ([]string, []adminRBACButton) {
	menus := append(defaultManageGroups(), requiredManagePages()...)
	routes := make([]string, 0, len(menus))
	buttons := make([]adminRBACButton, 0)
	for _, item := range menus {
		routes = append(routes, item.RouteName)
		for _, button := range item.Buttons {
			if strings.TrimSpace(button.Code) == "" {
				continue
			}
			buttons = append(buttons, adminRBACButton{RouteName: item.RouteName, ButtonCode: button.Code})
		}
	}
	return routes, buttons
}

func (s *ProductionCheckService) missingAdminRBACRoutes(requiredRoutes []string) ([]string, error) {
	if len(requiredRoutes) == 0 {
		return nil, nil
	}
	var menus []model.Menu
	if err := s.db.Select("route_name").Where("route_name IN ? AND (status IS NULL OR status <> ?)", requiredRoutes, "2").Find(&menus).Error; err != nil {
		return nil, err
	}
	found := make(map[string]bool, len(menus))
	for _, menu := range menus {
		found[menu.RouteName] = true
	}
	return missingStrings(requiredRoutes, found), nil
}

func (s *ProductionCheckService) missingAdminRBACButtonDefinitions(requiredButtons []adminRBACButton) ([]string, error) {
	if len(requiredButtons) == 0 {
		return nil, nil
	}
	var rows []struct {
		RouteName string
		Code      string
	}
	if err := s.db.Table("sys_menu_button").
		Select("sys_menu.route_name AS route_name, sys_menu_button.code AS code").
		Joins("JOIN sys_menu ON sys_menu.id = sys_menu_button.menu_id").
		Where("sys_menu.status IS NULL OR sys_menu.status <> ?", "2").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	found := make(map[string]bool, len(rows))
	for _, row := range rows {
		found[adminRBACButtonKey(row.RouteName, row.Code)] = true
	}
	return missingAdminRBACButtons(requiredButtons, found), nil
}

func (s *ProductionCheckService) rolesMissingAdminRBACRoutes(requiredRoutes []string) ([]string, error) {
	var roles []model.Role
	if err := s.db.Model(&model.Role{}).
		Select("DISTINCT sys_role.id, sys_role.role_code").
		Joins("JOIN sys_user_role ON sys_user_role.role_id = sys_role.id").
		Joins("JOIN sys_user ON sys_user.id = sys_user_role.user_id AND (sys_user.status IS NULL OR sys_user.status <> ?)", "2").
		Where("sys_role.status IS NULL OR sys_role.status <> ?", "2").
		Find(&roles).Error; err != nil {
		return nil, err
	}
	if len(roles) == 0 || len(requiredRoutes) == 0 {
		return nil, nil
	}
	var rows []struct {
		RoleID    uint
		RouteName string
	}
	if err := s.db.Table("sys_role_menu").
		Select("sys_role_menu.role_id AS role_id, sys_menu.route_name AS route_name").
		Joins("JOIN sys_menu ON sys_menu.id = sys_role_menu.menu_id").
		Where("sys_role_menu.role_id IN ? AND sys_menu.route_name IN ?", roleIDs(roles), requiredRoutes).
		Where("sys_menu.status IS NULL OR sys_menu.status <> ?", "2").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	granted := make(map[uint]map[string]bool, len(roles))
	for _, row := range rows {
		if granted[row.RoleID] == nil {
			granted[row.RoleID] = make(map[string]bool)
		}
		granted[row.RoleID][row.RouteName] = true
	}
	missing := make([]string, 0)
	for _, role := range roles {
		missingRoutes := missingStrings(requiredRoutes, granted[role.ID])
		for _, routeName := range missingRoutes {
			missing = append(missing, roleDisplayCode(role)+":"+routeName)
		}
	}
	return missing, nil
}

func (s *ProductionCheckService) rolesMissingAdminRBACButtons(requiredButtons []adminRBACButton) ([]string, error) {
	var roles []model.Role
	if err := s.db.Model(&model.Role{}).
		Select("DISTINCT sys_role.id, sys_role.role_code").
		Joins("JOIN sys_user_role ON sys_user_role.role_id = sys_role.id").
		Joins("JOIN sys_user ON sys_user.id = sys_user_role.user_id AND (sys_user.status IS NULL OR sys_user.status <> ?)", "2").
		Where("sys_role.status IS NULL OR sys_role.status <> ?", "2").
		Find(&roles).Error; err != nil {
		return nil, err
	}
	if len(roles) == 0 || len(requiredButtons) == 0 {
		return nil, nil
	}
	var rows []struct {
		RoleID     uint
		RouteName  string
		ButtonCode string
	}
	if err := s.db.Table("sys_role_button").
		Select("sys_role_button.role_id AS role_id, sys_menu.route_name AS route_name, sys_role_button.button_code AS button_code").
		Joins("JOIN sys_menu ON sys_menu.id = sys_role_button.menu_id").
		Joins("JOIN sys_role_menu ON sys_role_menu.role_id = sys_role_button.role_id AND sys_role_menu.menu_id = sys_role_button.menu_id").
		Where("sys_role_button.role_id IN ?", roleIDs(roles)).
		Where("sys_menu.status IS NULL OR sys_menu.status <> ?", "2").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	granted := make(map[uint]map[string]bool, len(roles))
	for _, row := range rows {
		if granted[row.RoleID] == nil {
			granted[row.RoleID] = make(map[string]bool)
		}
		granted[row.RoleID][adminRBACButtonKey(row.RouteName, row.ButtonCode)] = true
	}
	missing := make([]string, 0)
	for _, role := range roles {
		missingButtons := missingAdminRBACButtons(requiredButtons, granted[role.ID])
		for _, button := range missingButtons {
			missing = append(missing, roleDisplayCode(role)+":"+button)
		}
	}
	return missing, nil
}

func roleIDs(roles []model.Role) []uint {
	ids := make([]uint, 0, len(roles))
	for _, role := range roles {
		ids = append(ids, role.ID)
	}
	return ids
}

func roleDisplayCode(role model.Role) string {
	code := strings.TrimSpace(role.RoleCode)
	if code != "" {
		return code
	}
	return "role#" + strconv.FormatUint(uint64(role.ID), 10)
}

func missingStrings(required []string, found map[string]bool) []string {
	missing := make([]string, 0)
	for _, value := range required {
		if !found[value] {
			missing = append(missing, value)
		}
	}
	return missing
}

func missingAdminRBACButtons(required []adminRBACButton, found map[string]bool) []string {
	missing := make([]string, 0)
	for _, button := range required {
		key := adminRBACButtonKey(button.RouteName, button.ButtonCode)
		if !found[key] {
			missing = append(missing, key)
		}
	}
	return missing
}

func adminRBACButtonKey(routeName string, buttonCode string) string {
	return strings.TrimSpace(routeName) + ":" + strings.TrimSpace(buttonCode)
}

func limitStrings(values []string, limit int) []string {
	if limit <= 0 || len(values) <= limit {
		return values
	}
	limited := make([]string, 0, limit+1)
	limited = append(limited, values[:limit]...)
	limited = append(limited, "等"+strconv.Itoa(len(values))+"项")
	return limited
}

func (s *ProductionCheckService) checkWechatMiniApp() ProductionCheckItem {
	if s.cfg.IsProduction() {
		if s.cfg.WechatMiniApp.AllowMockLogin {
			return failItem("wechat_miniapp", "微信小程序登录", "生产环境禁止开启模拟登录")
		}
		if strings.TrimSpace(s.cfg.WechatMiniApp.AppID) == "" || strings.TrimSpace(s.cfg.WechatMiniApp.Secret) == "" {
			return failItem("wechat_miniapp", "微信小程序登录", "生产环境必须配置app_id和secret")
		}
		if config.IsPlaceholderValue(s.cfg.WechatMiniApp.AppID) || config.IsPlaceholderValue(s.cfg.WechatMiniApp.Secret) {
			return failItem("wechat_miniapp", "微信小程序登录", "生产环境app_id和secret不能使用占位值")
		}
		if strings.TrimSpace(s.cfg.WechatMiniApp.Code2SessionURL) != "" {
			if issue := config.ProductionPublicHTTPSURLIssue(s.cfg.WechatMiniApp.Code2SessionURL); issue != "" {
				return failItem("wechat_miniapp", "微信小程序登录", "code2session_url"+issue)
			}
		}
		if issues := checkProductionMiniappDomains(s.cfg.WechatMiniApp); len(issues) > 0 {
			return failItem("wechat_miniapp", "微信小程序登录", strings.Join(issues, "；"))
		}
		return okItem("wechat_miniapp", "微信小程序登录", "真实微信登录配置已启用，合法域名已配置")
	}
	if s.cfg.WechatMiniApp.AllowMockLogin {
		return warnItem("wechat_miniapp", "微信小程序登录", "本地允许模拟登录，真机上线前需关闭")
	}
	return okItem("wechat_miniapp", "微信小程序登录", "模拟登录已关闭")
}

func (s *ProductionCheckService) checkWechatSubscribeMessage() ProductionCheckItem {
	if !s.cfg.WechatMiniApp.EnableSubscribeMessage {
		if s.cfg.IsProduction() {
			return warnItem("wechat_subscribe_message", "微信订阅消息", "未开启订阅消息，反馈回复只能通过站内信触达")
		}
		return okItem("wechat_subscribe_message", "微信订阅消息", "订阅消息未开启，本地站内信触达可用")
	}
	if strings.TrimSpace(s.cfg.WechatMiniApp.FeedbackReplyTemplateID) == "" {
		message := "已开启订阅消息但缺少反馈回复模板ID"
		if s.cfg.IsProduction() {
			return failItem("wechat_subscribe_message", "微信订阅消息", message)
		}
		return warnItem("wechat_subscribe_message", "微信订阅消息", message+"；仅适合本地预览")
	}
	return okItem("wechat_subscribe_message", "微信订阅消息", "反馈回复订阅消息模板已配置")
}

func (s *ProductionCheckService) checkWechatSubscribeDelivery() ProductionCheckItem {
	if !s.cfg.WechatMiniApp.EnableSubscribeMessage {
		return okItem("wechat_subscribe_delivery", "订阅消息投递", "订阅消息未开启，无需检查外部投递积压")
	}
	if strings.TrimSpace(s.cfg.WechatMiniApp.FeedbackReplyTemplateID) == "" {
		return wechatSubscribeDeliveryIssueItem(s.cfg.IsProduction(), "缺少反馈回复模板ID，无法检查订阅消息投递闭环")
	}
	if s.db == nil {
		return failItem("wechat_subscribe_delivery", "订阅消息投递", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.UserNotification{}) {
		return wechatSubscribeDeliveryIssueItem(s.cfg.IsProduction(), "缺少用户通知表user_notification，请先执行数据库迁移")
	}
	cutoff := time.Now().Add(-ProductionCheckSubscribeDeliveryWarnAfter)
	var failedTotal, stalePending int64
	if err := s.db.Model(&model.UserNotification{}).
		Where("type = ? AND source_type = ? AND external_status = ?",
			model.NotificationTypeFeedbackReply,
			"feedback",
			model.NotificationExternalStatusFailed,
		).
		Count(&failedTotal).Error; err != nil {
		return failItem("wechat_subscribe_delivery", "订阅消息投递", "查询失败订阅消息失败: "+err.Error())
	}
	if err := s.db.Model(&model.UserNotification{}).
		Where("type = ? AND source_type = ? AND updated_at < ? AND (external_status = '' OR external_status IS NULL)",
			model.NotificationTypeFeedbackReply,
			"feedback",
			cutoff,
		).
		Count(&stalePending).Error; err != nil {
		return failItem("wechat_subscribe_delivery", "订阅消息投递", "查询待投递订阅消息失败: "+err.Error())
	}
	if failedTotal == 0 && stalePending == 0 {
		return okItem("wechat_subscribe_delivery", "订阅消息投递", "没有失败或长时间待投递的反馈订阅消息")
	}
	issues := make([]string, 0, 2)
	if failedTotal > 0 {
		issues = append(issues, "失败"+strconv.FormatInt(failedTotal, 10)+"条")
	}
	if stalePending > 0 {
		issues = append(issues, "待投递超过30分钟"+strconv.FormatInt(stalePending, 10)+"条")
	}
	message := strings.Join(issues, "；") + "，请检查微信模板、用户订阅授权和后台订阅补偿任务"
	if s.cfg.IsProduction() {
		return failItem("wechat_subscribe_delivery", "订阅消息投递", message)
	}
	return warnItem("wechat_subscribe_delivery", "订阅消息投递", message)
}

func wechatSubscribeDeliveryIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("wechat_subscribe_delivery", "订阅消息投递", message)
	}
	return warnItem("wechat_subscribe_delivery", "订阅消息投递", message+"；仅适合本地预览")
}

func checkProductionMiniappDomains(cfg config.WechatMiniAppConfig) []string {
	var issues []string
	issues = append(issues, checkRequiredProductionMiniappHTTPSDomains("request合法域名", cfg.RequestDomains)...)
	issues = append(issues, checkRequiredProductionMiniappHTTPSDomains("upload合法域名", cfg.UploadDomains)...)
	issues = append(issues, checkRequiredProductionMiniappHTTPSDomains("download合法域名", cfg.DownloadDomains)...)
	for _, value := range cfg.SocketDomains {
		if issue := config.ProductionPublicWSSURLIssue(value); issue != "" {
			issues = append(issues, "socket合法域名"+issue+": "+value)
		}
	}
	return issues
}

func checkRequiredProductionMiniappHTTPSDomains(label string, values []string) []string {
	values = cleanStringSlice(values)
	if len(values) == 0 {
		return []string{label + "不能为空"}
	}
	issues := make([]string, 0)
	for _, value := range values {
		if issue := config.ProductionPublicHTTPSURLIssue(value); issue != "" {
			issues = append(issues, label+issue+": "+value)
		}
	}
	return issues
}

func (s *ProductionCheckService) checkAppUserAuthReadiness() ProductionCheckItem {
	if s.db == nil {
		return failItem("app_user_auth", "C端账号登录", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.AppUser{}) {
		return appUserAuthIssueItem(s.cfg.IsProduction(), "缺少C端用户表app_user，请先执行数据库迁移")
	}
	if !s.db.Migrator().HasTable(&model.AppUserAuth{}) {
		return appUserAuthIssueItem(s.cfg.IsProduction(), "缺少C端登录凭证表app_user_auth，请先执行数据库迁移")
	}
	var mockAuthRows, enabledMockUsers, enabledUsersWithoutAuth int64
	if err := s.db.Model(&model.AppUserAuth{}).
		Where("provider = ?", model.AppAuthProviderMock).
		Count(&mockAuthRows).Error; err != nil {
		return failItem("app_user_auth", "C端账号登录", "查询模拟登录凭证失败: "+err.Error())
	}
	if err := s.db.Model(&model.AppUser{}).
		Where("status = ? AND openid LIKE ?", model.AppUserStatusEnabled, "mock_%").
		Count(&enabledMockUsers).Error; err != nil {
		return failItem("app_user_auth", "C端账号登录", "查询模拟登录用户失败: "+err.Error())
	}
	if err := s.db.Model(&model.AppUser{}).
		Joins("LEFT JOIN app_user_auth ON app_user_auth.user_id = app_user.id").
		Where("app_user.status = ? AND app_user_auth.user_id IS NULL", model.AppUserStatusEnabled).
		Count(&enabledUsersWithoutAuth).Error; err != nil {
		return failItem("app_user_auth", "C端账号登录", "查询缺失登录凭证用户失败: "+err.Error())
	}
	if mockAuthRows == 0 && enabledMockUsers == 0 && enabledUsersWithoutAuth == 0 {
		return okItem("app_user_auth", "C端账号登录", "C端账号表已迁移，未发现模拟登录数据或缺失登录凭证的启用用户")
	}
	issues := make([]string, 0, 3)
	if mockAuthRows > 0 {
		issues = append(issues, "模拟登录凭证"+strconv.FormatInt(mockAuthRows, 10)+"条")
	}
	if enabledMockUsers > 0 {
		issues = append(issues, "启用用户使用mock openid "+strconv.FormatInt(enabledMockUsers, 10)+"个")
	}
	if enabledUsersWithoutAuth > 0 {
		issues = append(issues, "启用用户缺少登录凭证"+strconv.FormatInt(enabledUsersWithoutAuth, 10)+"个")
	}
	message := strings.Join(issues, "；") + "，上线前请清理模拟登录数据并修复C端账号绑定"
	if s.cfg.IsProduction() {
		return failItem("app_user_auth", "C端账号登录", message)
	}
	return warnItem("app_user_auth", "C端账号登录", message)
}

func appUserAuthIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("app_user_auth", "C端账号登录", message)
	}
	return warnItem("app_user_auth", "C端账号登录", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkStorage() ProductionCheckItem {
	driver := config.NormalizeStorageDriver(s.cfg.Storage.Driver)
	if config.IsObjectStorageDriver(driver) {
		if issues := validateStorageRuntime(s.cfg.Storage, s.cfg.IsProduction()); len(issues) > 0 {
			return failItem("storage", "对象存储", strings.Join(issues, "; "))
		}
		return okItem("storage", "对象存储", "对象存储配置已启用: "+driver)
	}
	if s.cfg.IsProduction() {
		return warnItem("storage", "对象存储", "生产环境建议使用s3/minio/cos/oss/r2，不建议local")
	}
	return warnItem("storage", "对象存储", "当前使用本地存储，仅适合开发预览")
}

func (s *ProductionCheckService) checkPayment(name string, cfg payment.ProviderConfig) []ProductionCheckItem {
	label := "微信支付"
	if name == "alipay" {
		label = "支付宝支付"
	}
	if !cfg.Enabled {
		status := CheckStatusWarn
		message := label + "未启用"
		if s.cfg.IsProduction() {
			message = label + "未启用；如上线售卖会员，请先配置正式支付参数"
		}
		return []ProductionCheckItem{{Key: "payment_" + name, Label: label, Status: status, Message: message}}
	}
	items := []ProductionCheckItem{okItem("payment_"+name, label, label+"已启用")}
	protocol := normalizePaymentProtocol(name, cfg.Protocol)
	items = append(items,
		s.checkPaymentProtocol(name, label, protocol),
		checkPaymentCredentials(name, label, protocol, cfg, s.cfg.IsProduction()),
	)
	if materialItem, ok := checkPaymentMaterials(name, label, protocol, cfg, s.cfg.IsProduction()); ok {
		items = append(items, materialItem)
	}
	if certItem, ok := checkPaymentCertificateExpiry(name, label, protocol, cfg, s.cfg.IsProduction(), time.Now()); ok {
		items = append(items, certItem)
	}
	if cfg.AllowUnsignedDevNotify {
		items = append(items, failItem("payment_"+name+"_notify", label+"回调验签", "禁止开启allow_unsigned_dev_notify"))
	} else {
		items = append(items, okItem("payment_"+name+"_notify", label+"回调验签", "未开启无签名开发回调"))
	}
	if strings.TrimSpace(cfg.NotifyURL) == "" {
		items = append(items, failItem("payment_"+name+"_notify_url", label+"回调地址", "notify_url不能为空"))
	} else if s.cfg.IsProduction() {
		if issue := config.ProductionPublicHTTPSURLIssue(cfg.NotifyURL); issue != "" {
			items = append(items, failItem("payment_"+name+"_notify_url", label+"回调地址", "生产环境notify_url"+issue))
		} else {
			items = append(items, okItem("payment_"+name+"_notify_url", label+"回调地址", "notify_url已配置"))
		}
	} else {
		items = append(items, okItem("payment_"+name+"_notify_url", label+"回调地址", "notify_url已配置"))
	}
	if strings.TrimSpace(cfg.BaseURL) != "" {
		if s.cfg.IsProduction() {
			if issue := config.ProductionPublicHTTPSURLIssue(cfg.BaseURL); issue != "" {
				items = append(items, failItem("payment_"+name+"_base_url", label+"网关地址", "生产环境base_url"+issue))
			} else {
				items = append(items, okItem("payment_"+name+"_base_url", label+"网关地址", "base_url已配置"))
			}
		} else {
			items = append(items, okItem("payment_"+name+"_base_url", label+"网关地址", "base_url已配置"))
		}
	}
	return items
}

func (s *ProductionCheckService) checkPaymentProtocol(name string, label string, protocol string) ProductionCheckItem {
	key := "payment_" + name + "_protocol"
	switch protocol {
	case "wechat_v3":
		return okItem(key, label+"协议", "已使用微信支付 v3 JSAPI")
	case "alipay_app":
		return okItem(key, label+"协议", "已使用支付宝 App RSA2")
	default:
		message := "当前使用 signed-json 测试协议，仅适合开发联调"
		if s.cfg.IsProduction() {
			return failItem(key, label+"协议", "生产环境不能使用 signed-json 测试协议")
		}
		return warnItem(key, label+"协议", message)
	}
}

func checkPaymentCredentials(name string, label string, protocol string, cfg payment.ProviderConfig, production bool) ProductionCheckItem {
	var issues []string
	if strings.TrimSpace(cfg.AppID) == "" {
		issues = append(issues, "app_id不能为空")
	} else if production && config.IsPlaceholderValue(cfg.AppID) {
		issues = append(issues, "app_id不能使用占位值")
	}
	if production && strings.TrimSpace(cfg.Merchant) != "" && config.IsPlaceholderValue(cfg.Merchant) {
		issues = append(issues, "merchant不能使用占位值")
	}
	switch protocol {
	case "wechat_v3":
		if strings.TrimSpace(cfg.MchID) == "" && strings.TrimSpace(cfg.Merchant) == "" {
			issues = append(issues, "mch_id或merchant不能为空")
		}
		if production && strings.TrimSpace(cfg.MchID) != "" && config.IsPlaceholderValue(cfg.MchID) {
			issues = append(issues, "mch_id不能使用占位值")
		}
		if strings.TrimSpace(cfg.CertificateSerialNo) == "" {
			issues = append(issues, "certificate_serial_no不能为空")
		} else if production && config.IsPlaceholderValue(cfg.CertificateSerialNo) {
			issues = append(issues, "certificate_serial_no不能使用占位值")
		}
		apiV3Key := strings.TrimSpace(cfg.APIv3Key)
		if apiV3Key == "" {
			issues = append(issues, "api_v3_key不能为空")
		} else if len(apiV3Key) != 32 {
			issues = append(issues, "api_v3_key必须为32字节")
		} else if production && config.IsPlaceholderValue(apiV3Key) {
			issues = append(issues, "api_v3_key不能使用占位值")
		}
		if strings.TrimSpace(cfg.PlatformSerialNo) == "" {
			issues = append(issues, "platform_serial_no不能为空")
		} else if production && config.IsPlaceholderValue(cfg.PlatformSerialNo) {
			issues = append(issues, "platform_serial_no不能使用占位值")
		}
	case "alipay_app":
		if strings.TrimSpace(cfg.Merchant) == "" {
			issues = append(issues, "merchant不能为空")
		}
	default:
		if strings.TrimSpace(cfg.Merchant) == "" {
			issues = append(issues, "merchant不能为空")
		}
		if strings.TrimSpace(cfg.Secret) == "" {
			issues = append(issues, "secret不能为空")
		} else if production && config.IsPlaceholderValue(cfg.Secret) {
			issues = append(issues, "secret不能使用占位值")
		}
	}
	key := "payment_" + name + "_credentials"
	if len(issues) > 0 {
		return failItem(key, label+"商户参数", strings.Join(issues, "; "))
	}
	return okItem(key, label+"商户参数", "商户参数已配置")
}

func checkPaymentMaterials(name string, label string, protocol string, cfg payment.ProviderConfig, production bool) (ProductionCheckItem, bool) {
	var issues []string
	switch protocol {
	case "wechat_v3":
		if issue := validateAnyPaymentMaterial("商户私钥", []paymentMaterial{
			{field: "private_key_pem", inline: cfg.PrivateKeyPEM},
			{field: "private_key_path", path: cfg.PrivateKeyPath},
		}, production); issue != "" {
			issues = append(issues, issue)
		}
		if issue := validateAnyPaymentMaterial("平台证书或公钥", []paymentMaterial{
			{field: "platform_cert_pem", inline: cfg.PlatformCertPEM},
			{field: "platform_public_key_pem", inline: cfg.PlatformPublicKeyPEM},
			{field: "platform_cert_path", path: cfg.PlatformCertPath},
			{field: "platform_public_key_path", path: cfg.PlatformPublicKeyPath},
		}, production); issue != "" {
			issues = append(issues, issue)
		}
	case "alipay_app":
		if issue := validateAnyPaymentMaterial("应用私钥", []paymentMaterial{
			{field: "private_key_pem", inline: cfg.PrivateKeyPEM},
			{field: "private_key_path", path: cfg.PrivateKeyPath},
		}, production); issue != "" {
			issues = append(issues, issue)
		}
		if issue := validateAnyPaymentMaterial("支付宝公钥或证书", []paymentMaterial{
			{field: "platform_public_key_pem", inline: cfg.PlatformPublicKeyPEM},
			{field: "platform_cert_pem", inline: cfg.PlatformCertPEM},
			{field: "platform_public_key_path", path: cfg.PlatformPublicKeyPath},
			{field: "platform_cert_path", path: cfg.PlatformCertPath},
		}, production); issue != "" {
			issues = append(issues, issue)
		}
	default:
		return ProductionCheckItem{}, false
	}
	key := "payment_" + name + "_materials"
	if len(issues) > 0 {
		return failItem(key, label+"密钥材料", strings.Join(issues, "; ")), true
	}
	return okItem(key, label+"密钥材料", "私钥和平台验签材料可用"), true
}

func checkPaymentCertificateExpiry(name string, label string, protocol string, cfg payment.ProviderConfig, production bool, now time.Time) (ProductionCheckItem, bool) {
	switch protocol {
	case "wechat_v3", "alipay_app":
	default:
		return ProductionCheckItem{}, false
	}
	key := "payment_" + name + "_certificate_expiry"
	certPEM, source, err := readPaymentPlatformCertificate(cfg)
	if err != nil {
		return paymentCertificateExpiryIssueItem(production, key, label+"平台证书有效期", err.Error()), true
	}
	if strings.TrimSpace(certPEM) == "" {
		if strings.TrimSpace(cfg.PlatformPublicKeyPEM) != "" || strings.TrimSpace(cfg.PlatformPublicKeyPath) != "" {
			return okItem(key, label+"平台证书有效期", "当前使用平台公钥验签，无需检查平台证书有效期"), true
		}
		return ProductionCheckItem{}, false
	}
	certs, err := parsePaymentCertificates(certPEM)
	if err != nil {
		return paymentCertificateExpiryIssueItem(production, key, label+"平台证书有效期", source+": "+err.Error()), true
	}
	if len(certs) == 0 {
		return paymentCertificateExpiryIssueItem(production, key, label+"平台证书有效期", source+": 未找到CERTIFICATE PEM块"), true
	}
	earliest := certs[0].NotAfter
	notBefore := certs[0].NotBefore
	for _, cert := range certs[1:] {
		if cert.NotAfter.Before(earliest) {
			earliest = cert.NotAfter
		}
		if cert.NotBefore.After(notBefore) {
			notBefore = cert.NotBefore
		}
	}
	if now.Before(notBefore) {
		return paymentCertificateExpiryIssueItem(production, key, label+"平台证书有效期", source+": 证书尚未生效，生效时间"+notBefore.Format(time.RFC3339)), true
	}
	if !earliest.After(now) {
		return paymentCertificateExpiryIssueItem(production, key, label+"平台证书有效期", source+": 证书已过期，过期时间"+earliest.Format(time.RFC3339)), true
	}
	if earliest.Sub(now) <= ProductionCheckPaymentCertExpireWarnAfter {
		return warnItem(key, label+"平台证书有效期", source+": 证书将在"+earliest.Format(time.RFC3339)+"过期，请提前轮换平台证书"), true
	}
	return okItem(key, label+"平台证书有效期", source+": 证书有效期正常，过期时间"+earliest.Format(time.RFC3339)), true
}

func readPaymentPlatformCertificate(cfg payment.ProviderConfig) (string, string, error) {
	if inline := strings.TrimSpace(cfg.PlatformCertPEM); inline != "" {
		return inline, "platform_cert_pem", nil
	}
	path := strings.TrimSpace(cfg.PlatformCertPath)
	if path == "" {
		return "", "", nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", "platform_cert_path", errProductionCheck("platform_cert_path不可读取: " + err.Error())
	}
	if strings.TrimSpace(string(raw)) == "" {
		return "", "platform_cert_path", errProductionCheck("platform_cert_path为空文件")
	}
	return string(raw), "platform_cert_path", nil
}

func parsePaymentCertificates(raw string) ([]*x509.Certificate, error) {
	remaining := []byte(raw)
	var certs []*x509.Certificate
	for {
		block, rest := pem.Decode(remaining)
		if block == nil {
			break
		}
		remaining = rest
		if block.Type != "CERTIFICATE" {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, errProductionCheck("证书解析失败: " + err.Error())
		}
		certs = append(certs, cert)
	}
	return certs, nil
}

func paymentCertificateExpiryIssueItem(production bool, key string, label string, message string) ProductionCheckItem {
	if production {
		return failItem(key, label, message)
	}
	return warnItem(key, label, message+"；仅适合本地预览")
}

type paymentMaterial struct {
	field  string
	path   string
	inline string
}

func (s *ProductionCheckService) checkPaymentOperations() ProductionCheckItem {
	if s.db == nil {
		return failItem("payment_operations", "支付运营风险", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.VIPOrder{}) {
		return paymentOperationsIssueItem(s.cfg.IsProduction(), "缺少VIP订单表vip_order，请先执行数据库迁移")
	}
	now := time.Now()
	cutoff := now.Add(-time.Duration(DefaultVIPOrderExpireHours) * time.Hour)
	var stalePending, pendingRefunds, failedRefunds int64
	if err := s.db.Model(&model.VIPOrder{}).
		Where("status = ? AND created_at < ?", model.VIPOrderStatusPending, cutoff).
		Count(&stalePending).Error; err != nil {
		return failItem("payment_operations", "支付运营风险", "查询超时待支付订单失败: "+err.Error())
	}
	if err := s.db.Model(&model.VIPOrder{}).
		Where("refund_status = ?", model.VIPRefundStatusPending).
		Count(&pendingRefunds).Error; err != nil {
		return failItem("payment_operations", "支付运营风险", "查询待处理退款失败: "+err.Error())
	}
	if err := s.db.Model(&model.VIPOrder{}).
		Where("refund_status = ?", model.VIPRefundStatusFailed).
		Count(&failedRefunds).Error; err != nil {
		return failItem("payment_operations", "支付运营风险", "查询退款失败订单失败: "+err.Error())
	}
	if stalePending == 0 && pendingRefunds == 0 && failedRefunds == 0 {
		return okItem("payment_operations", "支付运营风险", "无超时待支付订单、待处理退款或退款失败订单")
	}
	issues := make([]string, 0, 3)
	if stalePending > 0 {
		issues = append(issues, "超时待支付订单"+strconv.FormatInt(stalePending, 10)+"笔")
	}
	if pendingRefunds > 0 {
		issues = append(issues, "待处理退款"+strconv.FormatInt(pendingRefunds, 10)+"笔")
	}
	if failedRefunds > 0 {
		issues = append(issues, "退款失败"+strconv.FormatInt(failedRefunds, 10)+"笔")
	}
	message := strings.Join(issues, "；") + "，上线前请关闭超时订单并同步或处理退款状态"
	if failedRefunds > 0 && s.cfg.IsProduction() {
		return failItem("payment_operations", "支付运营风险", message)
	}
	return warnItem("payment_operations", "支付运营风险", message)
}

func paymentOperationsIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("payment_operations", "支付运营风险", message)
	}
	return warnItem("payment_operations", "支付运营风险", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkMockPaymentData() ProductionCheckItem {
	if s.db == nil {
		return failItem("mock_payment_data", "模拟支付数据", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.VIPOrder{}) {
		return mockPaymentDataIssueItem(s.cfg.IsProduction(), "缺少VIP订单表vip_order，请先执行数据库迁移")
	}
	var paidMockOrders, refundedMockOrders int64
	if err := s.db.Model(&model.VIPOrder{}).
		Where("pay_channel = ? AND status = ?", payment.ChannelMock, model.VIPOrderStatusPaid).
		Count(&paidMockOrders).Error; err != nil {
		return failItem("mock_payment_data", "模拟支付数据", "查询已支付模拟订单失败: "+err.Error())
	}
	if err := s.db.Model(&model.VIPOrder{}).
		Where("pay_channel = ? AND refund_status = ?", payment.ChannelMock, model.VIPRefundStatusRefunded).
		Count(&refundedMockOrders).Error; err != nil {
		return failItem("mock_payment_data", "模拟支付数据", "查询已退款模拟订单失败: "+err.Error())
	}
	if paidMockOrders == 0 && refundedMockOrders == 0 {
		return okItem("mock_payment_data", "模拟支付数据", "没有已支付或已退款的模拟支付订单")
	}
	issues := make([]string, 0, 2)
	if paidMockOrders > 0 {
		issues = append(issues, "已支付mock订单"+strconv.FormatInt(paidMockOrders, 10)+"笔")
	}
	if refundedMockOrders > 0 {
		issues = append(issues, "已退款mock订单"+strconv.FormatInt(refundedMockOrders, 10)+"笔")
	}
	message := strings.Join(issues, "；") + "，上线前请清理模拟支付订单或迁移到独立开发库，避免收入和对账口径污染"
	if s.cfg.IsProduction() {
		return failItem("mock_payment_data", "模拟支付数据", message)
	}
	return warnItem("mock_payment_data", "模拟支付数据", message)
}

func mockPaymentDataIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("mock_payment_data", "模拟支付数据", message)
	}
	return warnItem("mock_payment_data", "模拟支付数据", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkPaymentReconciliationFields() ProductionCheckItem {
	if s.db == nil {
		return failItem("payment_reconciliation_fields", "支付对账字段", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.VIPOrder{}) {
		return paymentReconciliationFieldsIssueItem(s.cfg.IsProduction(), "缺少VIP订单表vip_order，请先执行数据库迁移")
	}
	var paidWithoutTransaction, paidWithoutPayer, refundedWithoutRefundNo, refundedWithoutRefundID int64
	if err := s.db.Model(&model.VIPOrder{}).
		Where("status = ? AND (transaction_id IS NULL OR transaction_id = '')", model.VIPOrderStatusPaid).
		Count(&paidWithoutTransaction).Error; err != nil {
		return failItem("payment_reconciliation_fields", "支付对账字段", "查询缺失交易号订单失败: "+err.Error())
	}
	if err := s.db.Model(&model.VIPOrder{}).
		Where("status = ? AND pay_channel <> ? AND (payer_account IS NULL OR payer_account = '')", model.VIPOrderStatusPaid, payment.ChannelMock).
		Count(&paidWithoutPayer).Error; err != nil {
		return failItem("payment_reconciliation_fields", "支付对账字段", "查询缺失支付账号订单失败: "+err.Error())
	}
	if err := s.db.Model(&model.VIPOrder{}).
		Where("refund_status = ? AND (refund_no IS NULL OR refund_no = '')", model.VIPRefundStatusRefunded).
		Count(&refundedWithoutRefundNo).Error; err != nil {
		return failItem("payment_reconciliation_fields", "支付对账字段", "查询缺失退款单号订单失败: "+err.Error())
	}
	if err := s.db.Model(&model.VIPOrder{}).
		Where("refund_status = ? AND (refund_id IS NULL OR refund_id = '')", model.VIPRefundStatusRefunded).
		Count(&refundedWithoutRefundID).Error; err != nil {
		return failItem("payment_reconciliation_fields", "支付对账字段", "查询缺失平台退款号订单失败: "+err.Error())
	}
	if paidWithoutTransaction == 0 && paidWithoutPayer == 0 && refundedWithoutRefundNo == 0 && refundedWithoutRefundID == 0 {
		return okItem("payment_reconciliation_fields", "支付对账字段", "已支付和已退款订单具备基础对账字段")
	}
	issues := make([]string, 0, 4)
	if paidWithoutTransaction > 0 {
		issues = append(issues, "已支付订单缺交易号"+strconv.FormatInt(paidWithoutTransaction, 10)+"笔")
	}
	if paidWithoutPayer > 0 {
		issues = append(issues, "正式支付订单缺支付账号"+strconv.FormatInt(paidWithoutPayer, 10)+"笔")
	}
	if refundedWithoutRefundNo > 0 {
		issues = append(issues, "已退款订单缺退款单号"+strconv.FormatInt(refundedWithoutRefundNo, 10)+"笔")
	}
	if refundedWithoutRefundID > 0 {
		issues = append(issues, "已退款订单缺平台退款号"+strconv.FormatInt(refundedWithoutRefundID, 10)+"笔")
	}
	message := strings.Join(issues, "；") + "，上线前请同步支付/退款状态并补齐对账字段"
	if s.cfg.IsProduction() && (paidWithoutTransaction > 0 || refundedWithoutRefundNo > 0 || refundedWithoutRefundID > 0) {
		return failItem("payment_reconciliation_fields", "支付对账字段", message)
	}
	return warnItem("payment_reconciliation_fields", "支付对账字段", message)
}

func paymentReconciliationFieldsIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("payment_reconciliation_fields", "支付对账字段", message)
	}
	return warnItem("payment_reconciliation_fields", "支付对账字段", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkVIPOrderFulfillment() ProductionCheckItem {
	if s.db == nil {
		return failItem("vip_order_fulfillment", "会员订单发放", "数据库未初始化")
	}
	for _, table := range []struct {
		name  string
		model any
	}{
		{name: "vip_order", model: &model.VIPOrder{}},
		{name: "vip_plan", model: &model.VIPPlan{}},
		{name: "user_membership", model: &model.UserMembership{}},
		{name: "user_points_ledger", model: &model.UserPointsLedger{}},
	} {
		if !s.db.Migrator().HasTable(table.model) {
			return vipOrderFulfillmentIssueItem(s.cfg.IsProduction(), "缺少"+table.name+"表，请先执行数据库迁移")
		}
	}

	var paidWithoutPlan, paidWithoutMembership, paidGiftWithoutLedger int64
	if err := s.db.Model(&model.VIPOrder{}).
		Joins("LEFT JOIN vip_plan ON vip_plan.id = vip_order.plan_id").
		Where("vip_order.status = ?", model.VIPOrderStatusPaid).
		Where("vip_plan.id IS NULL").
		Count(&paidWithoutPlan).Error; err != nil {
		return failItem("vip_order_fulfillment", "会员订单发放", "查询缺失套餐的已支付订单失败: "+err.Error())
	}
	if err := s.db.Model(&model.VIPOrder{}).
		Joins("LEFT JOIN user_membership ON user_membership.user_id = vip_order.user_id").
		Where("vip_order.status = ?", model.VIPOrderStatusPaid).
		Where("user_membership.id IS NULL").
		Count(&paidWithoutMembership).Error; err != nil {
		return failItem("vip_order_fulfillment", "会员订单发放", "查询缺失会员权益的已支付订单失败: "+err.Error())
	}
	if err := s.db.Model(&model.VIPOrder{}).
		Joins("JOIN vip_plan ON vip_plan.id = vip_order.plan_id").
		Joins("LEFT JOIN user_points_ledger ON user_points_ledger.user_id = vip_order.user_id AND user_points_ledger.biz_type = ? AND user_points_ledger.biz_id = vip_order.order_no", PointsBizVIPGift).
		Where("vip_order.status = ? AND vip_plan.points > 0", model.VIPOrderStatusPaid).
		Where("user_points_ledger.id IS NULL").
		Count(&paidGiftWithoutLedger).Error; err != nil {
		return failItem("vip_order_fulfillment", "会员订单发放", "查询缺失赠送算力流水的已支付订单失败: "+err.Error())
	}
	if paidWithoutPlan == 0 && paidWithoutMembership == 0 && paidGiftWithoutLedger == 0 {
		return okItem("vip_order_fulfillment", "会员订单发放", "已支付VIP订单已发放会员权益和套餐赠送算力")
	}
	issues := make([]string, 0, 3)
	if paidWithoutPlan > 0 {
		issues = append(issues, "已支付订单套餐不存在"+strconv.FormatInt(paidWithoutPlan, 10)+"笔")
	}
	if paidWithoutMembership > 0 {
		issues = append(issues, "已支付订单缺会员权益"+strconv.FormatInt(paidWithoutMembership, 10)+"笔")
	}
	if paidGiftWithoutLedger > 0 {
		issues = append(issues, "已支付订单缺赠送算力流水"+strconv.FormatInt(paidGiftWithoutLedger, 10)+"笔")
	}
	message := strings.Join(issues, "；") + "，上线前请重新同步支付回调或人工补发会员权益和算力流水"
	if s.cfg.IsProduction() {
		return failItem("vip_order_fulfillment", "会员订单发放", message)
	}
	return warnItem("vip_order_fulfillment", "会员订单发放", message)
}

func vipOrderFulfillmentIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("vip_order_fulfillment", "会员订单发放", message)
	}
	return warnItem("vip_order_fulfillment", "会员订单发放", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkMembershipExpiration() ProductionCheckItem {
	if s.db == nil {
		return failItem("membership_expiration", "会员到期状态", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.UserMembership{}) {
		return membershipExpirationIssueItem(s.cfg.IsProduction(), "缺少会员权益表user_membership，请先执行数据库迁移")
	}
	var expiredActive int64
	if err := s.db.Model(&model.UserMembership{}).
		Where("status = ? AND expire_at <= ?", model.MembershipStatusActive, time.Now()).
		Count(&expiredActive).Error; err != nil {
		return failItem("membership_expiration", "会员到期状态", "查询过期待同步会员失败: "+err.Error())
	}
	if expiredActive == 0 {
		return okItem("membership_expiration", "会员到期状态", "没有已过期但仍标记有效的会员")
	}
	message := "存在已过期但仍标记有效的会员" + strconv.FormatInt(expiredActive, 10) + "个，请执行会员到期状态同步"
	if s.cfg.IsProduction() {
		return failItem("membership_expiration", "会员到期状态", message)
	}
	return warnItem("membership_expiration", "会员到期状态", message)
}

func membershipExpirationIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("membership_expiration", "会员到期状态", message)
	}
	return warnItem("membership_expiration", "会员到期状态", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkPointsAccountAnomalies() ProductionCheckItem {
	if s.db == nil {
		return failItem("points_account_anomalies", "算力账户异常", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.UserPointsAccount{}) {
		return pointsAccountAnomaliesIssueItem(s.cfg.IsProduction(), "缺少算力账户表user_points_account，请先执行数据库迁移")
	}
	if !s.db.Migrator().HasTable(&model.UserPointsLedger{}) {
		return pointsAccountAnomaliesIssueItem(s.cfg.IsProduction(), "缺少算力流水表user_points_ledger，请先执行数据库迁移")
	}
	summary, err := NewPointsService(s.db).AnomalySummary(1000)
	if err != nil {
		return failItem("points_account_anomalies", "算力账户异常", "查询算力账户异常失败: "+err.Error())
	}
	if summary.NegativeAccounts == 0 && summary.FrozenAccounts == 0 && summary.LedgerBalanceDrift == 0 && summary.LargeChanges == 0 {
		return okItem("points_account_anomalies", "算力账户异常", "无负余额、冻结余额、余额/流水不一致或大额变动")
	}
	issues := make([]string, 0, 4)
	if summary.NegativeAccounts > 0 {
		issues = append(issues, "负余额账户"+strconv.FormatInt(summary.NegativeAccounts, 10)+"个")
	}
	if summary.FrozenAccounts > 0 {
		issues = append(issues, "存在冻结余额账户"+strconv.FormatInt(summary.FrozenAccounts, 10)+"个")
	}
	if summary.LedgerBalanceDrift > 0 {
		issues = append(issues, "账户余额与最新流水不一致"+strconv.FormatInt(summary.LedgerBalanceDrift, 10)+"个")
	}
	if summary.LargeChanges > 0 {
		issues = append(issues, "大额算力变动"+strconv.FormatInt(summary.LargeChanges, 10)+"笔")
	}
	message := strings.Join(issues, "；") + "，上线前请核对历史算力迁移、补偿流水和异常账户"
	if s.cfg.IsProduction() && (summary.NegativeAccounts > 0 || summary.LedgerBalanceDrift > 0) {
		return failItem("points_account_anomalies", "算力账户异常", message)
	}
	return warnItem("points_account_anomalies", "算力账户异常", message)
}

func pointsAccountAnomaliesIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("points_account_anomalies", "算力账户异常", message)
	}
	return warnItem("points_account_anomalies", "算力账户异常", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkContentSafety() ProductionCheckItem {
	cfg := ContentSafetyConfigFromSettings(s.setting)
	provider := normalizeContentSafetyProvider(cfg.Provider)
	if !cfg.Enabled {
		message := "内容安全审核已关闭，用户上传和AI结果需要人工兜底审核"
		if s.cfg.IsProduction() {
			return failItem("content_safety", "内容安全", message)
		}
		return warnItem("content_safety", "内容安全", message+"；仅适合本地预览")
	}
	if provider == "http" {
		if strings.TrimSpace(cfg.Endpoint) == "" {
			return contentSafetyIssueItem(s.cfg.IsProduction(), "HTTP内容审核网关地址不能为空")
		}
		if issue := config.ProductionPublicHTTPSURLIssue(cfg.Endpoint); issue != "" {
			return contentSafetyIssueItem(s.cfg.IsProduction(), "HTTP内容审核网关地址"+issue)
		}
		if cfg.TimeoutMS < 500 || cfg.TimeoutMS > 30000 {
			return contentSafetyIssueItem(s.cfg.IsProduction(), "HTTP内容审核超时必须在500到30000ms之间")
		}
		return okItem("content_safety", "内容安全", "HTTP内容审核网关已配置")
	}
	if provider == "local" {
		if len(normalizeContentSafetyWords(cfg.SensitiveWords)) == 0 {
			message := "当前仅启用本地敏感词审核且未配置敏感词，生产前建议接入第三方内容审核网关"
			if s.cfg.IsProduction() {
				return warnItem("content_safety", "内容安全", message)
			}
			return warnItem("content_safety", "内容安全", message+"；仅适合本地预览")
		}
		return warnItem("content_safety", "内容安全", "当前使用本地敏感词审核，生产前建议接入第三方内容审核网关")
	}
	return contentSafetyIssueItem(s.cfg.IsProduction(), "未知内容安全服务商: "+provider)
}

func contentSafetyIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("content_safety", "内容安全", message)
	}
	return warnItem("content_safety", "内容安全", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkAssetURLs() ProductionCheckItem {
	if s.db == nil {
		return failItem("asset_urls", "作品访问地址", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.UserAsset{}) {
		return assetURLsIssueItem(s.cfg.IsProduction(), "缺少作品资产表user_asset，请先执行数据库迁移")
	}
	var emptyURLs, localURLs, nonHTTPSURLs, outsidePublicURL int64
	if err := s.db.Model(&model.UserAsset{}).
		Where("deleted_at IS NULL AND (url IS NULL OR url = '')").
		Count(&emptyURLs).Error; err != nil {
		return failItem("asset_urls", "作品访问地址", "查询空作品地址失败: "+err.Error())
	}
	if err := s.db.Model(&model.UserAsset{}).
		Where("deleted_at IS NULL").
		Where(localAssetURLWhereClause(), localAssetURLWhereArgs()...).
		Count(&localURLs).Error; err != nil {
		return failItem("asset_urls", "作品访问地址", "查询本地上传地址失败: "+err.Error())
	}
	if s.cfg.IsProduction() {
		httpLike := "http://%"
		if err := s.db.Model(&model.UserAsset{}).
			Where("deleted_at IS NULL AND (url LIKE ? OR thumb_url LIKE ?)", httpLike, httpLike).
			Count(&nonHTTPSURLs).Error; err != nil {
			return failItem("asset_urls", "作品访问地址", "查询非HTTPS作品地址失败: "+err.Error())
		}
		if publicURL := strings.TrimRight(strings.TrimSpace(s.cfg.Storage.PublicURL), "/"); publicURL != "" && config.IsObjectStorageDriver(config.NormalizeStorageDriver(s.cfg.Storage.Driver)) {
			if err := s.db.Model(&model.UserAsset{}).
				Where("deleted_at IS NULL").
				Where("(url <> '' AND url NOT LIKE ?) OR (thumb_url <> '' AND thumb_url NOT LIKE ?)", publicURL+"%", publicURL+"%").
				Count(&outsidePublicURL).Error; err != nil {
				return failItem("asset_urls", "作品访问地址", "查询非CDN作品地址失败: "+err.Error())
			}
		}
	}
	if emptyURLs == 0 && localURLs == 0 && nonHTTPSURLs == 0 && outsidePublicURL == 0 {
		return okItem("asset_urls", "作品访问地址", "未删除作品地址已配置，未发现本地上传地址或生产非HTTPS/CDN地址")
	}
	issues := make([]string, 0, 4)
	if emptyURLs > 0 {
		issues = append(issues, "空作品地址"+strconv.FormatInt(emptyURLs, 10)+"个")
	}
	if localURLs > 0 {
		issues = append(issues, "本地uploads地址"+strconv.FormatInt(localURLs, 10)+"个")
	}
	if nonHTTPSURLs > 0 {
		issues = append(issues, "非HTTPS作品地址"+strconv.FormatInt(nonHTTPSURLs, 10)+"个")
	}
	if outsidePublicURL > 0 {
		issues = append(issues, "未使用storage.public_url前缀"+strconv.FormatInt(outsidePublicURL, 10)+"个")
	}
	message := strings.Join(issues, "；") + "，上线前请迁移作品文件到对象存储/CDN并修复URL"
	if s.cfg.IsProduction() {
		return failItem("asset_urls", "作品访问地址", message)
	}
	return warnItem("asset_urls", "作品访问地址", message)
}

func assetURLsIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("asset_urls", "作品访问地址", message)
	}
	return warnItem("asset_urls", "作品访问地址", message+"；仅适合本地预览")
}

func localAssetURLWhereClause() string {
	patterns := localAssetURLPatterns()
	parts := make([]string, 0, len(patterns)*2)
	for range patterns {
		parts = append(parts, "url LIKE ?", "thumb_url LIKE ?")
	}
	return "(" + strings.Join(parts, " OR ") + ")"
}

func localAssetURLWhereArgs() []any {
	patterns := localAssetURLPatterns()
	args := make([]any, 0, len(patterns)*2)
	for _, pattern := range patterns {
		args = append(args, pattern, pattern)
	}
	return args
}

func localAssetURLPatterns() []string {
	return []string{
		"/uploads/%",
		"http://localhost%/uploads/%",
		"https://localhost%/uploads/%",
		"http://127.0.0.1%/uploads/%",
		"https://127.0.0.1%/uploads/%",
		"http://api.local%/uploads/%",
		"https://api.local%/uploads/%",
	}
}

func (s *ProductionCheckService) checkAssetAuditBacklog() ProductionCheckItem {
	if s.db == nil {
		return failItem("asset_audit_backlog", "作品审核积压", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.UserAsset{}) {
		return assetAuditBacklogIssueItem(s.cfg.IsProduction(), "缺少作品资产表user_asset，请先执行数据库迁移")
	}
	cutoff := time.Now().Add(-ProductionCheckPendingAssetAuditWarnAfter)
	var stalePending, pendingTotal int64
	if err := s.db.Model(&model.UserAsset{}).
		Where("audit_status = ? AND deleted_at IS NULL AND created_at < ?", model.AssetAuditPending, cutoff).
		Count(&stalePending).Error; err != nil {
		return failItem("asset_audit_backlog", "作品审核积压", "查询超时待审核作品失败: "+err.Error())
	}
	if err := s.db.Model(&model.UserAsset{}).
		Where("audit_status = ? AND deleted_at IS NULL", model.AssetAuditPending).
		Count(&pendingTotal).Error; err != nil {
		return failItem("asset_audit_backlog", "作品审核积压", "查询待审核作品总量失败: "+err.Error())
	}
	if stalePending == 0 && pendingTotal <= ProductionCheckPendingAssetAuditMaxCount {
		return okItem("asset_audit_backlog", "作品审核积压", "无超时待审核作品，待审核总量在可控范围内")
	}
	issues := make([]string, 0, 2)
	if stalePending > 0 {
		issues = append(issues, "待审核超过24小时"+strconv.FormatInt(stalePending, 10)+"个")
	}
	if pendingTotal > ProductionCheckPendingAssetAuditMaxCount {
		issues = append(issues, "待审核总量"+strconv.FormatInt(pendingTotal, 10)+"个超过"+strconv.Itoa(ProductionCheckPendingAssetAuditMaxCount)+"个")
	}
	message := strings.Join(issues, "；") + "，上线前请处理作品审核队列或确认第三方内容审核已稳定接入"
	if s.cfg.IsProduction() {
		return failItem("asset_audit_backlog", "作品审核积压", message)
	}
	return warnItem("asset_audit_backlog", "作品审核积压", message)
}

func assetAuditBacklogIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("asset_audit_backlog", "作品审核积压", message)
	}
	return warnItem("asset_audit_backlog", "作品审核积压", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkAssetCleanupBacklog() ProductionCheckItem {
	if s.db == nil {
		return failItem("asset_cleanup_backlog", "作品清理积压", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.UserAsset{}) {
		return assetCleanupBacklogIssueItem(s.cfg.IsProduction(), "缺少作品资产表user_asset，请先执行数据库迁移")
	}
	cutoff := time.Now().AddDate(0, 0, -ProductionCheckDeletedAssetRetentionDays)
	var expiredDeleted int64
	if err := s.db.Model(&model.UserAsset{}).
		Where("deleted_at IS NOT NULL AND deleted_at < ?", cutoff).
		Count(&expiredDeleted).Error; err != nil {
		return failItem("asset_cleanup_backlog", "作品清理积压", "查询过期已删除作品失败: "+err.Error())
	}
	if expiredDeleted == 0 {
		return okItem("asset_cleanup_backlog", "作品清理积压", "没有超过保留期的已删除作品")
	}
	message := "存在已删除超过" + strconv.Itoa(ProductionCheckDeletedAssetRetentionDays) + "天的作品" + strconv.FormatInt(expiredDeleted, 10) + "个，请执行作品资产清理"
	if s.cfg.IsProduction() {
		return failItem("asset_cleanup_backlog", "作品清理积压", message)
	}
	return warnItem("asset_cleanup_backlog", "作品清理积压", message)
}

func assetCleanupBacklogIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("asset_cleanup_backlog", "作品清理积压", message)
	}
	return warnItem("asset_cleanup_backlog", "作品清理积压", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkFeedbackBacklog() ProductionCheckItem {
	if s.db == nil {
		return failItem("feedback_backlog", "反馈处理积压", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.UserFeedback{}) {
		return feedbackBacklogIssueItem(s.cfg.IsProduction(), "缺少用户反馈表user_feedback，请先执行数据库迁移")
	}
	cutoff := time.Now().Add(-ProductionCheckPendingFeedbackWarnAfter)
	var stalePending, pendingTotal int64
	if err := s.db.Model(&model.UserFeedback{}).
		Where("status = ? AND created_at < ?", model.FeedbackStatusPending, cutoff).
		Count(&stalePending).Error; err != nil {
		return failItem("feedback_backlog", "反馈处理积压", "查询超时待处理反馈失败: "+err.Error())
	}
	if err := s.db.Model(&model.UserFeedback{}).
		Where("status = ?", model.FeedbackStatusPending).
		Count(&pendingTotal).Error; err != nil {
		return failItem("feedback_backlog", "反馈处理积压", "查询待处理反馈总量失败: "+err.Error())
	}
	if stalePending == 0 && pendingTotal <= ProductionCheckPendingFeedbackMaxCount {
		return okItem("feedback_backlog", "反馈处理积压", "无超时待处理反馈，待处理总量在可控范围内")
	}
	issues := make([]string, 0, 2)
	if stalePending > 0 {
		issues = append(issues, "待处理超过48小时"+strconv.FormatInt(stalePending, 10)+"条")
	}
	if pendingTotal > ProductionCheckPendingFeedbackMaxCount {
		issues = append(issues, "待处理总量"+strconv.FormatInt(pendingTotal, 10)+"条超过"+strconv.Itoa(ProductionCheckPendingFeedbackMaxCount)+"条")
	}
	message := strings.Join(issues, "；") + "，上线前请处理用户反馈或确认客服处理流程"
	if s.cfg.IsProduction() {
		return failItem("feedback_backlog", "反馈处理积压", message)
	}
	return warnItem("feedback_backlog", "反馈处理积压", message)
}

func feedbackBacklogIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("feedback_backlog", "反馈处理积压", message)
	}
	return warnItem("feedback_backlog", "反馈处理积压", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkInviteRewardConfig() ProductionCheckItem {
	if s.db == nil {
		return failItem("invite_reward_config", "邀请奖励配置", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.InviteRewardRule{}) {
		return inviteRewardConfigIssueItem(s.cfg.IsProduction(), "缺少邀请奖励规则表invite_reward_rule，请先执行数据库迁移")
	}
	var rules []model.InviteRewardRule
	if err := s.db.Where("enabled = ?", true).Order("id asc").Find(&rules).Error; err != nil {
		return failItem("invite_reward_config", "邀请奖励配置", "查询邀请奖励规则失败: "+err.Error())
	}
	if len(rules) == 0 {
		return inviteRewardConfigIssueItem(s.cfg.IsProduction(), "没有启用的邀请奖励规则")
	}
	issues := make([]string, 0)
	for _, rule := range rules {
		name := inviteRewardRuleCheckName(rule)
		if rule.RewardPoints < 0 {
			issues = append(issues, name+"奖励算力不能为负数")
		}
		if rule.BindWindowDays <= 0 || rule.BindWindowDays > 30 {
			issues = append(issues, name+"绑定窗口建议在1到30天之间")
		}
		if rule.DailyRewardLimit <= 0 || rule.DailyRewardLimit > 200 {
			issues = append(issues, name+"邀请人每日奖励上限建议在1到200之间")
		}
		if rule.DailyIPRewardLimit <= 0 || rule.DailyIPRewardLimit > 50 {
			issues = append(issues, name+"IP每日奖励上限建议在1到50之间")
		}
		if rule.DailyDeviceRewardLimit <= 0 || rule.DailyDeviceRewardLimit > 50 {
			issues = append(issues, name+"设备每日奖励上限建议在1到50之间")
		}
		if rule.DailyPayerAccountLimit <= 0 || rule.DailyPayerAccountLimit > 20 {
			issues = append(issues, name+"支付账号每日奖励上限建议在1到20之间")
		}
		if !rule.BlockSamePhone {
			issues = append(issues, name+"未开启同手机号拦截")
		}
		if !rule.BlockSamePayerAccount {
			issues = append(issues, name+"未开启同支付账号拦截")
		}
	}
	if len(issues) == 0 {
		return okItem("invite_reward_config", "邀请奖励配置", "启用邀请奖励规则已配置基础风控阈值")
	}
	message := strings.Join(issues, "；")
	if s.cfg.IsProduction() {
		return failItem("invite_reward_config", "邀请奖励配置", message)
	}
	return warnItem("invite_reward_config", "邀请奖励配置", message)
}

func inviteRewardConfigIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("invite_reward_config", "邀请奖励配置", message)
	}
	return warnItem("invite_reward_config", "邀请奖励配置", message+"；仅适合本地预览")
}

func inviteRewardRuleCheckName(rule model.InviteRewardRule) string {
	name := strings.TrimSpace(rule.Name)
	if name == "" {
		return "规则#" + strconv.FormatUint(uint64(rule.ID), 10) + " "
	}
	return name + " "
}

func (s *ProductionCheckService) checkAITaskBacklog() ProductionCheckItem {
	if s.db == nil {
		return failItem("ai_task_backlog", "AI任务积压", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.AITask{}) {
		return aiTaskBacklogIssueItem(s.cfg.IsProduction(), "缺少AI任务表ai_tasks，请先执行数据库迁移")
	}
	now := time.Now()
	pendingCutoff := now.Add(-ProductionCheckPendingAITaskWarnAfter)
	processingCutoff := now.Add(-ProductionCheckProcessingAITaskWarnAfter)
	var stalePending, staleProcessing int64
	if err := s.db.Model(&model.AITask{}).
		Where("status = ? AND created_at < ?", model.TaskStatusPending, pendingCutoff).
		Count(&stalePending).Error; err != nil {
		return failItem("ai_task_backlog", "AI任务积压", "查询长期等待任务失败: "+err.Error())
	}
	if err := s.db.Model(&model.AITask{}).
		Where("status = ? AND COALESCE(started_at, updated_at, created_at) < ?", model.TaskStatusProcessing, processingCutoff).
		Count(&staleProcessing).Error; err != nil {
		return failItem("ai_task_backlog", "AI任务积压", "查询长期处理任务失败: "+err.Error())
	}
	if stalePending == 0 && staleProcessing == 0 {
		return okItem("ai_task_backlog", "AI任务积压", "无长期等待或长期处理中的AI任务")
	}
	issues := make([]string, 0, 2)
	if stalePending > 0 {
		issues = append(issues, "等待超过30分钟"+strconv.FormatInt(stalePending, 10)+"个")
	}
	if staleProcessing > 0 {
		issues = append(issues, "处理超过2小时"+strconv.FormatInt(staleProcessing, 10)+"个")
	}
	message := strings.Join(issues, "；") + "，请检查Asynq worker、Redis队列、AI渠道健康状态，并按任务详情人工重试或退款"
	if s.cfg.IsProduction() {
		return failItem("ai_task_backlog", "AI任务积压", message)
	}
	return warnItem("ai_task_backlog", "AI任务积压", message)
}

func aiTaskBacklogIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("ai_task_backlog", "AI任务积压", message)
	}
	return warnItem("ai_task_backlog", "AI任务积压", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkAITaskOutputs() ProductionCheckItem {
	if s.db == nil {
		return failItem("ai_task_outputs", "AI结果沉淀", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.AITask{}) {
		return aiTaskOutputsIssueItem(s.cfg.IsProduction(), "缺少AI任务表ai_tasks，请先执行数据库迁移")
	}
	if !s.db.Migrator().HasTable(&model.UserAsset{}) {
		return aiTaskOutputsIssueItem(s.cfg.IsProduction(), "缺少作品资产表user_asset，请先执行数据库迁移")
	}
	var succeededWithoutResult, mediaWithoutOutputAssets, mediaWithoutAssetRows int64
	if err := s.db.Model(&model.AITask{}).
		Where("status = ? AND (result_url IS NULL OR result_url = '')", model.TaskStatusSucceeded).
		Count(&succeededWithoutResult).Error; err != nil {
		return failItem("ai_task_outputs", "AI结果沉淀", "查询缺失结果的成功任务失败: "+err.Error())
	}
	mediaQuery := s.db.Model(&model.AITask{}).
		Where("status = ? AND task_type <> ?", model.TaskStatusSucceeded, model.TaskTypeTextGen)
	if err := mediaQuery.Session(&gorm.Session{}).
		Where("output_assets IS NULL OR output_assets = '' OR output_assets = 'null' OR output_assets = '[]'").
		Count(&mediaWithoutOutputAssets).Error; err != nil {
		return failItem("ai_task_outputs", "AI结果沉淀", "查询缺失输出资产的成功媒体任务失败: "+err.Error())
	}
	if err := mediaQuery.Session(&gorm.Session{}).
		Joins("LEFT JOIN user_asset ON user_asset.source_type = ? AND user_asset.source_id = ai_tasks.id", model.AssetSourceAITask).
		Where("user_asset.id IS NULL").
		Count(&mediaWithoutAssetRows).Error; err != nil {
		return failItem("ai_task_outputs", "AI结果沉淀", "查询缺失作品沉淀的成功媒体任务失败: "+err.Error())
	}
	if succeededWithoutResult == 0 && mediaWithoutOutputAssets == 0 && mediaWithoutAssetRows == 0 {
		return okItem("ai_task_outputs", "AI结果沉淀", "成功任务已有结果，媒体任务已沉淀输出作品")
	}
	issues := make([]string, 0, 3)
	if succeededWithoutResult > 0 {
		issues = append(issues, "成功任务缺结果"+strconv.FormatInt(succeededWithoutResult, 10)+"个")
	}
	if mediaWithoutOutputAssets > 0 {
		issues = append(issues, "成功媒体任务缺outputAssets"+strconv.FormatInt(mediaWithoutOutputAssets, 10)+"个")
	}
	if mediaWithoutAssetRows > 0 {
		issues = append(issues, "成功媒体任务缺作品资产"+strconv.FormatInt(mediaWithoutAssetRows, 10)+"个")
	}
	message := strings.Join(issues, "；") + "，上线前请修复AI结果沉淀或重新执行任务结果入库"
	if s.cfg.IsProduction() {
		return failItem("ai_task_outputs", "AI结果沉淀", message)
	}
	return warnItem("ai_task_outputs", "AI结果沉淀", message)
}

func aiTaskOutputsIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("ai_task_outputs", "AI结果沉淀", message)
	}
	return warnItem("ai_task_outputs", "AI结果沉淀", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkAIProviderCallLogs() ProductionCheckItem {
	if s.db == nil {
		return failItem("ai_provider_call_logs", "AI调用日志", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.AITask{}) {
		return aiProviderCallLogsIssueItem(s.cfg.IsProduction(), "缺少AI任务表ai_tasks，请先执行数据库迁移")
	}
	if !s.db.Migrator().HasTable(&model.ProviderCallLog{}) {
		return aiProviderCallLogsIssueItem(s.cfg.IsProduction(), "缺少Provider调用日志表provider_call_logs，请先执行数据库迁移")
	}
	var succeededWithoutSuccessfulLogs, succeededWithMockLogs, succeededWithMalformedLogs int64
	if err := s.db.Model(&model.AITask{}).
		Joins("LEFT JOIN provider_call_logs ON provider_call_logs.task_id = ai_tasks.id AND provider_call_logs.success = ? AND (provider_call_logs.call_type IS NULL OR provider_call_logs.call_type = '' OR provider_call_logs.call_type != ?)", true, model.ProviderCallTypeTaskSummary).
		Where("ai_tasks.status = ? AND provider_call_logs.id IS NULL", model.TaskStatusSucceeded).
		Count(&succeededWithoutSuccessfulLogs).Error; err != nil {
		return failItem("ai_provider_call_logs", "AI调用日志", "查询缺失成功调用日志的AI任务失败: "+err.Error())
	}
	if err := s.db.Model(&model.AITask{}).
		Joins("JOIN provider_call_logs ON provider_call_logs.task_id = ai_tasks.id").
		Where("ai_tasks.status = ? AND provider_call_logs.success = ? AND provider_call_logs.channel_type = ?", model.TaskStatusSucceeded, true, model.ChannelMock).
		Where("provider_call_logs.call_type IS NULL OR provider_call_logs.call_type = '' OR provider_call_logs.call_type != ?", model.ProviderCallTypeTaskSummary).
		Distinct("ai_tasks.id").
		Count(&succeededWithMockLogs).Error; err != nil {
		return failItem("ai_provider_call_logs", "AI调用日志", "查询mock成功调用日志失败: "+err.Error())
	}
	if err := s.db.Model(&model.ProviderCallLog{}).
		Joins("JOIN ai_tasks ON ai_tasks.id = provider_call_logs.task_id").
		Where("ai_tasks.status = ? AND provider_call_logs.success = ?", model.TaskStatusSucceeded, true).
		Where("provider_call_logs.provider_id = 0 OR provider_call_logs.channel_type IS NULL OR provider_call_logs.channel_type = ''").
		Where("provider_call_logs.call_type IS NULL OR provider_call_logs.call_type = '' OR provider_call_logs.call_type != ?", model.ProviderCallTypeTaskSummary).
		Distinct("provider_call_logs.task_id").
		Count(&succeededWithMalformedLogs).Error; err != nil {
		return failItem("ai_provider_call_logs", "AI调用日志", "查询缺失渠道身份的成功调用日志失败: "+err.Error())
	}
	if succeededWithoutSuccessfulLogs == 0 && succeededWithMockLogs == 0 && succeededWithMalformedLogs == 0 {
		return okItem("ai_provider_call_logs", "AI调用日志", "成功AI任务已有Provider成功调用日志，未发现mock或缺渠道身份的成功日志")
	}
	issues := make([]string, 0, 3)
	if succeededWithoutSuccessfulLogs > 0 {
		issues = append(issues, "成功任务缺成功调用日志"+strconv.FormatInt(succeededWithoutSuccessfulLogs, 10)+"个")
	}
	if succeededWithMockLogs > 0 {
		issues = append(issues, "成功任务含mock调用日志"+strconv.FormatInt(succeededWithMockLogs, 10)+"个")
	}
	if succeededWithMalformedLogs > 0 {
		issues = append(issues, "成功调用日志缺渠道身份"+strconv.FormatInt(succeededWithMalformedLogs, 10)+"个")
	}
	message := strings.Join(issues, "；") + "，上线前请确认成功任务由真实AI渠道执行并补齐Provider调用日志"
	if s.cfg.IsProduction() {
		return failItem("ai_provider_call_logs", "AI调用日志", message)
	}
	return warnItem("ai_provider_call_logs", "AI调用日志", message)
}

func aiProviderCallLogsIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("ai_provider_call_logs", "AI调用日志", message)
	}
	return warnItem("ai_provider_call_logs", "AI调用日志", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkCommerceSuiteIntegrity() ProductionCheckItem {
	if s.db == nil {
		return failItem("commerce_suite_integrity", "电商套图验收", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.AITask{}) {
		return commerceSuiteIntegrityIssueItem(s.cfg.IsProduction(), "缺少AI任务表ai_tasks，请先执行数据库迁移")
	}
	if !s.db.Migrator().HasTable(&model.UserAsset{}) {
		return commerceSuiteIntegrityIssueItem(s.cfg.IsProduction(), "缺少作品资产表user_asset，请先执行数据库迁移")
	}
	if !s.db.Migrator().HasTable(&model.ProviderCallLog{}) {
		return commerceSuiteIntegrityIssueItem(s.cfg.IsProduction(), "缺少Provider调用日志表provider_call_logs，请先执行数据库迁移")
	}
	var tasks []model.AITask
	if err := s.db.Select("id", "user_id", "task_type", "tool_code", "status", "input_params", "output_assets", "result_url").
		Where("status = ? AND task_type = ? AND tool_code = ?", model.TaskStatusSucceeded, model.TaskTypeImageGen, "commerce_set").
		Order("id desc").
		Limit(50).
		Find(&tasks).Error; err != nil {
		return failItem("commerce_suite_integrity", "电商套图验收", "查询成功电商套图任务失败: "+err.Error())
	}
	if len(tasks) == 0 {
		return okItem("commerce_suite_integrity", "电商套图验收", "暂无成功电商套图任务，真实联调完成后需复核运营闭环")
	}
	issues := make([]string, 0)
	for _, task := range tasks {
		if taskIssue := s.checkSingleCommerceSuiteTask(task); taskIssue != "" {
			issues = append(issues, taskIssue)
		}
	}
	if len(issues) == 0 {
		return okItem("commerce_suite_integrity", "电商套图验收", "成功电商套图的manifest、outputAssets、作品资产和suite_item/task_summary日志一致")
	}
	message := "成功电商套图存在闭环缺口：" + strings.Join(limitStrings(issues, 5), "；") + "，上线前请重新生成或修复任务结果、作品资产和Provider调用日志"
	if s.cfg.IsProduction() {
		return failItem("commerce_suite_integrity", "电商套图验收", message)
	}
	return warnItem("commerce_suite_integrity", "电商套图验收", message)
}

func commerceSuiteIntegrityIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("commerce_suite_integrity", "电商套图验收", message)
	}
	return warnItem("commerce_suite_integrity", "电商套图验收", message+"；仅适合本地预览")
}

func (s *ProductionCheckService) checkSingleCommerceSuiteTask(task model.AITask) string {
	params := make(map[string]any)
	_ = json.Unmarshal([]byte(task.InputParams), &params)
	expected := expectedCommerceSuiteCount(params)
	manifest, manifestErr := parseCommerceSuiteManifest(task.ResultURL)
	if expected <= 0 && manifestErr == nil {
		if len(manifest.Items) > 0 {
			expected = len(manifest.Items)
		} else if manifest.Generated > 0 {
			expected = manifest.Generated
		}
	}
	issues := make([]string, 0, 8)
	if expected <= 0 {
		issues = append(issues, "缺少套图目标张数")
	}
	if manifestErr != nil {
		issues = append(issues, manifestErr.Error())
	} else {
		if manifest.Kind != "commerce_suite" {
			issues = append(issues, "manifest.kind不是commerce_suite")
		}
		if manifest.ToolCode != "" && manifest.ToolCode != "commerce_set" {
			issues = append(issues, "manifest.toolCode不是commerce_set")
		}
		if expected > 0 && len(manifest.Items) != expected {
			issues = append(issues, "manifest.items数量"+strconv.Itoa(len(manifest.Items))+"不等于目标"+strconv.Itoa(expected))
		}
		if expected > 0 && manifest.Generated != expected {
			issues = append(issues, "manifest.generated数量"+strconv.Itoa(manifest.Generated)+"不等于目标"+strconv.Itoa(expected))
		}
		if missing := missingCommerceSuiteManifestURLs(manifest.Items); missing > 0 {
			issues = append(issues, "manifest空图片URL"+strconv.Itoa(missing)+"张")
		}
	}
	outputAssetIDs := assetIDsFromProductionCheckJSON(task.OutputAssets)
	if expected > 0 && len(outputAssetIDs) != expected {
		issues = append(issues, "outputAssets数量"+strconv.Itoa(len(outputAssetIDs))+"不等于目标"+strconv.Itoa(expected))
	}
	if expected > 0 {
		if count, err := s.countCommerceSuiteAssets(task, expected); err != nil {
			issues = append(issues, "查询作品资产失败: "+err.Error())
		} else if int(count) != expected {
			issues = append(issues, "作品资产数量"+strconv.FormatInt(count, 10)+"不等于目标"+strconv.Itoa(expected))
		}
		if count, err := s.countCommerceSuiteSuccessItems(task, expected); err != nil {
			issues = append(issues, "查询suite_item日志失败: "+err.Error())
		} else if int(count) != expected {
			issues = append(issues, "成功suite_item日志"+strconv.FormatInt(count, 10)+"条不等于目标"+strconv.Itoa(expected))
		}
	}
	if count, err := s.countCommerceSuiteSummaryLogs(task.ID); err != nil {
		issues = append(issues, "查询task_summary日志失败: "+err.Error())
	} else if count == 0 {
		issues = append(issues, "缺少成功task_summary日志")
	}
	if len(issues) == 0 {
		return ""
	}
	return "任务" + strconv.FormatUint(uint64(task.ID), 10) + "：" + strings.Join(issues, "、")
}

type commerceSuiteManifestForCheck struct {
	Kind      string                              `json:"kind"`
	ToolCode  string                              `json:"toolCode"`
	Generated int                                 `json:"generated"`
	Items     []commerceSuiteManifestItemForCheck `json:"items"`
}

type commerceSuiteManifestItemForCheck struct {
	Index int    `json:"index"`
	Label string `json:"label"`
	URL   string `json:"url"`
}

func parseCommerceSuiteManifest(raw string) (commerceSuiteManifestForCheck, error) {
	var manifest commerceSuiteManifestForCheck
	if strings.TrimSpace(raw) == "" {
		return manifest, errProductionCheck("缺少commerce_suite manifest")
	}
	if err := json.Unmarshal([]byte(raw), &manifest); err != nil {
		return manifest, errProductionCheck("resultUrl不是commerce_suite JSON")
	}
	if len(manifest.Items) == 0 {
		return manifest, errProductionCheck("manifest.items为空")
	}
	return manifest, nil
}

func expectedCommerceSuiteCount(params map[string]any) int {
	if count := intFromProductionCheckValue(params["outputCount"]); count > 0 {
		return count
	}
	items, ok := params["structure"].([]any)
	if !ok {
		return 0
	}
	total := 0
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		total += intFromProductionCheckValue(item["count"])
	}
	return total
}

func intFromProductionCheckValue(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case json.Number:
		out, _ := typed.Int64()
		return int(out)
	case string:
		out, _ := strconv.Atoi(strings.TrimSpace(typed))
		return out
	default:
		return 0
	}
}

func missingCommerceSuiteManifestURLs(items []commerceSuiteManifestItemForCheck) int {
	missing := 0
	for _, item := range items {
		if strings.TrimSpace(item.URL) == "" {
			missing++
		}
	}
	return missing
}

func assetIDsFromProductionCheckJSON(raw string) []uint {
	var ids []uint
	if err := json.Unmarshal([]byte(raw), &ids); err == nil {
		return ids
	}
	return nil
}

func (s *ProductionCheckService) countCommerceSuiteAssets(task model.AITask, _ int) (int64, error) {
	var count int64
	err := s.db.Model(&model.UserAsset{}).
		Where("user_id = ? AND asset_type = ? AND deleted_at IS NULL", task.UserID, model.AssetTypeImage).
		Where(
			"(source_type = ? AND source_id = ?) OR (source_type = ? AND source_id > ? AND source_id < ?)",
			model.AssetSourceAITask,
			task.ID,
			model.AssetSourceAITaskSuite,
			task.ID*1000,
			(task.ID+1)*1000,
		).
		Count(&count).Error
	return count, err
}

func (s *ProductionCheckService) countCommerceSuiteSuccessItems(task model.AITask, _ int) (int64, error) {
	var directCount int64
	if err := s.db.Model(&model.ProviderCallLog{}).
		Where("task_id = ? AND call_type = ? AND success = ? AND suite_index > 0", task.ID, model.ProviderCallTypeSuiteItem, true).
		Count(&directCount).Error; err != nil {
		return 0, err
	}
	retryIDs, err := s.successfulCommerceSuiteRetryTaskIDs(task.ID)
	if err != nil {
		return 0, err
	}
	if len(retryIDs) == 0 {
		return directCount, nil
	}
	var retryCount int64
	if err := s.db.Model(&model.ProviderCallLog{}).
		Where("task_id IN ? AND call_type = ? AND success = ? AND suite_index > 0", retryIDs, model.ProviderCallTypeSuiteItem, true).
		Count(&retryCount).Error; err != nil {
		return 0, err
	}
	return directCount + retryCount, nil
}

func (s *ProductionCheckService) successfulCommerceSuiteRetryTaskIDs(parentID uint) ([]uint, error) {
	var tasks []model.AITask
	if err := s.db.Select("id", "input_params").
		Where("status = ? AND task_type = ? AND tool_code = ?", model.TaskStatusSucceeded, model.TaskTypeImageGen, "commerce_set").
		Where("input_params LIKE ?", "%retryParentTaskId%").
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	ids := make([]uint, 0, len(tasks))
	for _, task := range tasks {
		params := make(map[string]any)
		if err := json.Unmarshal([]byte(task.InputParams), &params); err != nil {
			continue
		}
		if uint(intFromProductionCheckValue(params["retryParentTaskId"])) == parentID {
			ids = append(ids, task.ID)
		}
	}
	return ids, nil
}

func (s *ProductionCheckService) countCommerceSuiteSummaryLogs(taskID uint) (int64, error) {
	var count int64
	err := s.db.Model(&model.ProviderCallLog{}).
		Where("task_id = ? AND call_type = ? AND success = ?", taskID, model.ProviderCallTypeTaskSummary, true).
		Count(&count).Error
	return count, err
}

type productionCheckError string

func (e productionCheckError) Error() string {
	return string(e)
}

func errProductionCheck(message string) error {
	return productionCheckError(message)
}

func (s *ProductionCheckService) checkAuditLogRetention() ProductionCheckItem {
	if s.db == nil {
		return failItem("audit_log_retention", "审计日志保留", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.AdminAuditLog{}) {
		return auditLogRetentionIssueItem(s.cfg.IsProduction(), "缺少审计日志表admin_audit_log，请先执行数据库迁移")
	}
	retentionDays := AuditRetentionDaysFromSettings(s.setting)
	cutoff := time.Now().AddDate(0, 0, -retentionDays)
	var expiredLogs int64
	if err := s.db.Model(&model.AdminAuditLog{}).
		Where("created_at < ?", cutoff).
		Count(&expiredLogs).Error; err != nil {
		return failItem("audit_log_retention", "审计日志保留", "查询过期审计日志失败: "+err.Error())
	}
	if expiredLogs == 0 {
		return okItem("audit_log_retention", "审计日志保留", "没有超过保留天数的审计日志")
	}
	message := "存在超过" + strconv.Itoa(retentionDays) + "天保留期的审计日志" + strconv.FormatInt(expiredLogs, 10) + "条，请检查自动清理或执行手动清理"
	if s.cfg.IsProduction() {
		return failItem("audit_log_retention", "审计日志保留", message)
	}
	return warnItem("audit_log_retention", "审计日志保留", message)
}

func auditLogRetentionIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("audit_log_retention", "审计日志保留", message)
	}
	return warnItem("audit_log_retention", "审计日志保留", message+"；仅适合本地预览")
}

func validateAnyPaymentMaterial(requiredLabel string, alternatives []paymentMaterial, production bool) string {
	for _, alternative := range alternatives {
		inline := strings.TrimSpace(alternative.inline)
		if inline != "" && production && config.IsPlaceholderValue(inline) {
			return alternative.field + "不能使用占位值"
		}
		if inline != "" {
			return ""
		}
	}
	pathIssues := make([]string, 0, len(alternatives))
	hasPath := false
	for _, alternative := range alternatives {
		path := strings.TrimSpace(alternative.path)
		if path == "" {
			continue
		}
		if production && config.IsPlaceholderValue(path) {
			pathIssues = append(pathIssues, alternative.field+"不能使用占位路径")
			continue
		}
		hasPath = true
		raw, err := os.ReadFile(path)
		if err != nil {
			pathIssues = append(pathIssues, alternative.field+"不可读取: "+err.Error())
			continue
		}
		if strings.TrimSpace(string(raw)) == "" {
			pathIssues = append(pathIssues, alternative.field+"为空文件")
			continue
		}
		return ""
	}
	if hasPath {
		return strings.Join(pathIssues, "; ")
	}
	return requiredLabel + "不能为空"
}

func normalizePaymentProtocol(name string, protocol string) string {
	protocol = strings.ToLower(strings.TrimSpace(protocol))
	if name == "wechat" && protocol == "wechat_v3" {
		return "wechat_v3"
	}
	if name == "alipay" && isAlipayAppPaymentProtocol(protocol) {
		return "alipay_app"
	}
	return "signed_json"
}

func isAlipayAppPaymentProtocol(protocol string) bool {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "alipay_app", "app", "rsa2", "alipay_rsa2":
		return true
	default:
		return false
	}
}

func (s *ProductionCheckService) checkAIProviderSecret() ProductionCheckItem {
	secret := strings.TrimSpace(os.Getenv("AI_PROVIDER_SECRET"))
	if secret == "" {
		if s.cfg.IsProduction() {
			return failItem("ai_provider_secret", "AI密钥加密", "生产环境必须配置AI_PROVIDER_SECRET")
		}
		return warnItem("ai_provider_secret", "AI密钥加密", "未配置AI_PROVIDER_SECRET，本地仅适合开发")
	}
	if s.cfg.IsProduction() && len(secret) < 32 {
		return failItem("ai_provider_secret", "AI密钥加密", "生产环境AI_PROVIDER_SECRET长度必须不少于32位")
	}
	if s.cfg.IsProduction() && config.IsPlaceholderValue(secret) {
		return failItem("ai_provider_secret", "AI密钥加密", "生产环境AI_PROVIDER_SECRET不能使用占位值")
	}
	return okItem("ai_provider_secret", "AI密钥加密", "AI_PROVIDER_SECRET已配置")
}

func (s *ProductionCheckService) checkAIProviders() ProductionCheckItem {
	if s.db == nil {
		return failItem("ai_providers", "AI渠道", "数据库未初始化")
	}
	var enabled int64
	if err := s.db.Model(&model.AIProvider{}).Where("enabled = ?", true).Count(&enabled).Error; err != nil {
		return failItem("ai_providers", "AI渠道", "查询AI渠道失败: "+err.Error())
	}
	if enabled == 0 {
		return failItem("ai_providers", "AI渠道", "没有启用的AI渠道")
	}
	columns := aiProviderRuntimeColumns{
		baseURL:      s.db.Migrator().HasColumn(&model.AIProvider{}, "base_url"),
		timeoutMS:    s.db.Migrator().HasColumn(&model.AIProvider{}, "timeout_ms"),
		rateLimitQPS: s.db.Migrator().HasColumn(&model.AIProvider{}, "rate_limit_qps"),
		secretRef:    s.db.Migrator().HasColumn(&model.AIProvider{}, "secret_ref"),
	}
	selectFields := []string{"id", "name", "channel_type", "config_json", "health_status", "last_health_check"}
	hasLastTestAt := s.db.Migrator().HasColumn(&model.AIProvider{}, "last_test_at")
	if hasLastTestAt {
		selectFields = append(selectFields, "last_test_at")
	}
	if columns.baseURL {
		selectFields = append(selectFields, "base_url")
	}
	if columns.timeoutMS {
		selectFields = append(selectFields, "timeout_ms")
	}
	if columns.rateLimitQPS {
		selectFields = append(selectFields, "rate_limit_qps")
	}
	if columns.secretRef {
		selectFields = append(selectFields, "secret_ref")
	}
	var providers []model.AIProvider
	if err := s.db.Select(strings.Join(selectFields, ",")).
		Where("enabled = ?", true).
		Find(&providers).Error; err != nil {
		return failItem("ai_providers", "AI渠道", "读取AI渠道配置失败: "+err.Error())
	}
	realProviders := make([]model.AIProvider, 0, len(providers))
	mockProviders := make([]string, 0)
	for _, provider := range providers {
		if err := validateAIProviderConfigJSON(provider.ConfigJSON); err != nil {
			return failItem("ai_providers", "AI渠道", "渠道扩展配置存在风险: "+provider.Name+" "+err.Error())
		}
		if provider.ChannelType == model.ChannelMock {
			mockProviders = append(mockProviders, aiProviderDisplayName(provider))
		} else {
			realProviders = append(realProviders, provider)
		}
	}
	if s.cfg.IsProduction() && len(realProviders) == 0 {
		return failItem("ai_providers", "AI渠道", "生产环境必须配置至少一个非mock AI渠道")
	}
	if s.cfg.IsProduction() && len(mockProviders) > 0 {
		return failItem("ai_providers", "AI渠道", "生产环境不能启用mock AI渠道: "+strings.Join(mockProviders, ","))
	}
	if len(realProviders) == 0 {
		return warnItem("ai_providers", "AI渠道", "当前仅启用mock AI渠道")
	}
	var untested, unchecked, down, runtimeIssues []string
	for _, provider := range realProviders {
		runtimeIssues = append(runtimeIssues, validateAIProviderRuntimeConfig(provider, s.cfg.IsProduction(), columns)...)
		if !hasLastTestAt || provider.LastTestAt == nil {
			untested = append(untested, provider.Name)
		}
		if provider.LastHealthCheck == nil {
			unchecked = append(unchecked, provider.Name)
		}
		if provider.HealthStatus == model.HealthDown {
			down = append(down, provider.Name)
		}
	}
	if len(untested) > 0 || len(unchecked) > 0 || len(down) > 0 || len(runtimeIssues) > 0 {
		var issues []string
		if len(runtimeIssues) > 0 {
			issues = append(issues, "运行配置不完整: "+strings.Join(runtimeIssues, "; "))
		}
		if len(untested) > 0 {
			issues = append(issues, "未执行测试调用: "+strings.Join(untested, ","))
		}
		if len(unchecked) > 0 {
			issues = append(issues, "未执行健康检查: "+strings.Join(unchecked, ","))
		}
		if len(down) > 0 {
			issues = append(issues, "健康状态down: "+strings.Join(down, ","))
		}
		message := strings.Join(issues, "; ")
		if s.cfg.IsProduction() {
			return failItem("ai_providers", "AI渠道", message)
		}
		return warnItem("ai_providers", "AI渠道", message)
	}
	if len(mockProviders) > 0 {
		return warnItem("ai_providers", "AI渠道", "已启用真实AI渠道，但仍保留启用的mock AI渠道: "+strings.Join(mockProviders, ","))
	}
	return okItem("ai_providers", "AI渠道", "已启用真实AI渠道")
}

func (s *ProductionCheckService) checkAIImageStorageReadiness() ProductionCheckItem {
	if s.db == nil {
		return failItem("ai_image_storage", "AI图片素材访问", "数据库未初始化")
	}
	var providers []model.AIProvider
	if err := s.db.Select("id,name,capability,channel_type,config_json,enabled").
		Where("enabled = ? AND capability = ? AND channel_type <> ?", true, model.TaskTypeImageGen, model.ChannelMock).
		Find(&providers).Error; err != nil {
		return failItem("ai_image_storage", "AI图片素材访问", "查询图片AI渠道失败: "+err.Error())
	}
	if len(providers) == 0 {
		return okItem("ai_image_storage", "AI图片素材访问", "未启用真实图片AI渠道，暂不要求参考图公网访问")
	}
	driver := config.NormalizeStorageDriver(s.cfg.Storage.Driver)
	publicURL := strings.TrimSpace(s.cfg.Storage.PublicURL)
	var issues []string
	if !config.IsObjectStorageDriver(driver) {
		if publicURL == "" {
			issues = append(issues, "当前使用本地存储且未配置storage.public_url，真实图片上游无法直接访问用户上传参考图")
		} else if issue := aiImageStoragePublicURLIssue(publicURL, s.cfg.IsProduction()); issue != "" {
			issues = append(issues, "本地存储Public URL"+issue)
		}
	} else if publicURL == "" {
		issues = append(issues, "对象存储缺少storage.public_url，图片结果和用户上传参考图无法稳定对外访问")
	} else if issue := aiImageStoragePublicURLIssue(publicURL, s.cfg.IsProduction()); issue != "" {
		issues = append(issues, "storage.public_url"+issue)
	}
	if hasXAIImageProvider(providers) {
		if publicURL == "" || aiImageStoragePublicURLIssue(publicURL, true) != "" {
			issues = append(issues, "xAI图片参考图使用JSON URL链路，storage.public_url必须是公网HTTPS")
		}
	}
	if len(issues) == 0 {
		return okItem("ai_image_storage", "AI图片素材访问", "真实图片AI渠道的素材访问地址已配置")
	}
	message := strings.Join(issues, "；") + "；OpenAI/StepFun参考图可由后端下载后multipart转发，但后端仍必须能访问用户上传素材"
	if s.cfg.IsProduction() {
		return failItem("ai_image_storage", "AI图片素材访问", message)
	}
	return warnItem("ai_image_storage", "AI图片素材访问", message)
}

func aiImageStoragePublicURLIssue(raw string, production bool) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "不能为空"
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "格式无效"
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "仅支持HTTP/HTTPS"
	}
	if production {
		if issue := config.ProductionPublicHTTPSURLIssue(raw); issue != "" {
			return issue
		}
	}
	if production && config.IsPlaceholderHostname(parsed.Hostname()) {
		return "不能使用示例或占位域名"
	}
	return ""
}

func hasXAIImageProvider(providers []model.AIProvider) bool {
	for _, provider := range providers {
		if strings.Contains(providerProfileNames(provider.ConfigJSON), "xai_grok_imagine_image_quality") {
			return true
		}
	}
	return false
}

func providerProfileNames(configJSON string) string {
	var payload map[string]any
	if err := json.Unmarshal([]byte(configJSON), &payload); err != nil {
		return strings.ToLower(configJSON)
	}
	values := make([]string, 0, 2)
	for _, key := range []string{"modelProfile", "requestMode"} {
		if value, ok := payload[key].(string); ok {
			values = append(values, value)
		}
	}
	return strings.ToLower(strings.Join(values, " "))
}

type aiProviderRuntimeColumns struct {
	baseURL      bool
	timeoutMS    bool
	rateLimitQPS bool
	secretRef    bool
}

func validateAIProviderRuntimeConfig(provider model.AIProvider, production bool, columns aiProviderRuntimeColumns) []string {
	var issues []string
	name := aiProviderCheckName(provider)
	if !columns.baseURL {
		issues = append(issues, name+"缺少base_url字段，请先执行数据库迁移")
	} else {
		issues = append(issues, validateAIProviderBaseURL(name, provider.BaseURL, production)...)
	}
	if !columns.timeoutMS {
		issues = append(issues, name+"缺少timeout_ms字段，请先执行数据库迁移")
	} else if provider.TimeoutMS < 1000 || provider.TimeoutMS > 120000 {
		issues = append(issues, name+"timeoutMs必须在1000到120000之间")
	}
	if !columns.rateLimitQPS {
		issues = append(issues, name+"缺少rate_limit_qps字段，请先执行数据库迁移")
	} else if provider.RateLimitQPS < 0 || provider.RateLimitQPS > 1000 {
		issues = append(issues, name+"rateLimitQps必须在0到1000之间")
	}
	if columns.secretRef {
		if issue := validateAIProviderSecretRef(name, provider.SecretRef, production); issue != "" {
			issues = append(issues, issue)
		}
	}
	return issues
}

func validateAIProviderBaseURL(name string, raw string, production bool) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{name + "baseURL不能为空"}
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return []string{name + "baseURL不是合法URL"}
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return []string{name + "baseURL仅支持HTTP/HTTPS"}
	}
	if production && scheme != "https" {
		return []string{name + "生产环境baseURL必须使用HTTPS"}
	}
	if production && config.IsPlaceholderHostname(parsed.Hostname()) {
		return []string{name + "生产环境baseURL不能使用示例或占位域名"}
	}
	return nil
}

func validateAIProviderSecretRef(name string, raw string, production bool) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || !strings.HasPrefix(raw, "env:") {
		return ""
	}
	envName := strings.TrimSpace(strings.TrimPrefix(raw, "env:"))
	if envName == "" {
		return name + "secretRef的env变量名不能为空"
	}
	if strings.TrimSpace(os.Getenv(envName)) == "" {
		return name + "secretRef环境变量未设置: " + envName
	}
	if production && config.IsPlaceholderValue(os.Getenv(envName)) {
		return name + "secretRef环境变量不能使用占位值: " + envName
	}
	return ""
}

func aiProviderCheckName(provider model.AIProvider) string {
	return aiProviderDisplayName(provider) + " "
}

func aiProviderDisplayName(provider model.AIProvider) string {
	name := strings.TrimSpace(provider.Name)
	if name == "" {
		return "渠道#" + strconv.FormatUint(uint64(provider.ID), 10)
	}
	return name
}

func (s *ProductionCheckService) checkSeedContent() ProductionCheckItem {
	if s.db == nil {
		return failItem("seed_content", "基础内容", "数据库未初始化")
	}
	var tools, templates, plans int64
	if err := s.db.Model(&model.AppTool{}).Where("status = ?", model.ContentStatusEnabled).Count(&tools).Error; err != nil {
		return failItem("seed_content", "基础内容", "查询工具基础内容失败: "+err.Error())
	}
	if err := s.db.Model(&model.AppTemplate{}).Where("status = ?", model.ContentStatusEnabled).Count(&templates).Error; err != nil {
		return failItem("seed_content", "基础内容", "查询模板基础内容失败: "+err.Error())
	}
	if err := s.db.Model(&model.VIPPlan{}).Where("status = ?", model.ContentStatusEnabled).Count(&plans).Error; err != nil {
		return failItem("seed_content", "基础内容", "查询VIP套餐基础内容失败: "+err.Error())
	}
	if tools == 0 || templates == 0 || plans == 0 {
		return warnItem("seed_content", "基础内容", "工具、模板或VIP套餐存在空数据")
	}
	var invalidTools, invalidTemplates, invalidPlans int64
	if err := s.db.Model(&model.AppTool{}).
		Where("status = ?", model.ContentStatusEnabled).
		Where("tool_key = '' OR label = '' OR type = ''").
		Count(&invalidTools).Error; err != nil {
		return failItem("seed_content", "基础内容", "检查工具基础字段失败: "+err.Error())
	}
	if err := s.db.Model(&model.AppTemplate{}).
		Where("status = ?", model.ContentStatusEnabled).
		Where("template_key = '' OR title = '' OR task_type = '' OR prompt_template = ''").
		Count(&invalidTemplates).Error; err != nil {
		return failItem("seed_content", "基础内容", "检查模板基础字段失败: "+err.Error())
	}
	if err := s.db.Model(&model.VIPPlan{}).
		Where("status = ?", model.ContentStatusEnabled).
		Where("plan_key = '' OR name = '' OR member_type = '' OR duration_days <= 0").
		Count(&invalidPlans).Error; err != nil {
		return failItem("seed_content", "基础内容", "检查VIP套餐基础字段失败: "+err.Error())
	}
	if invalidTools > 0 || invalidTemplates > 0 || invalidPlans > 0 {
		issues := make([]string, 0, 3)
		if invalidTools > 0 {
			issues = append(issues, "工具基础字段缺失"+strconv.FormatInt(invalidTools, 10)+"个")
		}
		if invalidTemplates > 0 {
			issues = append(issues, "模板基础字段缺失"+strconv.FormatInt(invalidTemplates, 10)+"个")
		}
		if invalidPlans > 0 {
			issues = append(issues, "VIP套餐基础字段缺失"+strconv.FormatInt(invalidPlans, 10)+"个")
		}
		message := strings.Join(issues, "；") + "，请修复基础内容配置或重新执行seed"
		if s.cfg.IsProduction() {
			return failItem("seed_content", "基础内容", message)
		}
		return warnItem("seed_content", "基础内容", message)
	}
	return okItem("seed_content", "基础内容", "工具、模板、VIP套餐已有启用数据")
}

func (s *ProductionCheckService) checkContentMediaURLs() ProductionCheckItem {
	if s.db == nil {
		return failItem("content_media_urls", "内容媒体地址", "数据库未初始化")
	}
	if !s.db.Migrator().HasTable(&model.AppTool{}) {
		return contentMediaURLsIssueItem(s.cfg.IsProduction(), "缺少工具表app_tool，请先执行数据库迁移")
	}
	if !s.db.Migrator().HasTable(&model.AppTemplate{}) {
		return contentMediaURLsIssueItem(s.cfg.IsProduction(), "缺少模板表app_template，请先执行数据库迁移")
	}
	summary := contentMediaURLIssueSummary{}
	var tools []model.AppTool
	if err := s.db.Model(&model.AppTool{}).
		Where("status = ?", model.ContentStatusEnabled).
		Find(&tools).Error; err != nil {
		return failItem("content_media_urls", "内容媒体地址", "查询工具媒体地址失败: "+err.Error())
	}
	for _, tool := range tools {
		summary.addRequired("工具封面", tool.CoverURL, s.cfg)
	}
	var templates []model.AppTemplate
	if err := s.db.Model(&model.AppTemplate{}).
		Where("status = ?", model.ContentStatusEnabled).
		Find(&templates).Error; err != nil {
		return failItem("content_media_urls", "内容媒体地址", "查询模板媒体地址失败: "+err.Error())
	}
	for _, tpl := range templates {
		summary.addRequired("模板封面", tpl.CoverURL, s.cfg)
		for _, value := range splitContentMediaURLList(tpl.PreviewURLs) {
			summary.addOptional("模板预览图", value, s.cfg)
		}
	}
	if summary.clean() {
		return okItem("content_media_urls", "内容媒体地址", "启用工具和模板媒体地址已配置，未发现本地、非HTTPS或非CDN地址")
	}
	issues := summary.messages()
	message := strings.Join(issues, "；") + "，上线前请将工具/模板封面和预览图迁移到对象存储/CDN"
	if s.cfg.IsProduction() {
		return failItem("content_media_urls", "内容媒体地址", message)
	}
	return warnItem("content_media_urls", "内容媒体地址", message)
}

func contentMediaURLsIssueItem(production bool, message string) ProductionCheckItem {
	if production {
		return failItem("content_media_urls", "内容媒体地址", message)
	}
	return warnItem("content_media_urls", "内容媒体地址", message+"；仅适合本地预览")
}

type contentMediaURLIssueSummary struct {
	missing          map[string]int64
	local            map[string]int64
	nonHTTPS         map[string]int64
	outsidePublicURL map[string]int64
}

func (s *contentMediaURLIssueSummary) addRequired(label string, value string, cfg config.Config) {
	value = strings.TrimSpace(value)
	if value == "" {
		if s.missing == nil {
			s.missing = make(map[string]int64)
		}
		s.missing[label]++
		return
	}
	s.addOptional(label, value, cfg)
}

func (s *contentMediaURLIssueSummary) addOptional(label string, value string, cfg config.Config) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	if isLocalContentMediaURL(value) {
		if s.local == nil {
			s.local = make(map[string]int64)
		}
		s.local[label]++
	}
	if cfg.IsProduction() {
		if isHTTPContentMediaURL(value) {
			if s.nonHTTPS == nil {
				s.nonHTTPS = make(map[string]int64)
			}
			s.nonHTTPS[label]++
		}
		if contentMediaOutsidePublicURL(value, cfg.Storage) {
			if s.outsidePublicURL == nil {
				s.outsidePublicURL = make(map[string]int64)
			}
			s.outsidePublicURL[label]++
		}
	}
}

func (s contentMediaURLIssueSummary) clean() bool {
	return len(s.missing) == 0 && len(s.local) == 0 && len(s.nonHTTPS) == 0 && len(s.outsidePublicURL) == 0
}

func (s contentMediaURLIssueSummary) messages() []string {
	issues := make([]string, 0, 4)
	issues = appendContentMediaURLIssueMessages(issues, s.missing, "缺失")
	issues = appendContentMediaURLIssueMessages(issues, s.local, "本地地址")
	issues = appendContentMediaURLIssueMessages(issues, s.nonHTTPS, "非HTTPS")
	issues = appendContentMediaURLIssueMessages(issues, s.outsidePublicURL, "未使用storage.public_url前缀")
	return issues
}

func appendContentMediaURLIssueMessages(issues []string, counts map[string]int64, suffix string) []string {
	for _, label := range []string{"工具封面", "模板封面", "模板预览图"} {
		if count := counts[label]; count > 0 {
			issues = append(issues, label+suffix+strconv.FormatInt(count, 10)+"个")
		}
	}
	return issues
}

func splitContentMediaURLList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var values []string
	if strings.HasPrefix(raw, "[") {
		if err := json.Unmarshal([]byte(raw), &values); err == nil {
			return cleanStringSlice(values)
		}
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r' || r == ';' || r == '，' || r == '；'
	})
	return cleanStringSlice(parts)
}

func isLocalContentMediaURL(value string) bool {
	value = strings.TrimSpace(value)
	for _, pattern := range localContentMediaURLPrefixes() {
		if strings.HasPrefix(value, pattern) {
			return true
		}
	}
	return false
}

func isHTTPContentMediaURL(value string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(value)), "http://")
}

func contentMediaOutsidePublicURL(value string, storage config.StorageConfig) bool {
	driver := config.NormalizeStorageDriver(storage.Driver)
	publicURL := strings.TrimRight(strings.TrimSpace(storage.PublicURL), "/")
	if publicURL == "" || !config.IsObjectStorageDriver(driver) {
		return false
	}
	value = strings.TrimSpace(value)
	if value == "" || !strings.HasPrefix(strings.ToLower(value), "http") {
		return false
	}
	return !strings.HasPrefix(value, publicURL+"/") && value != publicURL
}

func localContentMediaURLPrefixes() []string {
	return []string{
		"/uploads/",
		"http://localhost",
		"https://localhost",
		"http://127.0.0.1",
		"https://127.0.0.1",
		"http://api.local",
		"https://api.local",
	}
}

func aggregateCheckStatus(items []ProductionCheckItem) string {
	status := CheckStatusOK
	for _, item := range items {
		if item.Status == CheckStatusFail {
			return CheckStatusFail
		}
		if item.Status == CheckStatusWarn {
			status = CheckStatusWarn
		}
	}
	return status
}

func okItem(key, label, message string) ProductionCheckItem {
	return ProductionCheckItem{Key: key, Label: label, Status: CheckStatusOK, Message: message}
}

func warnItem(key, label, message string) ProductionCheckItem {
	return ProductionCheckItem{Key: key, Label: label, Status: CheckStatusWarn, Message: message}
}

func failItem(key, label, message string) ProductionCheckItem {
	return ProductionCheckItem{Key: key, Label: label, Status: CheckStatusFail, Message: message}
}

func validateStorageRuntime(storage config.StorageConfig, production bool) []string {
	var issues []string
	if strings.TrimSpace(storage.Endpoint) == "" {
		issues = append(issues, "storage.endpoint不能为空")
	} else {
		issues = append(issues, validateStorageURL("storage.endpoint", storage.Endpoint, production)...)
	}
	if strings.TrimSpace(storage.Bucket) == "" {
		issues = append(issues, "storage.bucket不能为空")
	}
	if strings.TrimSpace(storage.Region) == "" {
		issues = append(issues, "storage.region不能为空")
	}
	if strings.TrimSpace(storage.AccessKey) == "" {
		issues = append(issues, "storage.access_key不能为空")
	} else if production && config.IsPlaceholderValue(storage.AccessKey) {
		issues = append(issues, "storage.access_key不能使用占位值")
	}
	if strings.TrimSpace(storage.SecretKey) == "" {
		issues = append(issues, "storage.secret_key不能为空")
	} else if production && config.IsPlaceholderValue(storage.SecretKey) {
		issues = append(issues, "storage.secret_key不能使用占位值")
	}
	if strings.TrimSpace(storage.PublicURL) == "" {
		issues = append(issues, "storage.public_url不能为空")
	} else {
		issues = append(issues, validateStorageURL("storage.public_url", storage.PublicURL, production)...)
	}
	if storage.PresignExpiresSeconds <= 0 || storage.PresignExpiresSeconds > 3600 {
		issues = append(issues, "storage.presign_expires_seconds生产建议在1到3600之间")
	}
	if storage.MaxImageSizeBytes <= 0 || storage.MaxImageSizeBytes > 50*1024*1024 {
		issues = append(issues, "storage.max_image_size_bytes生产建议在1到52428800之间")
	}
	if storage.MaxVideoSizeBytes <= 0 || storage.MaxVideoSizeBytes > 500*1024*1024 {
		issues = append(issues, "storage.max_video_size_bytes生产建议在1到524288000之间")
	}
	if production {
		if !storage.LifecycleEnabled {
			issues = append(issues, "storage.lifecycle_enabled生产环境必须开启")
		}
		if storage.LifecycleRetentionDays < ProductionCheckDeletedAssetRetentionDays {
			issues = append(issues, "storage.lifecycle_retention_days生产建议不少于"+strconv.Itoa(ProductionCheckDeletedAssetRetentionDays)+"天")
		}
	}
	return issues
}

func validateStorageURL(field string, raw string, production bool) []string {
	raw = strings.TrimSpace(raw)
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
	if production && config.IsPlaceholderHostname(parsed.Hostname()) {
		return []string{field + "生产环境不能使用示例或占位域名"}
	}
	return nil
}
