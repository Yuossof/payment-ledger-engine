package user

import (
	"context"
	"errors"

	"github.com/Yuossof/internal/api/repository"
	"github.com/Yuossof/internal/db"
	"github.com/Yuossof/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	queries *db.Queries
}

func NewRepository(queries *db.Queries) *Repository {
	return &Repository{
		queries: queries,
	}
}

func (r *Repository) CreateUser(ctx context.Context, data db.CreateUserParams) (*entity.User, error) {
	rows, err := r.queries.CreateUser(ctx, data)
	if err != nil {
		return nil, err
	}

	if !rows.ID.Valid {
		return nil, errors.New("invalid user ID")
	}

	return &entity.User{
		ID:       uuid.UUID(rows.ID.Bytes),
		Email:    rows.Email,
		Username: rows.Username,
	}, nil
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (*entity.User, string, error) {
	row, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", repository.ErrNotFound
		}
		return nil, "", err
	}

	if !row.ID.Valid {
		return nil, "", errors.New("invalid user ID")
	}

	return &entity.User{
		ID:       uuid.UUID(row.ID.Bytes),
		Username: row.Username,
		Email:    row.Email,
	}, row.PasswordHash, nil
}

func (r *Repository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	row, err := r.queries.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}

	return &entity.User{
		ID:       uuid.UUID(row.ID.Bytes),
		Username: row.Username,
		Email:    row.Email,
	}, nil
}
