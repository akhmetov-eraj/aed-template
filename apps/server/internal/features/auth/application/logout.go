package application

import (
	"context"
)

type LogoutRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type LogoutUseCase struct {
	Tokens RefreshTokenStore
}

func (uc *LogoutUseCase) Execute(ctx context.Context, req LogoutRequest) error {
	if req.RefreshToken == "" {
		return nil
	}
	return uc.Tokens.Delete(ctx, req.RefreshToken)
}
