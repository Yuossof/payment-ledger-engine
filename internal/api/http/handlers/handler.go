package handler

import (
	"github.com/Yuossof/internal/api/http/handlers/account"
	"github.com/Yuossof/internal/api/http/handlers/auth"
)

type Handlers struct {
	Auth    *auth.Handler
	Account *account.Handler
	// Concert     *concert.Handler
	// Healthcheck *healthcheck.Handler
}
