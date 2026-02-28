package application

import (
	"context"
	"testing"
	"time"

	"server/internal/features/auth/domain"
)

type memUsers struct {
	byEmail map[domain.Email]*domain.User
}

func (m memUsers) FindByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	_ = ctx
	return m.byEmail[email], nil
}
func (m memUsers) FindByID(ctx context.Context, id domain.UserID) (*domain.User, error) {
	_ = ctx
	_ = id
	return nil, nil
}
func (m memUsers) Create(ctx context.Context, u *domain.User) error {
	_ = ctx
	_ = u
	return nil
}

type noopTokens struct{}

func (noopTokens) Set(context.Context, string, domain.UserID, time.Duration) error { return nil }
func (noopTokens) Get(context.Context, string) (domain.UserID, error) { return "", nil }
func (noopTokens) Delete(context.Context, string) error { return nil }
func (noopTokens) ConsumeAndRotate(context.Context, string, string, time.Duration) (domain.UserID, error) {
	return "", nil
}

type stubHasher struct{ ok bool }

func (h stubHasher) Hash(pw string) (string, error) { return pw, nil }
func (h stubHasher) Verify(hash, pw string) bool {
	_ = hash
	_ = pw
	return h.ok
}

type stubJWT struct{}

func (stubJWT) SignAccess(domain.UserID, string, time.Duration) (string, error) { return "a", nil }
func (stubJWT) SignRefresh(domain.UserID, time.Duration) (string, error) { return "r", nil }
func (stubJWT) ParseAccess(string) (domain.UserID, string, error) { return "", "", nil }
func (stubJWT) ParseRefresh(string) (domain.UserID, error) { return "", nil }

func TestLoginUseCase_OK(t *testing.T) {
	uc := &LoginUseCase{
		Users: memUsers{byEmail: map[domain.Email]*domain.User{
			"a@b.com": {ID: "1", Email: "a@b.com", PasswordHash: "hash", Role: "user"},
		}},
		Tokens: noopTokens{},
		Hasher: stubHasher{ok: true},
		JWT:    stubJWT{},
	}

	res, err := uc.Execute(context.Background(), LoginRequest{Email: "a@b.com", Password: "pw"})
	if err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
	if res.AccessToken == "" || res.RefreshToken == "" {
		t.Fatalf("expected tokens")
	}
}

func TestLoginUseCase_InvalidCreds(t *testing.T) {
	uc := &LoginUseCase{
		Users: memUsers{byEmail: map[domain.Email]*domain.User{
			"a@b.com": {ID: "1", Email: "a@b.com", PasswordHash: "hash", Role: "user"},
		}},
		Tokens: noopTokens{},
		Hasher: stubHasher{ok: false},
		JWT:    stubJWT{},
	}

	_, err := uc.Execute(context.Background(), LoginRequest{Email: "a@b.com", Password: "pw"})
	if err == nil {
		t.Fatalf("expected err")
	}
}
