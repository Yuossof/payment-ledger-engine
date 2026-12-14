package middlewares

import (
	"context"
	"errors"
	"net/http"

	"github.com/Yuossof/internal/api/http/response"
)

type contextKey string

const UserIDKey contextKey = "userID"

func (m *Middlewares) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookies, err := r.Cookie("access_token")
		if err != nil {
			if errors.Is(err, http.ErrNoCookie) {
				response.Fail(w, http.StatusUnauthorized, "", "Authentication error", nil)
				return
			}

			response.Fail(w, http.StatusBadRequest, "invalid_request", "Invalid request", nil)
			return
		}

		userID, err := m.token.ParseAccess(cookies.Value)
		if err != nil {
			response.Fail(w, http.StatusBadRequest, "invalid_token", "Invalid token", nil)
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
