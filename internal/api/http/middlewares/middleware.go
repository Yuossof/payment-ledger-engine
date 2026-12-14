package middlewares

import "github.com/Yuossof/internal/pkg/token"

type Middlewares struct {
	token *token.Manager
}

func LoadMiddlewares(token *token.Manager) *Middlewares {
	return &Middlewares{token: token}
}
