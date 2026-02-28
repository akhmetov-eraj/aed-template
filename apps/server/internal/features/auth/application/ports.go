package application

import (
	"context"
	"time"

	"server/internal/features/auth/domain"
)

type UserRepository interface {
	FindByEmail(ctx context.Context, email domain.Email) (*domain.User, error)
	FindByID(ctx context.Context, id domain.UserID) (*domain.User, error)
	Create(ctx context.Context, u *domain.User) error
}

type RefreshTokenStore interface {
	Set(ctx context.Context, token string, userID domain.UserID, ttl time.Duration) error
	Get(ctx context.Context, token string) (domain.UserID, error)
	Delete(ctx context.Context, token string) error
	ConsumeAndRotate(ctx context.Context, oldToken, newToken string, ttl time.Duration) (domain.UserID, error)
}

type PasswordHasher interface {
	Hash(pw string) (string, error)
	Verify(hash, pw string) bool
}

type JWTService interface {
	SignAccess(userID domain.UserID, role string, ttl time.Duration) (string, error)
	SignRefresh(userID domain.UserID, ttl time.Duration) (string, error)
	ParseAccess(token string) (userID domain.UserID, role string, err error)
	ParseRefresh(token string) (userID domain.UserID, err error)
}
