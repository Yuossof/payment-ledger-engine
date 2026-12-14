package router

import (
	"net/http"

	handler "github.com/Yuossof/internal/api/http/handlers"
	"github.com/Yuossof/internal/api/http/middlewares"
	"github.com/Yuossof/internal/pkg/token"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func New(handlers *handler.Handlers, tokenManager *token.Manager) http.Handler {
	r := chi.NewRouter()

	middlewares := middlewares.LoadMiddlewares(tokenManager)

	// Global middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	registerRoutes(r, handlers, middlewares)

	return r
}
