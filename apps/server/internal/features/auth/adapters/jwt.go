package adapters

import (
	"time"

	"server/internal/features/auth/application"
	"server/internal/features/auth/domain"

	"github.com/golang-jwt/jwt/v5"
)

type JWT struct {
	accessSecret  []byte
	refreshSecret []byte
	issuer        string
}

var _ application.JWTService = (*JWT)(nil)

func NewJWT(accessSecret, refreshSecret, issuer string) *JWT {
	return &JWT{accessSecret: []byte(accessSecret), refreshSecret: []byte(refreshSecret), issuer: issuer}
}

type accessClaims struct {
	UserID string `json:"uid"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type refreshClaims struct {
	UserID string `json:"uid"`
	jwt.RegisteredClaims
}

func (j *JWT) SignAccess(userID domain.UserID, role string, ttl time.Duration) (string, error) {
	now := time.Now()
	c := accessClaims{
		UserID: string(userID),
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(j.accessSecret)
}

func (j *JWT) SignRefresh(userID domain.UserID, ttl time.Duration) (string, error) {
	now := time.Now()
	c := refreshClaims{
		UserID: string(userID),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(j.refreshSecret)
}

func (j *JWT) ParseAccess(token string) (userID domain.UserID, role string, err error) {
	parsed, err := jwt.ParseWithClaims(token, &accessClaims{}, func(t *jwt.Token) (any, error) {
		return j.accessSecret, nil
	})
	if err != nil {
		return "", "", err
	}
	c, ok := parsed.Claims.(*accessClaims)
	if !ok || !parsed.Valid {
		return "", "", jwt.ErrTokenInvalidClaims
	}
	return domain.UserID(c.UserID), c.Role, nil
}

func (j *JWT) ParseRefresh(token string) (userID domain.UserID, err error) {
	parsed, err := jwt.ParseWithClaims(token, &refreshClaims{}, func(t *jwt.Token) (any, error) {
		return j.refreshSecret, nil
	})
	if err != nil {
		return "", err
	}
	c, ok := parsed.Claims.(*refreshClaims)
	if !ok || !parsed.Valid {
		return "", jwt.ErrTokenInvalidClaims
	}
	return domain.UserID(c.UserID), nil
}
