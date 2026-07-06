package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/middleware"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/payment"
	"ai-xcx-admin/internal/service"
)

type AdminSettingHandler struct {
	db  *gorm.DB
	cfg *config.Config
	svc *service.SettingService
}

func NewAdminSettingHandler(db *gorm.DB, cfg config.Config, svc *service.SettingService) *AdminSettingHandler {
	return &AdminSettingHandler{db: db, cfg: &cfg, svc: svc}
}

type MiniappConfigPayload struct {
	AppID                   string `json:"appId"`
	AppName                 string `json:"appName"`
	PrincipalName           string `json:"principalName"`
	Environment             string `json:"environment"`
	AppSecret               string `json:"appSecret,omitempty"`
	HasAppSecret            bool   `json:"hasAppSecret"`
	AppSecretMasked         string `json:"appSecretMasked"`
	Code2SessionURL         string `json:"code2SessionUrl"`
	AllowMockLogin          bool   `json:"allowMockLogin"`
	HTTPTimeoutSeconds      int    `json:"httpTimeoutSeconds"`
	Code2SessionMaxRetries  int    `json:"code2SessionMaxRetries"`
	RequestDomains          string `json:"requestDomains"`
	UploadDomains           string `json:"uploadDomains"`
	DownloadDomains         string `json:"downloadDomains"`
	SocketDomains           string `json:"socketDomains"`
	EnableSubscribeMessage  bool   `json:"enableSubscribeMessage"`
	FeedbackReplyTemplateID string `json:"feedbackReplyTemplateId"`
	EnableInvite            bool   `json:"enableInvite"`
	EnableMembership        bool   `json:"enableMembership"`
	EnableAITools           bool   `json:"enableAiTools"`
}

type PaymentConfigPayload struct {
	DefaultChannel string                 `json:"defaultChannel"`
	Wechat         PaymentProviderPayload `json:"wechat"`
	Alipay         PaymentProviderPayload `json:"alipay"`
}

type PaymentProviderPayload struct {
	Enabled                    bool   `json:"enabled"`
	Protocol                   string `json:"protocol"`
	AppID                      string `json:"appId"`
	Merchant                   string `json:"merchant"`
	MchID                      string `json:"mchId"`
	Secret                     string `json:"secret,omitempty"`
	HasSecret                  bool   `json:"hasSecret"`
	SecretMasked               string `json:"secretMasked"`
	NotifyURL                  string `json:"notifyUrl"`
	AllowUnsignedDevNotify     bool   `json:"allowUnsignedDevNotify"`
	NotifyToleranceSeconds     int64  `json:"notifyToleranceSeconds"`
	CertificateSerialNo        string `json:"certificateSerialNo"`
	PrivateKeyPath             string `json:"privateKeyPath"`
	PrivateKeyPEM              string `json:"privateKeyPem,omitempty"`
	HasPrivateKeyPEM           bool   `json:"hasPrivateKeyPem"`
	PrivateKeyPEMMasked        string `json:"privateKeyPemMasked"`
	APIv3Key                   string `json:"apiV3Key,omitempty"`
	HasAPIv3Key                bool   `json:"hasApiV3Key"`
	APIv3KeyMasked             string `json:"apiV3KeyMasked"`
	BaseURL                    string `json:"baseUrl"`
	PlatformSerialNo           string `json:"platformSerialNo"`
	PlatformCertPath           string `json:"platformCertPath"`
	PlatformCertPEM            string `json:"platformCertPem,omitempty"`
	HasPlatformCertPEM         bool   `json:"hasPlatformCertPem"`
	PlatformCertPEMMasked      string `json:"platformCertPemMasked"`
	PlatformPublicKeyPath      string `json:"platformPublicKeyPath"`
	PlatformPublicKeyPEM       string `json:"platformPublicKeyPem,omitempty"`
	HasPlatformPublicKeyPEM    bool   `json:"hasPlatformPublicKeyPem"`
	PlatformPublicKeyPEMMasked string `json:"platformPublicKeyPemMasked"`
}

type SystemSettingPayload struct {
	AppTitle                      string   `json:"appTitle"`
	LogoURL                       string   `json:"logoUrl"`
	FooterText                    string   `json:"footerText"`
	DefaultLanguage               string   `json:"defaultLanguage"`
	PasswordMinLength             int      `json:"passwordMinLength"`
	PasswordRequireLetter         bool     `json:"passwordRequireLetter"`
	PasswordRequireNumber         bool     `json:"passwordRequireNumber"`
	LoginFailureLimit             int      `json:"loginFailureLimit"`
	LoginLockMinutes              int      `json:"loginLockMinutes"`
	AuditRetentionDays            int      `json:"auditRetentionDays"`
	AuditMaskSensitiveFields      bool     `json:"auditMaskSensitiveFields"`
	ContentSafetyEnabled          bool     `json:"contentSafetyEnabled"`
	ContentSafetyProvider         string   `json:"contentSafetyProvider"`
	ContentSafetyEndpoint         string   `json:"contentSafetyEndpoint"`
	ContentSafetySecret           string   `json:"contentSafetySecret,omitempty"`
	HasContentSafetySecret        bool     `json:"hasContentSafetySecret"`
	ContentSafetySecretMasked     string   `json:"contentSafetySecretMasked"`
	ContentSafetyTimeoutMS        int      `json:"contentSafetyTimeoutMs"`
	ContentSafetyWords            []string `json:"contentSafetyWords"`
	StorageDriver                 string   `json:"storageDriver"`
	StoragePublicURL              string   `json:"storagePublicUrl"`
	StorageEndpoint               string   `json:"storageEndpoint"`
	StorageBucket                 string   `json:"storageBucket"`
	StorageRegion                 string   `json:"storageRegion"`
	StorageAccessKey              string   `json:"storageAccessKey,omitempty"`
	HasStorageAccessKey           bool     `json:"hasStorageAccessKey"`
	StorageAccessKeyMasked        string   `json:"storageAccessKeyMasked"`
	StorageSecretKey              string   `json:"storageSecretKey,omitempty"`
	HasStorageSecretKey           bool     `json:"hasStorageSecretKey"`
	StorageSecretKeyMasked        string   `json:"storageSecretKeyMasked"`
	StorageForcePathStyle         bool     `json:"storageForcePathStyle"`
	StoragePresignExpiresSeconds  int      `json:"storagePresignExpiresSeconds"`
	StorageLifecycleEnabled       bool     `json:"storageLifecycleEnabled"`
	StorageLifecycleRetentionDays int      `json:"storageLifecycleRetentionDays"`
	MaxImageSizeMB                int64    `json:"maxImageSizeMb"`
	MaxVideoSizeMB                int64    `json:"maxVideoSizeMb"`
	AllowedOrigins                []string `json:"allowedOrigins"`
	TrustedProxies                []string `json:"trustedProxies"`
	JWTExpireHour                 int      `json:"jwtExpireHour"`
	ProductionCheckStatus         string   `json:"productionCheckStatus"`
}

type StorageConfigPayload struct {
	StorageDriver                 string `json:"storageDriver"`
	StoragePublicURL              string `json:"storagePublicUrl"`
	StorageEndpoint               string `json:"storageEndpoint"`
	StorageBucket                 string `json:"storageBucket"`
	StorageRegion                 string `json:"storageRegion"`
	StorageAccessKey              string `json:"storageAccessKey,omitempty"`
	HasStorageAccessKey           bool   `json:"hasStorageAccessKey"`
	StorageAccessKeyMasked        string `json:"storageAccessKeyMasked"`
	StorageSecretKey              string `json:"storageSecretKey,omitempty"`
	HasStorageSecretKey           bool   `json:"hasStorageSecretKey"`
	StorageSecretKeyMasked        string `json:"storageSecretKeyMasked"`
	StorageForcePathStyle         bool   `json:"storageForcePathStyle"`
	StoragePresignExpiresSeconds  int    `json:"storagePresignExpiresSeconds"`
	StorageLifecycleEnabled       bool   `json:"storageLifecycleEnabled"`
	StorageLifecycleRetentionDays int    `json:"storageLifecycleRetentionDays"`
	MaxImageSizeMB                int64  `json:"maxImageSizeMb"`
	MaxVideoSizeMB                int64  `json:"maxVideoSizeMb"`
	ProductionCheckStatus         string `json:"productionCheckStatus"`
}

type SettingProbeResult struct {
	OK        bool     `json:"ok"`
	Status    string   `json:"status"`
	Message   string   `json:"message"`
	CheckedAt string   `json:"checkedAt"`
	Items     []string `json:"items,omitempty"`
}

func (h *AdminSettingHandler) GetMiniappConfig(c *gin.Context) {
	payload := h.defaultMiniappConfig()
	_, err := h.svc.Get(service.SettingGroupMiniapp, &payload)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取小程序配置失败: "+err.Error()))
		return
	}
	payload.AppSecret = ""
	payload.HasAppSecret = strings.TrimSpace(payload.AppSecretMasked) != "" || strings.TrimSpace(h.cfg.WechatMiniApp.Secret) != ""
	if payload.AppSecretMasked == "" && strings.TrimSpace(h.cfg.WechatMiniApp.Secret) != "" {
		payload.AppSecretMasked = maskSecret(h.cfg.WechatMiniApp.Secret)
	}
	c.JSON(http.StatusOK, model.Success(payload))
}

func (h *AdminSettingHandler) SaveMiniappConfig(c *gin.Context) {
	var req MiniappConfigPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	current := h.defaultMiniappConfig()
	_, _ = h.svc.Get(service.SettingGroupMiniapp, &current)
	if strings.TrimSpace(req.AppSecret) == "" {
		req.AppSecret = current.AppSecret
		req.AppSecretMasked = current.AppSecretMasked
		req.HasAppSecret = current.HasAppSecret
	} else {
		req.AppSecretMasked = maskSecret(req.AppSecret)
		req.HasAppSecret = true
	}
	if err := h.svc.Save(service.SettingGroupMiniapp, req, c.GetUint(middleware.CtxUserIDKey), contextUserName(c)); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "保存小程序配置失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AdminSettingHandler) TestMiniappConfig(c *gin.Context) {
	cfg := h.defaultMiniappConfig()
	_, _ = h.svc.Get(service.SettingGroupMiniapp, &cfg)
	items := make([]string, 0)
	if strings.TrimSpace(cfg.AppID) == "" {
		items = append(items, "未配置 AppID")
	}
	if !cfg.HasAppSecret && strings.TrimSpace(h.cfg.WechatMiniApp.Secret) == "" {
		items = append(items, "未配置 AppSecret")
	}
	if strings.TrimSpace(cfg.Code2SessionURL) == "" {
		items = append(items, "未配置 code2session URL")
	} else if issue := config.ProductionPublicHTTPSURLIssue(cfg.Code2SessionURL); issue != "" {
		items = append(items, "code2session URL"+issue)
	}
	if cfg.AllowMockLogin {
		items = append(items, "Mock 登录已开启，生产环境必须关闭")
	}
	if cfg.HTTPTimeoutSeconds <= 0 {
		items = append(items, "HTTP 超时秒数必须大于 0")
	}
	if cfg.Code2SessionMaxRetries < 0 {
		items = append(items, "code2session 重试次数不能小于 0")
	}
	items = append(items, validateMiniappDomainLines("request 合法域名", cfg.RequestDomains, "https")...)
	items = append(items, validateMiniappDomainLines("upload 合法域名", cfg.UploadDomains, "https")...)
	items = append(items, validateMiniappDomainLines("download 合法域名", cfg.DownloadDomains, "https")...)
	items = append(items, validateMiniappDomainLines("socket 合法域名", cfg.SocketDomains, "wss")...)
	if cfg.EnableSubscribeMessage && strings.TrimSpace(cfg.FeedbackReplyTemplateID) == "" {
		items = append(items, "已开启订阅消息但未配置反馈回复模板ID")
	}
	if !cfg.EnableMembership {
		items = append(items, "会员入口已关闭，生产会员购买链路不可用")
	}
	if !cfg.EnableAITools {
		items = append(items, "AI 工具入口已关闭，生产工具链路不可用")
	}
	ok := len(items) == 0
	c.JSON(http.StatusOK, model.Success(probeResult(ok, "小程序配置检查", items)))
}

func (h *AdminSettingHandler) GetPaymentConfig(c *gin.Context) {
	payload := h.defaultPaymentConfig()
	_, err := h.svc.Get(service.SettingGroupPayment, &payload)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取支付配置失败: "+err.Error()))
		return
	}
	normalizePaymentProviderForResponse(&payload.Wechat)
	normalizePaymentProviderForResponse(&payload.Alipay)
	c.JSON(http.StatusOK, model.Success(payload))
}

func (h *AdminSettingHandler) SavePaymentConfig(c *gin.Context) {
	var req PaymentConfigPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	current := h.defaultPaymentConfig()
	_, _ = h.svc.Get(service.SettingGroupPayment, &current)
	mergePaymentSecrets(&req.Wechat, current.Wechat)
	mergePaymentSecrets(&req.Alipay, current.Alipay)
	if err := h.svc.Save(service.SettingGroupPayment, req, c.GetUint(middleware.CtxUserIDKey), contextUserName(c)); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "保存支付配置失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AdminSettingHandler) TestPaymentConfig(c *gin.Context) {
	cfg := h.defaultPaymentConfig()
	_, _ = h.svc.Get(service.SettingGroupPayment, &cfg)
	items := make([]string, 0)
	if cfg.Wechat.Enabled {
		items = append(items, validatePaymentProviderPayload("微信支付", cfg.Wechat)...)
	}
	if cfg.Alipay.Enabled {
		items = append(items, validatePaymentProviderPayload("支付宝", cfg.Alipay)...)
	}
	if !cfg.Wechat.Enabled && !cfg.Alipay.Enabled {
		items = append(items, "未启用任何支付渠道")
	}
	ok := len(items) == 0
	c.JSON(http.StatusOK, model.Success(probeResult(ok, "支付配置检查", items)))
}

func (h *AdminSettingHandler) GetStorageConfig(c *gin.Context) {
	system := h.defaultSystemSetting()
	_, err := h.svc.Get(service.SettingGroupSystem, &system)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取存储配置失败: "+err.Error()))
		return
	}
	storage := storageConfigFromSystemSetting(system)
	normalizeStorageConfigForResponse(&storage)
	c.JSON(http.StatusOK, model.Success(storage))
}

func (h *AdminSettingHandler) SaveStorageConfig(c *gin.Context) {
	var req StorageConfigPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	current := h.defaultSystemSetting()
	_, _ = h.svc.Get(service.SettingGroupSystem, &current)
	previous := current
	mergeSystemSettingStorageFromPayload(&current, req)
	mergeSystemSettingStorageSecrets(&current, previous)
	if current.StorageLifecycleRetentionDays <= 0 {
		current.StorageLifecycleRetentionDays = service.ProductionCheckDeletedAssetRetentionDays
	}
	if current.StoragePresignExpiresSeconds <= 0 {
		current.StoragePresignExpiresSeconds = config.DefaultStoragePresignExpiresSeconds
	}
	if current.ContentSafetyTimeoutMS <= 0 {
		current.ContentSafetyTimeoutMS = service.DefaultContentSafetyTimeoutMS
	}
	if strings.TrimSpace(current.ContentSafetyProvider) == "" {
		current.ContentSafetyProvider = "local"
	}
	if err := h.svc.Save(service.SettingGroupSystem, current, c.GetUint(middleware.CtxUserIDKey), contextUserName(c)); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "保存存储配置失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AdminSettingHandler) CheckStorageConfig(c *gin.Context) {
	report := service.NewProductionCheckServiceWithSettings(*h.cfg, h.db, h.svc).Run(c.Request.Context())
	items := make([]string, 0)
	status := service.CheckStatusOK
	for _, item := range report.Items {
		if item.Key != "storage" && !strings.HasPrefix(item.Key, "asset_url") && !strings.HasPrefix(item.Key, "content_media") {
			continue
		}
		if item.Status != service.CheckStatusOK {
			items = append(items, item.Label+": "+item.Message)
		}
		if item.Status == service.CheckStatusFail {
			status = service.CheckStatusFail
		} else if item.Status == service.CheckStatusWarn && status == service.CheckStatusOK {
			status = service.CheckStatusWarn
		}
	}
	c.JSON(http.StatusOK, model.Success(SettingProbeResult{
		OK:        status == service.CheckStatusOK,
		Status:    string(status),
		Message:   "存储配置检查状态：" + string(status),
		CheckedAt: time.Now().Format(time.RFC3339),
		Items:     items,
	}))
}

func (h *AdminSettingHandler) GetSystemSetting(c *gin.Context) {
	payload := h.defaultSystemSetting()
	_, err := h.svc.Get(service.SettingGroupSystem, &payload)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取系统设置失败: "+err.Error()))
		return
	}
	normalizeSystemSettingForResponse(&payload)
	c.JSON(http.StatusOK, model.Success(payload))
}

func (h *AdminSettingHandler) SaveSystemSetting(c *gin.Context) {
	var req SystemSettingPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	current := h.defaultSystemSetting()
	_, _ = h.svc.Get(service.SettingGroupSystem, &current)
	mergeSystemSettingSecrets(&req, current)
	mergeSystemSettingStorageSecrets(&req, current)
	if strings.TrimSpace(req.ContentSafetyProvider) == "" {
		req.ContentSafetyProvider = "local"
	}
	if req.ContentSafetyTimeoutMS <= 0 {
		req.ContentSafetyTimeoutMS = service.DefaultContentSafetyTimeoutMS
	}
	if req.StorageLifecycleRetentionDays <= 0 {
		req.StorageLifecycleRetentionDays = service.ProductionCheckDeletedAssetRetentionDays
	}
	if req.StoragePresignExpiresSeconds <= 0 {
		req.StoragePresignExpiresSeconds = config.DefaultStoragePresignExpiresSeconds
	}
	if err := h.svc.Save(service.SettingGroupSystem, req, c.GetUint(middleware.CtxUserIDKey), contextUserName(c)); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "保存系统设置失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AdminSettingHandler) CheckSystemSetting(c *gin.Context) {
	report := service.NewProductionCheckServiceWithSettings(*h.cfg, h.db, h.svc).Run(c.Request.Context())
	items := make([]string, 0, len(report.Items))
	for _, item := range report.Items {
		if item.Status != service.CheckStatusOK {
			items = append(items, item.Label+": "+item.Message)
		}
	}
	c.JSON(http.StatusOK, model.Success(SettingProbeResult{
		OK:        report.Status == service.CheckStatusOK,
		Status:    string(report.Status),
		Message:   "生产检查状态：" + string(report.Status),
		CheckedAt: time.Now().Format(time.RFC3339),
		Items:     items,
	}))
}

func (h *AdminSettingHandler) TestContentSafetyGateway(c *gin.Context) {
	cfg := h.defaultSystemSetting()
	_, _ = h.svc.Get(service.SettingGroupSystem, &cfg)
	if c.Request.Body != nil && c.Request.ContentLength != 0 {
		var req SystemSettingPayload
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
			return
		}
		mergeSystemSettingSecrets(&req, cfg)
		cfg = req
	}
	if cfg.ContentSafetyTimeoutMS <= 0 {
		cfg.ContentSafetyTimeoutMS = service.DefaultContentSafetyTimeoutMS
	}
	result, err := service.NewContentSafetyService(h.svc).ProbeRemoteGateway(c.Request.Context(), service.ContentSafetyConfig{
		Enabled:        cfg.ContentSafetyEnabled,
		Provider:       cfg.ContentSafetyProvider,
		Endpoint:       cfg.ContentSafetyEndpoint,
		Secret:         cfg.ContentSafetySecret,
		TimeoutMS:      cfg.ContentSafetyTimeoutMS,
		SensitiveWords: cfg.ContentSafetyWords,
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Success(probeResult(false, "内容审核网关测试", []string{err.Error()})))
		return
	}
	items := []string{"审核状态：" + result.Status}
	if strings.TrimSpace(result.Remark) != "" {
		items = append(items, "审核备注："+strings.TrimSpace(result.Remark))
	}
	if strings.TrimSpace(result.Keyword) != "" {
		items = append(items, "命中关键词："+strings.TrimSpace(result.Keyword))
	}
	c.JSON(http.StatusOK, model.Success(probeResult(true, "内容审核网关测试", items)))
}

func (h *AdminSettingHandler) defaultMiniappConfig() MiniappConfigPayload {
	return MiniappConfigPayload{
		AppID:                   h.cfg.WechatMiniApp.AppID,
		Environment:             h.cfg.Server.Mode,
		AppSecretMasked:         maskSecret(h.cfg.WechatMiniApp.Secret),
		HasAppSecret:            strings.TrimSpace(h.cfg.WechatMiniApp.Secret) != "",
		Code2SessionURL:         firstNonEmpty(h.cfg.WechatMiniApp.Code2SessionURL, "https://api.weixin.qq.com/sns/jscode2session"),
		AllowMockLogin:          h.cfg.WechatMiniApp.AllowMockLogin,
		HTTPTimeoutSeconds:      h.cfg.WechatMiniApp.HTTPTimeoutSeconds,
		Code2SessionMaxRetries:  h.cfg.WechatMiniApp.Code2SessionMaxRetries,
		RequestDomains:          strings.Join(h.cfg.WechatMiniApp.RequestDomains, "\n"),
		UploadDomains:           strings.Join(h.cfg.WechatMiniApp.UploadDomains, "\n"),
		DownloadDomains:         strings.Join(h.cfg.WechatMiniApp.DownloadDomains, "\n"),
		SocketDomains:           strings.Join(h.cfg.WechatMiniApp.SocketDomains, "\n"),
		EnableSubscribeMessage:  h.cfg.WechatMiniApp.EnableSubscribeMessage,
		FeedbackReplyTemplateID: h.cfg.WechatMiniApp.FeedbackReplyTemplateID,
		EnableInvite:            true,
		EnableMembership:        true,
		EnableAITools:           true,
	}
}

func (h *AdminSettingHandler) defaultPaymentConfig() PaymentConfigPayload {
	return PaymentConfigPayload{
		DefaultChannel: payment.ChannelWechat,
		Wechat:         providerFromPaymentConfig(h.cfg.Payment.Wechat),
		Alipay:         providerFromPaymentConfig(h.cfg.Payment.Alipay),
	}
}

func (h *AdminSettingHandler) defaultSystemSetting() SystemSettingPayload {
	report := service.NewProductionCheckServiceWithSettings(*h.cfg, h.db, h.svc).Run(context.Background())
	return SystemSettingPayload{
		AppTitle:                      "AI XCX 管理后台",
		FooterText:                    "AI XCX Admin",
		DefaultLanguage:               "zh-cn",
		PasswordMinLength:             8,
		PasswordRequireLetter:         true,
		PasswordRequireNumber:         true,
		LoginFailureLimit:             5,
		LoginLockMinutes:              15,
		AuditRetentionDays:            180,
		AuditMaskSensitiveFields:      true,
		ContentSafetyEnabled:          true,
		ContentSafetyProvider:         "local",
		ContentSafetyTimeoutMS:        service.DefaultContentSafetyTimeoutMS,
		ContentSafetyWords:            []string{},
		StorageDriver:                 h.cfg.Storage.Driver,
		StoragePublicURL:              h.cfg.Storage.PublicURL,
		StorageEndpoint:               h.cfg.Storage.Endpoint,
		StorageBucket:                 h.cfg.Storage.Bucket,
		StorageRegion:                 h.cfg.Storage.Region,
		StorageAccessKey:              h.cfg.Storage.AccessKey,
		HasStorageAccessKey:           strings.TrimSpace(h.cfg.Storage.AccessKey) != "",
		StorageAccessKeyMasked:        maskSecret(h.cfg.Storage.AccessKey),
		StorageSecretKey:              h.cfg.Storage.SecretKey,
		HasStorageSecretKey:           strings.TrimSpace(h.cfg.Storage.SecretKey) != "",
		StorageSecretKeyMasked:        maskSecret(h.cfg.Storage.SecretKey),
		StorageForcePathStyle:         h.cfg.Storage.ForcePathStyle,
		StoragePresignExpiresSeconds:  defaultStoragePresignExpiresSeconds(h.cfg.Storage.PresignExpiresSeconds),
		StorageLifecycleEnabled:       h.cfg.Storage.LifecycleEnabled,
		StorageLifecycleRetentionDays: defaultStorageLifecycleRetentionDays(h.cfg.Storage.LifecycleRetentionDays),
		MaxImageSizeMB:                bytesToMB(h.cfg.Storage.MaxImageSizeBytes),
		MaxVideoSizeMB:                bytesToMB(h.cfg.Storage.MaxVideoSizeBytes),
		AllowedOrigins:                h.cfg.Server.AllowedOrigins,
		TrustedProxies:                h.cfg.Server.TrustedProxies,
		JWTExpireHour:                 h.cfg.JWT.ExpireHour,
		ProductionCheckStatus:         string(report.Status),
	}
}

func providerFromPaymentConfig(cfg payment.ProviderConfig) PaymentProviderPayload {
	return PaymentProviderPayload{
		Enabled:                    cfg.Enabled,
		Protocol:                   cfg.Protocol,
		AppID:                      cfg.AppID,
		Merchant:                   cfg.Merchant,
		MchID:                      cfg.MchID,
		HasSecret:                  strings.TrimSpace(cfg.Secret) != "",
		SecretMasked:               maskSecret(cfg.Secret),
		NotifyURL:                  cfg.NotifyURL,
		AllowUnsignedDevNotify:     cfg.AllowUnsignedDevNotify,
		NotifyToleranceSeconds:     cfg.NotifyToleranceSeconds,
		CertificateSerialNo:        cfg.CertificateSerialNo,
		PrivateKeyPath:             cfg.PrivateKeyPath,
		HasPrivateKeyPEM:           strings.TrimSpace(cfg.PrivateKeyPEM) != "",
		PrivateKeyPEMMasked:        maskSecret(cfg.PrivateKeyPEM),
		HasAPIv3Key:                strings.TrimSpace(cfg.APIv3Key) != "",
		APIv3KeyMasked:             maskSecret(cfg.APIv3Key),
		BaseURL:                    cfg.BaseURL,
		PlatformSerialNo:           cfg.PlatformSerialNo,
		PlatformCertPath:           cfg.PlatformCertPath,
		HasPlatformCertPEM:         strings.TrimSpace(cfg.PlatformCertPEM) != "",
		PlatformCertPEMMasked:      maskSecret(cfg.PlatformCertPEM),
		PlatformPublicKeyPath:      cfg.PlatformPublicKeyPath,
		HasPlatformPublicKeyPEM:    strings.TrimSpace(cfg.PlatformPublicKeyPEM) != "",
		PlatformPublicKeyPEMMasked: maskSecret(cfg.PlatformPublicKeyPEM),
	}
}

func normalizePaymentProviderForResponse(provider *PaymentProviderPayload) {
	if strings.TrimSpace(provider.Secret) != "" && strings.TrimSpace(provider.SecretMasked) == "" {
		provider.SecretMasked = maskSecret(provider.Secret)
	}
	if strings.TrimSpace(provider.PrivateKeyPEM) != "" && strings.TrimSpace(provider.PrivateKeyPEMMasked) == "" {
		provider.PrivateKeyPEMMasked = maskSecret(provider.PrivateKeyPEM)
	}
	if strings.TrimSpace(provider.APIv3Key) != "" && strings.TrimSpace(provider.APIv3KeyMasked) == "" {
		provider.APIv3KeyMasked = maskSecret(provider.APIv3Key)
	}
	if strings.TrimSpace(provider.PlatformCertPEM) != "" && strings.TrimSpace(provider.PlatformCertPEMMasked) == "" {
		provider.PlatformCertPEMMasked = maskSecret(provider.PlatformCertPEM)
	}
	if strings.TrimSpace(provider.PlatformPublicKeyPEM) != "" && strings.TrimSpace(provider.PlatformPublicKeyPEMMasked) == "" {
		provider.PlatformPublicKeyPEMMasked = maskSecret(provider.PlatformPublicKeyPEM)
	}
	provider.HasSecret = provider.HasSecret || strings.TrimSpace(provider.Secret) != "" || strings.TrimSpace(provider.SecretMasked) != ""
	provider.HasPrivateKeyPEM = provider.HasPrivateKeyPEM || strings.TrimSpace(provider.PrivateKeyPEM) != "" || strings.TrimSpace(provider.PrivateKeyPEMMasked) != ""
	provider.HasAPIv3Key = provider.HasAPIv3Key || strings.TrimSpace(provider.APIv3Key) != "" || strings.TrimSpace(provider.APIv3KeyMasked) != ""
	provider.HasPlatformCertPEM = provider.HasPlatformCertPEM || strings.TrimSpace(provider.PlatformCertPEM) != "" || strings.TrimSpace(provider.PlatformCertPEMMasked) != ""
	provider.HasPlatformPublicKeyPEM = provider.HasPlatformPublicKeyPEM || strings.TrimSpace(provider.PlatformPublicKeyPEM) != "" || strings.TrimSpace(provider.PlatformPublicKeyPEMMasked) != ""
	provider.Secret = ""
	provider.PrivateKeyPEM = ""
	provider.APIv3Key = ""
	provider.PlatformCertPEM = ""
	provider.PlatformPublicKeyPEM = ""
}

func normalizeSystemSettingForResponse(payload *SystemSettingPayload) {
	if strings.TrimSpace(payload.ContentSafetyProvider) == "" {
		payload.ContentSafetyProvider = "local"
	}
	if payload.ContentSafetyTimeoutMS <= 0 {
		payload.ContentSafetyTimeoutMS = service.DefaultContentSafetyTimeoutMS
	}
	payload.StoragePresignExpiresSeconds = defaultStoragePresignExpiresSeconds(payload.StoragePresignExpiresSeconds)
	payload.StorageLifecycleRetentionDays = defaultStorageLifecycleRetentionDays(payload.StorageLifecycleRetentionDays)
	if strings.TrimSpace(payload.StorageAccessKey) != "" && strings.TrimSpace(payload.StorageAccessKeyMasked) == "" {
		payload.StorageAccessKeyMasked = maskSecret(payload.StorageAccessKey)
	}
	if strings.TrimSpace(payload.StorageSecretKey) != "" && strings.TrimSpace(payload.StorageSecretKeyMasked) == "" {
		payload.StorageSecretKeyMasked = maskSecret(payload.StorageSecretKey)
	}
	payload.HasStorageAccessKey = payload.HasStorageAccessKey ||
		strings.TrimSpace(payload.StorageAccessKey) != "" ||
		strings.TrimSpace(payload.StorageAccessKeyMasked) != ""
	payload.HasStorageSecretKey = payload.HasStorageSecretKey ||
		strings.TrimSpace(payload.StorageSecretKey) != "" ||
		strings.TrimSpace(payload.StorageSecretKeyMasked) != ""
	payload.StorageAccessKey = ""
	payload.StorageSecretKey = ""
	if strings.TrimSpace(payload.ContentSafetySecret) != "" && strings.TrimSpace(payload.ContentSafetySecretMasked) == "" {
		payload.ContentSafetySecretMasked = maskSecret(payload.ContentSafetySecret)
	}
	payload.HasContentSafetySecret = payload.HasContentSafetySecret ||
		strings.TrimSpace(payload.ContentSafetySecret) != "" ||
		strings.TrimSpace(payload.ContentSafetySecretMasked) != ""
	payload.ContentSafetySecret = ""
}

func storageConfigFromSystemSetting(payload SystemSettingPayload) StorageConfigPayload {
	return StorageConfigPayload{
		StorageDriver:                 payload.StorageDriver,
		StoragePublicURL:              payload.StoragePublicURL,
		StorageEndpoint:               payload.StorageEndpoint,
		StorageBucket:                 payload.StorageBucket,
		StorageRegion:                 payload.StorageRegion,
		StorageAccessKey:              payload.StorageAccessKey,
		HasStorageAccessKey:           payload.HasStorageAccessKey,
		StorageAccessKeyMasked:        payload.StorageAccessKeyMasked,
		StorageSecretKey:              payload.StorageSecretKey,
		HasStorageSecretKey:           payload.HasStorageSecretKey,
		StorageSecretKeyMasked:        payload.StorageSecretKeyMasked,
		StorageForcePathStyle:         payload.StorageForcePathStyle,
		StoragePresignExpiresSeconds:  payload.StoragePresignExpiresSeconds,
		StorageLifecycleEnabled:       payload.StorageLifecycleEnabled,
		StorageLifecycleRetentionDays: payload.StorageLifecycleRetentionDays,
		MaxImageSizeMB:                payload.MaxImageSizeMB,
		MaxVideoSizeMB:                payload.MaxVideoSizeMB,
		ProductionCheckStatus:         payload.ProductionCheckStatus,
	}
}

func mergeSystemSettingStorageFromPayload(target *SystemSettingPayload, payload StorageConfigPayload) {
	target.StorageDriver = payload.StorageDriver
	target.StoragePublicURL = payload.StoragePublicURL
	target.StorageEndpoint = payload.StorageEndpoint
	target.StorageBucket = payload.StorageBucket
	target.StorageRegion = payload.StorageRegion
	target.StorageAccessKey = payload.StorageAccessKey
	target.HasStorageAccessKey = payload.HasStorageAccessKey
	target.StorageAccessKeyMasked = payload.StorageAccessKeyMasked
	target.StorageSecretKey = payload.StorageSecretKey
	target.HasStorageSecretKey = payload.HasStorageSecretKey
	target.StorageSecretKeyMasked = payload.StorageSecretKeyMasked
	target.StorageForcePathStyle = payload.StorageForcePathStyle
	target.StoragePresignExpiresSeconds = payload.StoragePresignExpiresSeconds
	target.StorageLifecycleEnabled = payload.StorageLifecycleEnabled
	target.StorageLifecycleRetentionDays = payload.StorageLifecycleRetentionDays
	target.MaxImageSizeMB = payload.MaxImageSizeMB
	target.MaxVideoSizeMB = payload.MaxVideoSizeMB
	target.ProductionCheckStatus = payload.ProductionCheckStatus
}

func normalizeStorageConfigForResponse(payload *StorageConfigPayload) {
	payload.StoragePresignExpiresSeconds = defaultStoragePresignExpiresSeconds(payload.StoragePresignExpiresSeconds)
	payload.StorageLifecycleRetentionDays = defaultStorageLifecycleRetentionDays(payload.StorageLifecycleRetentionDays)
	if strings.TrimSpace(payload.StorageAccessKey) != "" && strings.TrimSpace(payload.StorageAccessKeyMasked) == "" {
		payload.StorageAccessKeyMasked = maskSecret(payload.StorageAccessKey)
	}
	if strings.TrimSpace(payload.StorageSecretKey) != "" && strings.TrimSpace(payload.StorageSecretKeyMasked) == "" {
		payload.StorageSecretKeyMasked = maskSecret(payload.StorageSecretKey)
	}
	payload.HasStorageAccessKey = payload.HasStorageAccessKey ||
		strings.TrimSpace(payload.StorageAccessKey) != "" ||
		strings.TrimSpace(payload.StorageAccessKeyMasked) != ""
	payload.HasStorageSecretKey = payload.HasStorageSecretKey ||
		strings.TrimSpace(payload.StorageSecretKey) != "" ||
		strings.TrimSpace(payload.StorageSecretKeyMasked) != ""
	payload.StorageAccessKey = ""
	payload.StorageSecretKey = ""
}

func defaultStorageLifecycleRetentionDays(days int) int {
	if days > 0 {
		return days
	}
	return service.ProductionCheckDeletedAssetRetentionDays
}

func defaultStoragePresignExpiresSeconds(seconds int) int {
	if seconds > 0 {
		return seconds
	}
	return config.DefaultStoragePresignExpiresSeconds
}

func mergeSystemSettingSecrets(next *SystemSettingPayload, current SystemSettingPayload) {
	if strings.TrimSpace(next.ContentSafetySecret) == "" {
		next.ContentSafetySecret = current.ContentSafetySecret
		next.ContentSafetySecretMasked = current.ContentSafetySecretMasked
		next.HasContentSafetySecret = current.HasContentSafetySecret
	} else {
		next.ContentSafetySecretMasked = maskSecret(next.ContentSafetySecret)
		next.HasContentSafetySecret = true
	}
}

func mergeSystemSettingStorageSecrets(next *SystemSettingPayload, current SystemSettingPayload) {
	if strings.TrimSpace(next.StorageAccessKey) == "" {
		next.StorageAccessKey = current.StorageAccessKey
		next.StorageAccessKeyMasked = current.StorageAccessKeyMasked
		next.HasStorageAccessKey = current.HasStorageAccessKey
	} else {
		next.StorageAccessKeyMasked = maskSecret(next.StorageAccessKey)
		next.HasStorageAccessKey = true
	}
	if strings.TrimSpace(next.StorageSecretKey) == "" {
		next.StorageSecretKey = current.StorageSecretKey
		next.StorageSecretKeyMasked = current.StorageSecretKeyMasked
		next.HasStorageSecretKey = current.HasStorageSecretKey
	} else {
		next.StorageSecretKeyMasked = maskSecret(next.StorageSecretKey)
		next.HasStorageSecretKey = true
	}
}

func mergePaymentSecrets(next *PaymentProviderPayload, current PaymentProviderPayload) {
	if strings.TrimSpace(next.Secret) == "" {
		next.Secret = current.Secret
		next.SecretMasked = current.SecretMasked
		next.HasSecret = current.HasSecret
	} else {
		next.SecretMasked = maskSecret(next.Secret)
		next.HasSecret = true
	}
	if strings.TrimSpace(next.PrivateKeyPEM) == "" {
		next.PrivateKeyPEM = current.PrivateKeyPEM
		next.PrivateKeyPEMMasked = current.PrivateKeyPEMMasked
		next.HasPrivateKeyPEM = current.HasPrivateKeyPEM
	} else {
		next.PrivateKeyPEMMasked = maskSecret(next.PrivateKeyPEM)
		next.HasPrivateKeyPEM = true
	}
	if strings.TrimSpace(next.APIv3Key) == "" {
		next.APIv3Key = current.APIv3Key
		next.APIv3KeyMasked = current.APIv3KeyMasked
		next.HasAPIv3Key = current.HasAPIv3Key
	} else {
		next.APIv3KeyMasked = maskSecret(next.APIv3Key)
		next.HasAPIv3Key = true
	}
	if strings.TrimSpace(next.PlatformCertPEM) == "" {
		next.PlatformCertPEM = current.PlatformCertPEM
		next.PlatformCertPEMMasked = current.PlatformCertPEMMasked
		next.HasPlatformCertPEM = current.HasPlatformCertPEM
	} else {
		next.PlatformCertPEMMasked = maskSecret(next.PlatformCertPEM)
		next.HasPlatformCertPEM = true
	}
	if strings.TrimSpace(next.PlatformPublicKeyPEM) == "" {
		next.PlatformPublicKeyPEM = current.PlatformPublicKeyPEM
		next.PlatformPublicKeyPEMMasked = current.PlatformPublicKeyPEMMasked
		next.HasPlatformPublicKeyPEM = current.HasPlatformPublicKeyPEM
	} else {
		next.PlatformPublicKeyPEMMasked = maskSecret(next.PlatformPublicKeyPEM)
		next.HasPlatformPublicKeyPEM = true
	}
}

func validatePaymentProviderPayload(label string, provider PaymentProviderPayload) []string {
	items := make([]string, 0)
	protocol := strings.ToLower(strings.TrimSpace(provider.Protocol))
	if strings.TrimSpace(provider.AppID) == "" {
		items = append(items, label+"未配置 AppID")
	}
	if strings.TrimSpace(provider.NotifyURL) == "" {
		items = append(items, label+"未配置回调地址")
	} else if issue := config.ProductionPublicHTTPSURLIssue(provider.NotifyURL); issue != "" {
		items = append(items, label+"回调地址"+issue)
	}
	if strings.TrimSpace(provider.BaseURL) != "" {
		if issue := config.ProductionPublicHTTPSURLIssue(provider.BaseURL); issue != "" {
			items = append(items, label+"网关地址"+issue)
		}
	}
	if provider.NotifyToleranceSeconds <= 0 {
		items = append(items, label+"回调容忍秒数必须大于 0")
	}
	if strings.EqualFold(protocol, "signed_json") {
		if !provider.HasSecret && strings.TrimSpace(provider.Secret) == "" {
			items = append(items, label+"Signed JSON 签名密钥未配置")
		}
		return items
	}
	if strings.EqualFold(protocol, "wechat_v3") {
		if strings.TrimSpace(provider.MchID) == "" && strings.TrimSpace(provider.Merchant) == "" {
			items = append(items, label+"未配置 MchID 或商户名称")
		}
		if strings.TrimSpace(provider.CertificateSerialNo) == "" {
			items = append(items, label+"未配置商户证书序列号")
		}
		if !provider.HasAPIv3Key && strings.TrimSpace(provider.APIv3Key) == "" {
			items = append(items, label+"未配置 API v3 Key")
		}
		if !provider.HasPrivateKeyPEM && strings.TrimSpace(provider.PrivateKeyPEM) == "" && strings.TrimSpace(provider.PrivateKeyPath) == "" {
			items = append(items, label+"未配置商户私钥")
		}
		if !provider.HasPlatformCertPEM &&
			!provider.HasPlatformPublicKeyPEM &&
			strings.TrimSpace(provider.PlatformCertPEM) == "" &&
			strings.TrimSpace(provider.PlatformCertPath) == "" &&
			strings.TrimSpace(provider.PlatformPublicKeyPEM) == "" &&
			strings.TrimSpace(provider.PlatformPublicKeyPath) == "" {
			items = append(items, label+"未配置平台证书或平台公钥")
		}
		if provider.AllowUnsignedDevNotify {
			items = append(items, label+"开发回调免签已开启，生产环境必须关闭")
		}
		return items
	}
	if strings.Contains(protocol, "alipay") {
		if strings.TrimSpace(provider.Merchant) == "" {
			items = append(items, label+"未配置商户号")
		}
		if !provider.HasPrivateKeyPEM && strings.TrimSpace(provider.PrivateKeyPEM) == "" && strings.TrimSpace(provider.PrivateKeyPath) == "" {
			items = append(items, label+"未配置应用私钥")
		}
		if !provider.HasPlatformPublicKeyPEM &&
			!provider.HasPlatformCertPEM &&
			strings.TrimSpace(provider.PlatformPublicKeyPEM) == "" &&
			strings.TrimSpace(provider.PlatformPublicKeyPath) == "" &&
			strings.TrimSpace(provider.PlatformCertPEM) == "" &&
			strings.TrimSpace(provider.PlatformCertPath) == "" {
			items = append(items, label+"未配置支付宝公钥或证书")
		}
		return items
	}
	items = append(items, label+"协议未选择或不受支持")
	return items
}

func validateMiniappDomainLines(label string, raw string, scheme string) []string {
	items := make([]string, 0)
	for _, value := range splitSettingLines(raw) {
		if scheme == "wss" {
			if !strings.HasPrefix(strings.ToLower(value), "wss://") {
				items = append(items, label+"必须使用 WSS 地址: "+value)
			}
			continue
		}
		if issue := config.ProductionPublicHTTPSURLIssue(value); issue != "" {
			items = append(items, label+issue+": "+value)
		}
	}
	return items
}

func splitSettingLines(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ';'
	})
	items := make([]string, 0, len(fields))
	for _, field := range fields {
		if value := strings.TrimSpace(field); value != "" {
			items = append(items, value)
		}
	}
	return items
}

func probeResult(ok bool, title string, items []string) SettingProbeResult {
	status := "ok"
	message := title + "通过"
	if !ok {
		status = "warn"
		message = title + "存在待处理项"
	}
	return SettingProbeResult{OK: ok, Status: status, Message: message, CheckedAt: time.Now().Format(time.RFC3339), Items: items}
}

func maskSecret(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if len(value) <= 8 {
		return "****"
	}
	return value[:4] + "****" + value[len(value)-4:]
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func bytesToMB(value int64) int64 {
	if value <= 0 {
		return 0
	}
	return value / 1024 / 1024
}

func contextUserName(c *gin.Context) string {
	value, _ := c.Get(middleware.CtxUsernameKey)
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}
