package handler

import (
	"errors"
	"net/http"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
	"ai-xcx-admin/internal/service"
)

type AuthHandler struct {
	db           *gorm.DB
	jwt          *pkg.JWTManager
	enforcer     *casbin.Enforcer
	loginLimiter *loginLimiter
}

func NewAuthHandler(db *gorm.DB, jwt *pkg.JWTManager, enforcer *casbin.Enforcer) *AuthHandler {
	return &AuthHandler{db: db, jwt: jwt, enforcer: enforcer, loginLimiter: defaultAdminLoginLimiter}
}

type loginRequest struct {
	UserName string `json:"userName" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login 对应前端 fetchLogin，返回 Api.Auth.LoginToken { token, refreshToken }
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	limiterKey := adminLoginLimiterKey(req.UserName, c.ClientIP())
	if h.loginLimiter != nil && !h.loginLimiter.allow(limiterKey) {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "登录失败次数过多，请稍后再试"))
		return
	}

	var user model.User
	if err := h.db.Where("username = ?", req.UserName).First(&user).Error; err != nil {
		if h.loginLimiter != nil {
			h.loginLimiter.recordFailure(limiterKey)
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "用户名或密码错误"))
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		if h.loginLimiter != nil {
			h.loginLimiter.recordFailure(limiterKey)
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "用户名或密码错误"))
		return
	}

	if user.Status != nil && *user.Status == "2" {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "账号已被禁用"))
		return
	}

	accessToken, err := h.jwt.GenerateAccessToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "生成token失败"))
		return
	}
	refreshToken, err := h.jwt.GenerateRefreshToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "生成token失败"))
		return
	}
	if h.loginLimiter != nil {
		h.loginLimiter.reset(limiterKey)
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"token":        accessToken,
		"refreshToken": refreshToken,
	}))
}

func adminLoginLimiterKey(username, ip string) string {
	return username + "|" + ip
}

// GetUserInfo 对应前端 fetchGetUserInfo，返回 Api.Auth.UserInfo { userId, userName, roles, buttons }
func (h *AuthHandler) GetUserInfo(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	var user model.User
	if err := h.db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "用户不存在"))
		return
	}

	roles, buttons := loadUserPermissions(h.db, h.enforcer, userID)

	c.JSON(http.StatusOK, model.Success(gin.H{
		"userId":   fmtUint(userID),
		"userName": user.Username,
		"roles":    roles,
		"buttons":  buttons,
	}))
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// RefreshToken 对应前端 fetchRefreshToken
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	claims, err := h.jwt.Parse(req.RefreshToken)
	if err != nil || claims.TokenType != "refresh" {
		c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "刷新令牌已失效，请重新登录"))
		return
	}
	var user model.User
	if err := h.db.First(&user, claims.UserID).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "用户不存在"))
		return
	}
	if user.Status != nil && *user.Status == "2" {
		c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "账号已被禁用"))
		return
	}

	accessToken, err := h.jwt.GenerateAccessToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "生成token失败"))
		return
	}
	refreshToken, err := h.jwt.GenerateRefreshToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "生成token失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"token":        accessToken,
		"refreshToken": refreshToken,
	}))
}

type changePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required"`
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := service.ValidateAdminPassword(req.NewPassword); err != nil {
		h.writeChangePasswordError(c, err)
		return
	}
	if req.OldPassword == req.NewPassword {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "新密码不能与当前密码相同"))
		return
	}

	userID := c.GetUint(middlewareUserIDKey)
	var user model.User
	if err := h.db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "用户不存在"))
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "当前密码错误"))
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "修改密码失败"))
		return
	}
	if err := h.db.Model(&model.User{}).Where("id = ?", userID).Update("password", string(hash)).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "修改密码失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *AuthHandler) writeChangePasswordError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrPasswordRequired):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "新密码不能为空"))
	case errors.Is(err, service.ErrPasswordWeak):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "密码强度不足，需8-64位且同时包含字母和数字"))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "修改密码失败: "+err.Error()))
	}
}
