package application

import (
	"context"
	"time"

	"server/internal/features/auth/domain"
)

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type RefreshUseCase struct {
	Users  UserRepository
	Tokens RefreshTokenStore
	JWT    JWTService
}

func (uc *RefreshUseCase) Execute(ctx context.Context, req RefreshRequest) (TokenPair, error) {
	uid, err := uc.JWT.ParseRefresh(req.RefreshToken)
	if err != nil {
		return TokenPair{}, domain.ErrInvalidCredentials
	}

	// Atomic consume+rotate prevents refresh token replay and race conditions.

	u, err := uc.Users.FindByID(ctx, uid)
	if err != nil {
		return TokenPair{}, err
	}
	if u == nil {
		return TokenPair{}, domain.ErrInvalidCredentials
	}

	access, err := uc.JWT.SignAccess(uid, u.Role, 15*time.Minute)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, err := uc.JWT.SignRefresh(uid, 30*24*time.Hour)
	if err != nil {
		return TokenPair{}, err
	}

	rotatedUID, err := uc.Tokens.ConsumeAndRotate(ctx, req.RefreshToken, refresh, 30*24*time.Hour)
	if err != nil || rotatedUID != uid {
		return TokenPair{}, domain.ErrInvalidCredentials
	}

	return TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}
