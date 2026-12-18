package server

import (
	handler "github.com/Yuossof/internal/api/http/handlers"
	"github.com/Yuossof/internal/api/http/handlers/account"
	"github.com/Yuossof/internal/api/http/handlers/auth"
	"github.com/Yuossof/internal/api/http/handlers/transfer"
	accountrepo "github.com/Yuossof/internal/api/repository/account"
	transferrepo "github.com/Yuossof/internal/api/repository/transfer"
	userrepo "github.com/Yuossof/internal/api/repository/user"
	accountusecase "github.com/Yuossof/internal/api/usecase/account"
	authusecase "github.com/Yuossof/internal/api/usecase/auth"
	transferusecase "github.com/Yuossof/internal/api/usecase/transfer"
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
	queries *db.Queries,
	pool *pgxpool.Pool,
	tokens *token.Manager,
) (*Dependencies, error) {

	validate := validation.New()

	userRepository := userrepo.NewRepository(queries)
	authUsecase := authusecase.NewUsecase(userRepository)
	authHandler := auth.NewHandler(
		authUsecase,
		tokens,
		cfg.SecureCookies,
		validate,
	)

	accountRepository := accountrepo.NewRepository(queries)
	accountUsecase := accountusecase.NewUsecase(accountRepository)
	accountHandler := account.NewHandler(accountUsecase, validate)

	transferRepository := transferrepo.NewRepository(queries, pool)
	transferUsecase := transferusecase.NewUsecase(transferRepository)
	transferHandler := transfer.NewHandler(transferUsecase)

	handlers := &handler.Handlers{
		Auth:     authHandler,
		Account:  accountHandler,
		Transfer: transferHandler,
	}

	return &Dependencies{
		Handlers: handlers,
	}, nil
}
