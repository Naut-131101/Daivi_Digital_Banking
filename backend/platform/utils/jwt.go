package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Struct TokenClaims: những gì được lưu bên trong access token
type TokenClaims struct {
	Role                 string `json:"role"`           // vai trò
	SessionID            string `json:"sid"`            // id của phiên đăng nhập
	Scope                string `json:"scope"`          // full hoặc activation
	TokenVersion         int    `json:"tv"`             // phải giống token_version trong database thì token mới dùng được
	Kind                 string `json:"kind,omitempty"` // "customer" là token của khách; để trống là token của nhân viên
	jwt.RegisteredClaims        // có sẵn sub (id người dùng), exp (thời điểm hết hạn)...
}

var ErrExpired = errors.New("token hết hạn")

// Hàm CreateToken: tạo và ký một access token mới cho nhân viên
func CreateToken(secret, staffID, role, sessionID, scope string, tokenVersion int, ttl time.Duration) (string, time.Time, error) {
	expiresAt := time.Now().Add(ttl)
	claims := TokenClaims{
		Role: role, SessionID: sessionID, Scope: scope, TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   staffID,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	return signed, expiresAt, err
}

// Hàm ParseToken: kiểm tra chữ ký, hạn dùng rồi đọc nội dung token
func ParseToken(secret, tokenString string) (*TokenClaims, error) {
	claims := &TokenClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if errors.Is(err, jwt.ErrTokenExpired) {
		return nil, ErrExpired
	}
	if err != nil {
		return nil, err
	}
	return claims, nil
}

// Hàm CreateCustomerToken: tạo access token cho khách hàng (kind = "customer").
// Token của khách không dùng được ở API nhân viên và ngược lại.
func CreateCustomerToken(secret, userID, sessionID, scope string, tokenVersion int, ttl time.Duration) (string, time.Time, error) {
	expiresAt := time.Now().Add(ttl)
	claims := TokenClaims{
		Role: "CUSTOMER", SessionID: sessionID, Scope: scope, TokenVersion: tokenVersion, Kind: "customer",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	return signed, expiresAt, err
}

// Hàm ParseTokenAnyTime: kiểm tra chữ ký rồi đọc token, không xét hạn dùng (chỉ để hỏi phiên còn hay đã bị thay)
func ParseTokenAnyTime(secret, tokenString string) (*TokenClaims, error) {
	claims := &TokenClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithoutClaimsValidation())
	if err != nil {
		return nil, err
	}
	return claims, nil
}
