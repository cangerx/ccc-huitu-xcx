package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
)

const CtxUserIDKey = "userId"
const CtxUsernameKey = "userName"
const CtxTokenIssuerKey = "tokenIssuer"

// Auth 校验 Authorization: Bearer <token>
// token 过期时返回 CodeTokenExpired，前端会自动用 refreshToken 换新并重试原请求
func Auth(jwtManager *pkg.JWTManager) gin.HandlerFunc {
	return tokenAuth(jwtManager, nil)
}

func AuthActiveAdmin(jwtManager *pkg.JWTManager, db *gorm.DB) gin.HandlerFunc {
	if db == nil {
		return Auth(jwtManager)
	}
	return tokenAuth(jwtManager, activeAdminUserValidator(db))
}

func AuthActiveApp(jwtManager *pkg.JWTManager, db *gorm.DB) gin.HandlerFunc {
	if db == nil {
		return Auth(jwtManager)
	}
	return tokenAuth(jwtManager, activeAppUserValidator(db))
}

type authUserValidator func(*gin.Context, *pkg.Claims) bool

func tokenAuth(jwtManager *pkg.JWTManager, validator authUserValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "未登录或登录已过期"))
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := jwtManager.Parse(tokenStr)
		if err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) {
				c.JSON(http.StatusOK, model.Fail(model.CodeTokenExpired, "token已过期"))
			} else {
				c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "无效的登录状态"))
			}
			c.Abort()
			return
		}
		if claims.TokenType != "access" {
			c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "无效的登录状态"))
			c.Abort()
			return
		}
		if validator != nil && !validator(c, claims) {
			return
		}

		c.Set(CtxUserIDKey, claims.UserID)
		c.Set(CtxUsernameKey, claims.Username)
		c.Set(CtxTokenIssuerKey, claims.Issuer)
		c.Next()
	}
}

func activeAdminUserValidator(db *gorm.DB) authUserValidator {
	return func(c *gin.Context, claims *pkg.Claims) bool {
		var user model.User
		if err := db.Select("id", "username", "status").First(&user, claims.UserID).Error; err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "用户不存在"))
			c.Abort()
			return false
		}
		if user.Status != nil && *user.Status == "2" {
			c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "账号已被禁用"))
			c.Abort()
			return false
		}
		claims.Username = user.Username
		return true
	}
}

func activeAppUserValidator(db *gorm.DB) authUserValidator {
	return func(c *gin.Context, claims *pkg.Claims) bool {
		var user model.AppUser
		if err := db.Select("id", "nickname", "status").First(&user, claims.UserID).Error; err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "用户不存在"))
			c.Abort()
			return false
		}
		if user.Status == model.AppUserStatusDisabled {
			c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "账号已被禁用"))
			c.Abort()
			return false
		}
		if strings.TrimSpace(user.Nickname) != "" {
			claims.Username = user.Nickname
		}
		return true
	}
}
