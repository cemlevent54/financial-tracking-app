package categories

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrCategoryNotFound = apperr.Define("categories.not_found", http.StatusNotFound, "category not found", "Kategori bulunamadı.")

type Repository interface {
	Create(ctx context.Context, c *models.Category) error
	ListByUser(ctx context.Context, userID uuid.UUID, categoryType string) ([]models.Category, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Category, error)
	Update(ctx context.Context, c *models.Category) error
	SoftDelete(ctx context.Context, id, userID uuid.UUID) error
}

type categoryRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) Create(ctx context.Context, c *models.Category) error {
	q := `INSERT INTO categories (id, user_id, name, type, color_hex, icon, is_active)
	      VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING created_at, updated_at`
	return r.db.QueryRow(ctx, q, c.ID, c.UserID, c.Name, c.Type, c.ColorHex, c.Icon, c.IsActive).
		Scan(&c.CreatedAt, &c.UpdatedAt)
}

func (r *categoryRepository) ListByUser(ctx context.Context, userID uuid.UUID, categoryType string) ([]models.Category, error) {
	q := `SELECT id, user_id, name, type, color_hex, icon, is_active, created_at, updated_at
	      FROM categories WHERE user_id = $1 AND is_active = TRUE`
	args := []any{userID}
	if categoryType != "" {
		q += ` AND type = $2`
		args = append(args, categoryType)
	}
	q += ` ORDER BY name ASC`

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Category{}
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &c.Type, &c.ColorHex, &c.Icon, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (r *categoryRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Category, error) {
	q := `SELECT id, user_id, name, type, color_hex, icon, is_active, created_at, updated_at
	      FROM categories WHERE id = $1 AND user_id = $2`
	var c models.Category
	err := r.db.QueryRow(ctx, q, id, userID).Scan(
		&c.ID, &c.UserID, &c.Name, &c.Type, &c.ColorHex, &c.Icon, &c.IsActive, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *categoryRepository) Update(ctx context.Context, c *models.Category) error {
	q := `UPDATE categories SET name = $1, type = $2, color_hex = $3, icon = $4
	      WHERE id = $5 AND user_id = $6 RETURNING updated_at`
	err := r.db.QueryRow(ctx, q, c.Name, c.Type, c.ColorHex, c.Icon, c.ID, c.UserID).Scan(&c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCategoryNotFound
		}
		return err
	}
	return nil
}

func (r *categoryRepository) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	q := `UPDATE categories SET is_active = FALSE WHERE id = $1 AND user_id = $2 AND is_active = TRUE`
	cmd, err := r.db.Exec(ctx, q, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrCategoryNotFound
	}
	return nil
}
