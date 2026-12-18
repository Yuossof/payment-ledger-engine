package transfer

import (
	"context"

	"github.com/Yuossof/internal/api/repository/transfer"
	"github.com/Yuossof/internal/db"
	"github.com/Yuossof/internal/domain/entity"
)

type Usecase struct {
	transferRepo *transfer.Repository
}

func NewUsecase(transferRepo *transfer.Repository) *Usecase {
	return &Usecase{
		transferRepo: transferRepo,
	}
}

func (uc *Usecase) CreateTransfer(ctx context.Context, data entity.Transfer) error {
	err := uc.transferRepo.CreateTransfer(ctx, data)
	if err != nil {
		return err
	}

	return nil
}

func (uc *Usecase) ListAccountTransfers(ctx context.Context, userId string) ([]db.GetAccountTransfersRow, error) {
	transfers, err := uc.transferRepo.ListAccountTransfers(ctx, userId)
	if err != nil {
		return nil, err
	}

	return transfers, nil
}
