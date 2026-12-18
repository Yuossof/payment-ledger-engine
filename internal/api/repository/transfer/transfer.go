package transfer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Yuossof/internal/db"
	"github.com/Yuossof/internal/domain"
	"github.com/Yuossof/internal/domain/entity"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	queries *db.Queries
	db      *pgxpool.Pool
}

func NewRepository(queries *db.Queries, pool *pgxpool.Pool) *Repository {
	return &Repository{
		queries: queries,
		db:      pool,
	}
}

func (r *Repository) CreateTransfer(ctx context.Context, data entity.Transfer) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	var FromAccountID pgtype.UUID
	err = FromAccountID.Scan(data.FromAccountID)
	if err != nil {
		return err
	}

	var ToAccountID pgtype.UUID
	err = ToAccountID.Scan(data.ToAccountID)
	if err != nil {
		return err
	}

	qtx := r.queries.WithTx(tx)

	rowsAffected, err := qtx.DeductBalance(ctx, db.DeductBalanceParams{
		ID:      FromAccountID,
		Balance: int64(data.Amount),
	})

	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domain.ErrInsufficientBalance
	}

	if rowsAffected != 1 {
		return fmt.Errorf("deduct balance affected %d rows, expected 1", rowsAffected)
	}

	rowsAffected, err = qtx.AddBalance(ctx, db.AddBalanceParams{
		ID:      ToAccountID,
		Balance: int64(data.Amount),
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrAccountNotFound
	}
	if rowsAffected != 1 {
		return fmt.Errorf("add balance affected %d rows, expected 1", rowsAffected)
	}

	tr, err := qtx.CreateTransfer(ctx, db.CreateTransferParams{
		FromAccountID: FromAccountID,
		ToAccountID:   ToAccountID,
		Amount:        int64(data.Amount),
	})

	if err != nil {
		return err
	}

	if err = qtx.CreateEntry(ctx, db.CreateEntryParams{
		AccountID:  FromAccountID,
		Amount:     -int64(data.Amount),
		TransferID: tr.ID,
	}); err != nil {
		return err
	}

	if err = qtx.CreateEntry(ctx, db.CreateEntryParams{
		AccountID:  ToAccountID,
		Amount:     int64(data.Amount),
		TransferID: tr.ID,
	}); err != nil {
		return err
	}

	payload, err := json.Marshal(struct {
		TransferID    string `json:"transfer_id"`
		FromAccountID string `json:"from_account_id"`
		ToAccountID   string `json:"to_account_id"`
		Amount        int64  `json:"amount"`
	}{
		TransferID:    tr.ID.String(),
		FromAccountID: data.FromAccountID,
		ToAccountID:   data.ToAccountID,
		Amount:        int64(data.Amount),
	})
	if err != nil {
		return fmt.Errorf("marshal transfer outbox payload: %w", err)
	}

	if _, err := qtx.CreateOutboxEvent(ctx, db.CreateOutboxEventParams{
		EventType: "send_notification",
		Payload:   payload,
	}); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *Repository) ListAccountTransfers(ctx context.Context, userId string) ([]db.GetAccountTransfersRow, error) {
	var fromAccountID pgtype.UUID

	err := fromAccountID.Scan(userId)
	if err != nil {
		return nil, domain.ErrInvalidUUID
	}

	transfers, err := r.queries.GetAccountTransfers(ctx, fromAccountID)
	if err != nil {
		return nil, err
	}

	return transfers, nil
}
