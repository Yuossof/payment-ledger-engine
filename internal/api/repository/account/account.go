package account

import (
	"context"
	"errors"
	"math/rand/v2"
	"strconv"

	"github.com/Yuossof/internal/db"
	"github.com/Yuossof/internal/domain"
	"github.com/jackc/pgx/v5/pgconn"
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
		AccountName: strconv.Itoa(rand.IntN(900_000_000) + 100_000_000),
		OwnerID:     ownerID,
		Currency:    currency,
	})

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" &&
				pgErr.ConstraintName == "accounts_owner_id_currency_key" {
				return db.Account{}, domain.ErrAccountAlreadyExists
			}
		}

		return db.Account{}, err
	}

	return rows, nil
}
