package account

import (
	"context"

	"github.com/Yuossof/internal/api/repository/account"
	"github.com/Yuossof/internal/db"
)

type Usecase struct {
	accountRepo *account.Repository
}

func NewUsecase(accountReposirtory *account.Repository) *Usecase {
	return &Usecase{
		accountRepo: accountReposirtory,
	}
}

func (uc *Usecase) CreateAccount(ctx context.Context, userId string, currency string) (db.Account, error) {
	account, err := uc.accountRepo.CreateAccount(ctx, userId, currency)
	if err != nil {
		return db.Account{}, err
	}

	return account, nil
}
