package account

import (
	"context"

	"github.com/Yuossof/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Repository struct {
	queries *db.Queries
}

func NewRepository(queries *db.Queries) *Repository {
	return &Repository{
		queries: queries,
	}
}

func (r *Repository) CreateAccount(ctx context.Context, userId string, currency string) (db.Account, error) {
	var ownerID pgtype.UUID
	if err := ownerID.Scan(userId); err != nil {
		return db.Account{}, err
	}

	rows, err := r.queries.CreateAccount(ctx, db.CreateAccountParams{
		OwnerID:  ownerID,
		Currency: currency,
	})

	if err != nil {
		return db.Account{}, err
	}

	return rows, nil
}
