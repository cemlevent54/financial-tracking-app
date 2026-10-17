package auth

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrUserNotFound = apperr.UserNotFound
var ErrEmailExists = apperr.EmailExists

// uniqueViolation is the PostgreSQL SQLSTATE for a unique constraint violation.
const uniqueViolation = "23505"

type Repository interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	CreateRefreshToken(ctx context.Context, rt *models.RefreshToken) error
	GetRefreshToken(ctx context.Context, tokenHash string) (*models.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
}

type authRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &authRepository{db: db}
}

func (r *authRepository) CreateUser(ctx context.Context, user *models.User) error {
	q := `INSERT INTO users (id, email, password_hash, name, is_active) 
		  VALUES ($1, $2, $3, $4, $5) RETURNING created_at, updated_at`

	err := r.db.QueryRow(ctx, q, user.ID, user.Email, user.PasswordHash, user.Name, user.IsActive).
		Scan(&user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return ErrEmailExists
		}
		return err
	}
	return nil
}

func (r *authRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	q := `SELECT id, email, password_hash, name, is_active, last_login_at, created_at, updated_at 
	      FROM users WHERE email = $1`

	var u models.User
	err := r.db.QueryRow(ctx, q, email).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *authRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	q := `SELECT id, email, password_hash, name, is_active, last_login_at, created_at, updated_at 
	      FROM users WHERE id = $1`

	var u models.User
	err := r.db.QueryRow(ctx, q, id).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *authRepository) CreateRefreshToken(ctx context.Context, rt *models.RefreshToken) error {
	q := `INSERT INTO refresh_tokens (id, user_id, token_hash, user_agent, ip_address, expires_at)
	      VALUES ($1, $2, $3, $4, $5, $6) RETURNING created_at`
	return r.db.QueryRow(ctx, q, rt.ID, rt.UserID, rt.TokenHash, rt.UserAgent, rt.IPAddress, rt.ExpiresAt).Scan(&rt.CreatedAt)
}

func (r *authRepository) GetRefreshToken(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {
	q := `SELECT id, user_id, token_hash, user_agent, ip_address, expires_at, revoked_at, created_at 
	      FROM refresh_tokens WHERE token_hash = $1`
	var rt models.RefreshToken
	err := r.db.QueryRow(ctx, q, tokenHash).Scan(
		&rt.ID, &rt.UserID, &rt.TokenHash, &rt.UserAgent, &rt.IPAddress, &rt.ExpiresAt, &rt.RevokedAt, &rt.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("token not found")
		}
		return nil, err
	}
	return &rt, nil
}

func (r *authRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	q := `UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`
	cmd, err := r.db.Exec(ctx, q, tokenHash)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("token not found or already revoked")
	}
	return nil
}
