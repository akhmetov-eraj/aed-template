package adapters

import (
	"context"
	"errors"
	"time"

	"server/internal/features/auth/application"
	"server/internal/features/auth/domain"
	"server/internal/infrastructure/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	DB *pgxpool.Pool
}

var _ application.UserRepository = (*UserRepo)(nil)

func (r *UserRepo) FindByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	q := postgres.QuerierFrom(ctx, r.DB)
	row := q.QueryRow(ctx, `select id, email, password_hash, role, created_at from users where email=$1`, string(email))

	var u domain.User
	var id, em, hash, role string
	var created time.Time
	if err := row.Scan(&id, &em, &hash, &role, &created); err != nil {
		// pgx returns error for no rows; keep it simple for now
		return nil, nil
	}
	u.ID = domain.UserID(id)
	u.Email = domain.Email(em)
	u.PasswordHash = hash
	u.Role = role
	u.CreatedAt = created
	return &u, nil
}

func (r *UserRepo) FindByID(ctx context.Context, uid domain.UserID) (*domain.User, error) {
	q := postgres.QuerierFrom(ctx, r.DB)
	row := q.QueryRow(ctx, `select id, email, password_hash, role, created_at from users where id=$1`, string(uid))

	var u domain.User
	var id, em, hash, role string
	var created time.Time
	if err := row.Scan(&id, &em, &hash, &role, &created); err != nil {
		return nil, nil
	}
	u.ID = domain.UserID(id)
	u.Email = domain.Email(em)
	u.PasswordHash = hash
	u.Role = role
	u.CreatedAt = created
	return &u, nil
}

func (r *UserRepo) Create(ctx context.Context, u *domain.User) error {
	if u == nil {
		return errors.New("nil user")
	}
	q := postgres.QuerierFrom(ctx, r.DB)
	_, err := q.Exec(ctx, `insert into users(id, email, password_hash, role, created_at) values ($1,$2,$3,$4,$5)`, string(u.ID), string(u.Email), u.PasswordHash, u.Role, u.CreatedAt)
	return err
}
