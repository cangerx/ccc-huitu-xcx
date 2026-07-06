package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
	"ai-xcx-admin/internal/service"
)

type AppAuthHandler struct {
	appUserSvc    *service.AppUserService
	wechatMiniApp *service.WechatMiniAppClient
	wechatCfg     config.WechatMiniAppConfig
	settingSvc    *service.SettingService
	allowMock     bool
	jwt           *pkg.JWTManager
}

func NewAppAuthHandler(db *gorm.DB, jwt *pkg.JWTManager) *AppAuthHandler {
	return NewAppAuthHandlerWithWechat(db, jwt, nil, true)
}

func NewAppAuthHandlerWithWechat(db *gorm.DB, jwt *pkg.JWTManager, wechatMiniApp *service.WechatMiniAppClient, allowMock bool) *AppAuthHandler {
	return &AppAuthHandler{
		appUserSvc:    service.NewAppUserService(db),
		wechatMiniApp: wechatMiniApp,
		allowMock:     allowMock,
		jwt:           jwt,
	}
}

func NewAppAuthHandlerWithWechatConfig(db *gorm.DB, jwt *pkg.JWTManager, cfg config.WechatMiniAppConfig, settingSvc *service.SettingService) *AppAuthHandler {
	return &AppAuthHandler{
		appUserSvc: service.NewAppUserService(db),
		wechatCfg:  cfg,
		settingSvc: settingSvc,
		allowMock:  cfg.AllowMockLogin,
		jwt:        jwt,
	}
}

type wechatLoginRequest struct {
	Code     string `json:"code"`
	Mock     bool   `json:"mock"`
	OpenID   string `json:"openid"`
	UnionID  string `json:"unionid"`
	NickName string `json:"nickName"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Gender   string `json:"gender"`
}

func (h *AppAuthHandler) WechatLogin(c *gin.Context) {
	var req wechatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	nickname := req.Nickname
	if nickname == "" {
		nickname = req.NickName
	}
	if req.Mock {
		allowMock, err := h.currentMiniappAllowMock()
		if err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取小程序配置失败: "+err.Error()))
			return
		}
		if !allowMock {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "当前环境不允许模拟微信登录"))
			return
		}
	} else {
		client, err := h.currentMiniappClient()
		if err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取小程序配置失败: "+err.Error()))
			return
		}
		session, err := client.Code2Session(c.Request.Context(), req.Code)
		if err != nil {
			h.writeAppAuthError(c, err, "微信登录失败")
			return
		}
		req.OpenID = session.OpenID
		req.UnionID = session.UnionID
	}
	user, err := h.appUserSvc.WechatLogin(service.WechatLoginInput{
		Code:      req.Code,
		Nickname:  nickname,
		Avatar:    req.Avatar,
		Gender:    req.Gender,
		OpenID:    req.OpenID,
		UnionID:   req.UnionID,
		Mock:      req.Mock,
		IP:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})
	if err != nil {
		h.writeAppAuthError(c, err, "登录失败")
		return
	}
	h.writeToken(c, *user)
}

func (h *AppAuthHandler) currentMiniappAllowMock() (bool, error) {
	cfg, err := h.currentMiniappConfig()
	if err != nil {
		return false, err
	}
	return cfg.AllowMockLogin, nil
}

func (h *AppAuthHandler) currentMiniappClient() (*service.WechatMiniAppClient, error) {
	if h.settingSvc == nil {
		if h.wechatMiniApp != nil {
			return h.wechatMiniApp, nil
		}
		return service.NewWechatMiniAppClient(h.wechatCfg), nil
	}
	cfg, err := h.currentMiniappConfig()
	if err != nil {
		return nil, err
	}
	return service.NewWechatMiniAppClient(cfg), nil
}

func (h *AppAuthHandler) currentMiniappConfig() (config.WechatMiniAppConfig, error) {
	cfg := h.wechatCfg
	if cfg.Code2SessionURL == "" && h.wechatMiniApp == nil {
		cfg.AllowMockLogin = h.allowMock
	}
	if h.settingSvc == nil {
		return cfg, nil
	}
	var payload MiniappConfigPayload
	found, err := h.settingSvc.Get(service.SettingGroupMiniapp, &payload)
	if err != nil || !found {
		return cfg, err
	}
	if strings.TrimSpace(payload.AppID) != "" {
		cfg.AppID = strings.TrimSpace(payload.AppID)
	}
	if strings.TrimSpace(payload.AppSecret) != "" {
		cfg.Secret = strings.TrimSpace(payload.AppSecret)
	}
	if strings.TrimSpace(payload.Code2SessionURL) != "" {
		cfg.Code2SessionURL = strings.TrimSpace(payload.Code2SessionURL)
	}
	cfg.AllowMockLogin = payload.AllowMockLogin
	cfg.HTTPTimeoutSeconds = payload.HTTPTimeoutSeconds
	cfg.Code2SessionMaxRetries = payload.Code2SessionMaxRetries
	cfg.EnableSubscribeMessage = payload.EnableSubscribeMessage
	cfg.FeedbackReplyTemplateID = strings.TrimSpace(payload.FeedbackReplyTemplateID)
	return cfg, nil
}

type appRefreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

func (h *AppAuthHandler) RefreshToken(c *gin.Context) {
	var req appRefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	claims, err := h.jwt.Parse(req.RefreshToken)
	if err != nil || claims.TokenType != "refresh" {
		c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "刷新令牌已失效，请重新登录"))
		return
	}
	user, err := h.appUserSvc.GetActive(claims.UserID)
	if err != nil {
		h.writeAppAuthError(c, err, "刷新令牌失败")
		return
	}
	h.writeToken(c, *user)
}

type bindPhoneRequest struct {
	Phone string `json:"phone" binding:"required"`
}

func (h *AppAuthHandler) BindPhone(c *gin.Context) {
	var req bindPhoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	user, err := h.appUserSvc.BindPhone(c.GetUint(middlewareUserIDKey), req.Phone)
	if err != nil {
		h.writeAppAuthError(c, err, "绑定手机号失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(appUserDTO(*user)))
}

func (h *AppAuthHandler) GetMe(c *gin.Context) {
	user, err := h.appUserSvc.GetActive(c.GetUint(middlewareUserIDKey))
	if err != nil {
		h.writeAppAuthError(c, err, "读取用户资料失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(appUserDTO(*user)))
}

type updateMeRequest struct {
	NickName string `json:"nickName"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Gender   string `json:"gender"`
}

func (h *AppAuthHandler) UpdateMe(c *gin.Context) {
	var req updateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	nickname := req.Nickname
	if nickname == "" {
		nickname = req.NickName
	}
	user, err := h.appUserSvc.UpdateProfile(c.GetUint(middlewareUserIDKey), nickname, req.Avatar, req.Gender)
	if err != nil {
		h.writeAppAuthError(c, err, "更新用户资料失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(appUserDTO(*user)))
}

func (h *AppAuthHandler) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AppAuthHandler) writeToken(c *gin.Context, user model.AppUser) {
	userName := service.AppUserName(user)
	accessToken, err := h.jwt.GenerateAccessToken(user.ID, userName)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "生成token失败"))
		return
	}
	refreshToken, err := h.jwt.GenerateRefreshToken(user.ID, userName)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "生成token失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(gin.H{
		"token":             accessToken,
		"refreshToken":      refreshToken,
		"expiresIn":         h.jwt.ExpireSeconds(),
		"refreshExpiresIn":  h.jwt.RefreshExpireSeconds(),
		"user":              appUserDTO(user),
		"refreshTokenUsage": "刷新令牌仅用于 /api/v1/auth/refresh-token",
	}))
}

func (h *AppAuthHandler) writeAppAuthError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrAppUserDisabled):
		c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "账号已被禁用"))
	case errors.Is(err, service.ErrAppUserNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "用户不存在"))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, fallback+": "+err.Error()))
	}
}

func appUserDTO(user model.AppUser) gin.H {
	return gin.H{
		"id":          user.ID,
		"openid":      user.OpenID,
		"unionid":     user.UnionID,
		"phone":       user.Phone,
		"nickname":    user.Nickname,
		"nickName":    user.Nickname,
		"avatar":      user.Avatar,
		"gender":      user.Gender,
		"status":      user.Status,
		"lastLoginAt": user.LastLoginAt,
		"createdAt":   user.CreatedAt,
		"updatedAt":   user.UpdatedAt,
	}
}
