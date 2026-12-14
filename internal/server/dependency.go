package server

import (
	handler "github.com/Yuossof/internal/api/http/handlers"
	"github.com/Yuossof/internal/api/http/handlers/auth"
	userrepo "github.com/Yuossof/internal/api/repository/user"
	authusecase "github.com/Yuossof/internal/api/usecase/auth"
	"github.com/Yuossof/internal/config"
	"github.com/Yuossof/internal/db"
	"github.com/Yuossof/internal/pkg/token"
	"github.com/Yuossof/internal/validation"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Dependencies struct {
	Handlers *handler.Handlers
}

func NewDependencies(
	cfg *config.Config,
	pool *pgxpool.Pool,
	tokens *token.Manager,
) (*Dependencies, error) {

	validate := validation.New()

	queries := db.New(pool)

	userRepository := userrepo.NewRepository(queries)
	authUsecase := authusecase.NewUsecase(userRepository)
	authHandler := auth.NewHandler(
		authUsecase,
		tokens,
		cfg.SecureCookies,
		validate,
	)

	handlers := &handler.Handlers{
		Auth: authHandler,
	}

	return &Dependencies{
		Handlers: handlers,
	}, nil
}
