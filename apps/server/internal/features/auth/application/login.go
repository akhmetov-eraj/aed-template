package application

import (
	"context"
	"time"

	"server/internal/features/auth/domain"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type TokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type LoginUseCase struct {
	Users  UserRepository
	Tokens RefreshTokenStore
	Hasher PasswordHasher
	JWT    JWTService
}

func (uc *LoginUseCase) Execute(ctx context.Context, req LoginRequest) (TokenPair, error) {
	u, err := uc.Users.FindByEmail(ctx, domain.Email(req.Email))
	if err != nil {
		return TokenPair{}, err
	}
	if u == nil || !uc.Hasher.Verify(u.PasswordHash, req.Password) {
		return TokenPair{}, domain.ErrInvalidCredentials
	}

	access, err := uc.JWT.SignAccess(u.ID, u.Role, 15*time.Minute)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, err := uc.JWT.SignRefresh(u.ID, 30*24*time.Hour)
	if err != nil {
		return TokenPair{}, err
	}
	if err := uc.Tokens.Set(ctx, refresh, u.ID, 30*24*time.Hour); err != nil {
		return TokenPair{}, err
	}

	return TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}
