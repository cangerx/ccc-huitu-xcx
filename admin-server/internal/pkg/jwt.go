package pkg

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID    uint   `json:"userId"`
	Username  string `json:"userName"`
	TokenType string `json:"tokenType"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret     []byte
	expireHour int
	issuer     string
}

func NewJWTManager(secret string, expireHour int) *JWTManager {
	return NewJWTManagerWithIssuer(secret, expireHour, "admin")
}

func NewJWTManagerWithIssuer(secret string, expireHour int, issuer string) *JWTManager {
	return &JWTManager{secret: []byte(secret), expireHour: expireHour, issuer: issuer}
}

// GenerateAccessToken 短期访问 token
func (m *JWTManager) GenerateAccessToken(userID uint, username string) (string, error) {
	claims := Claims{
		UserID:    userID,
		Username:  username,
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(m.expireHour) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    m.issuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// GenerateRefreshToken 长期刷新 token，有效期是访问 token 的 7 倍
func (m *JWTManager) GenerateRefreshToken(userID uint, username string) (string, error) {
	claims := Claims{
		UserID:    userID,
		Username:  username,
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(m.expireHour*7) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    m.issuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

func (m *JWTManager) Parse(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	if m.issuer != "" && claims.Issuer != m.issuer {
		return nil, errors.New("invalid issuer")
	}
	return claims, nil
}

func (m *JWTManager) ExpireSeconds() int {
	return m.expireHour * 3600
}

func (m *JWTManager) RefreshExpireSeconds() int {
	return m.expireHour * 7 * 3600
}
