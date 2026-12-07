// Package jwtx 封装带有效期和唯一编号的 HS256 应用令牌。
package jwtx

import (
	"errors"
	"strconv"
	"time"

	"github.com/Gpihuier/g6r-car/pkg/utlis"
	"github.com/golang-jwt/jwt/v5"
)

// Claims 使用 subject 标识用户，ID 可供调用方单独撤销本次登录。
type Claims struct {
	jwt.RegisteredClaims
	Provider string `json:"provider"`
}

type Signer struct {
	key    []byte
	issuer string
}

// New 要求各服务实例使用同一份至少 256 位的签名密钥。
func New(key []byte, issuer string) (*Signer, error) {
	if len(key) < 32 || issuer == "" {
		return nil, errors.New("JWT signing key or issuer invalid")
	}
	return &Signer{key: append([]byte(nil), key...), issuer: issuer}, nil
}

// Issue 每次登录生成独立的 jti，以便同一用户在多台设备上分别退出。
func (s *Signer) Issue(userID int64, provider string, ttl time.Duration) (string, error) {
	if userID <= 0 || provider == "" || ttl <= 0 {
		return "", errors.New("invalid identity or lifetime")
	}
	now := time.Now()
	claims := Claims{
		Provider:  provider,
		Subject:   strconv.FormatInt(userID, 10),
		ID:        utlis.RandomHex(16),
		Issuer:    s.issuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.key)
}

// Verify 校验算法、签发方和到期时间，再将身份交给业务层。
func (s *Signer) Verify(raw string) (Claims, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(raw, &claims, func(t *jwt.Token) (any, error) { return s.key, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(s.issuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil {
		return Claims{}, err
	}
	if claims.ID == "" || claims.Provider == "" || claims.Subject == "" {
		return Claims{}, errors.New("missing identity claims")
	}
	return claims, nil
}
