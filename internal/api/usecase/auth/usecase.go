package auth

import (
	"context"
	"errors"

	"github.com/Yuossof/internal/api/repository"
	"github.com/Yuossof/internal/api/repository/user"
	"github.com/Yuossof/internal/db"
	"github.com/Yuossof/internal/domain"
	"github.com/Yuossof/internal/domain/entity"
	"github.com/Yuossof/internal/pkg/passwordpkg"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type Usecase struct {
	userRepo *user.Repository
}

func NewUsecase(userRepo *user.Repository) *Usecase {
	return &Usecase{userRepo: userRepo}
}

func (uc *Usecase) Register(
	ctx context.Context,
	username string,
	email string,
	password string,
) (*entity.User, error) {
	existing_user, err := uc.userRepo.GetByUsername(ctx, username)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	if existing_user != nil {
		return nil, domain.ErrUsernameAlreadyExists
	}

	hashedPassword, err := passwordpkg.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user, err := uc.userRepo.CreateUser(ctx, db.CreateUserParams{
		Username:     username,
		Email:        email,
		PasswordHash: hashedPassword,
	})

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (uc *Usecase) Login(
	ctx context.Context,
	email string,
	password string,
) (*entity.User, error) {
	profile, passwordHash, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !passwordpkg.VerifyPassword(password, passwordHash) {
		return nil, ErrInvalidCredentials
	}

	return profile, nil
}
