package router

import (
	handler "github.com/Yuossof/internal/api/http/handlers"
	"github.com/Yuossof/internal/api/http/middlewares"
	"github.com/go-chi/chi/v5"
)

func registerRoutes(
	r chi.Router,
	handlers *handler.Handlers,
	middlewares *middlewares.Middlewares,
) {
	r.Route("/api/v1", func(r chi.Router) {

		// r.Get("/health", handlers.Healthcheck.Check)

		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", handlers.Auth.Register)
			r.Post("/login", handlers.Auth.Login)
			r.Post("/refresh", handlers.Auth.Refresh)
		})

		r.Route("/accounts", func(r chi.Router) {
			r.Use(middlewares.Authenticate)
			r.Post("/", handlers.Account.CreateAccount)
		})

		r.Route("/transfers", func(r chi.Router) {
			r.Use(middlewares.Authenticate)
			r.Post("/", handlers.Transfer.CreateTransfer)
			r.Get("/:id", handlers.Transfer.ListAccountTransfers)
		})
	})
}
