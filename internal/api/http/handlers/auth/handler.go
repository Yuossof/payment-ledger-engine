package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Yuossof/internal/api/http/request"
	"github.com/Yuossof/internal/api/http/response"
	"github.com/Yuossof/internal/api/usecase/auth"
	"github.com/Yuossof/internal/domain"
	"github.com/Yuossof/internal/pkg/token"
	"github.com/Yuossof/internal/validation"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	Usecase       *auth.Usecase
	tokens        *token.Manager
	secureCookies bool
	validate      *validator.Validate
}

func NewHandler(
	uc *auth.Usecase,
	tokens *token.Manager,
	secureCookies bool,
	validate *validator.Validate,
) *Handler {
	return &Handler{
		Usecase:       uc,
		tokens:        tokens,
		secureCookies: secureCookies,
		validate:      validate,
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := request.DecodeJSON(w, r, &req); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		details := validation.FormatErrors(err)
		response.Fail(w, http.StatusBadRequest,
			"validation_error",
			"Validation error",
			details,
		)
		return
	}

	if strings.TrimSpace(req.Username) == "" ||
		strings.TrimSpace(req.Email) == "" ||
		req.Password == "" {
		response.Fail(w, http.StatusBadRequest, "invalid_request", "Username, email, and password are required", nil)
		return
	}

	user, err := h.Usecase.Register(r.Context(), req.Username, req.Email, req.Password)

	if err != nil {
		if errors.Is(err, domain.ErrUsernameAlreadyExists) {
			response.Fail(
				w,
				http.StatusConflict,
				"username_taken",
				"Username is already taken",
				nil,
			)
			return
		}
		response.Fail(w, http.StatusBadRequest, "registration_failed", "Failed to register", nil)
		return
	}

	response.Success(
		w,
		http.StatusCreated,
		"Registration successful",
		user,
	)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := request.DecodeJSON(w, r, &req); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	if strings.TrimSpace(req.Email) == "" || req.Password == "" {
		response.Fail(w, http.StatusBadRequest, "invalid_request", "Email and password are required", nil)
		return
	}

	user, err := h.Usecase.Login(r.Context(), strings.TrimSpace(req.Email), req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			response.Fail(w, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password", nil)
			return
		}
		response.Fail(w, http.StatusInternalServerError, "internal_error", "Unable to log in", nil)
		return
	}

	pair, err := h.tokens.IssuePair(user.ID)
	if err != nil {
		response.Fail(w, http.StatusInternalServerError, "internal_error", "Unable to log in", nil)
		return
	}
	h.setTokenCookie(w, "access_token", pair.AccessToken, token.AccessTokenTTL)
	h.setTokenCookie(w, "refresh_token", pair.RefreshToken, token.RefreshTokenTTL)

	response.Success(w, http.StatusOK, "Login successful", user)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	refreshCookie, err := r.Cookie("refresh_token")
	if err != nil {
		response.Fail(w, http.StatusUnauthorized, "invalid_token", "A valid refresh token is required", nil)
		return
	}

	subject, err := h.tokens.ParseRefresh(refreshCookie.Value)
	if err != nil {
		response.Fail(w, http.StatusUnauthorized, "invalid_token", "A valid refresh token is required", nil)
		return
	}

	accessToken, err := h.tokens.IssueAccess(subject)
	if err != nil {
		response.Fail(w, http.StatusInternalServerError, "internal_error", "Unable to refresh access token", nil)
		return
	}

	h.setTokenCookie(w, "access_token", accessToken, token.AccessTokenTTL)
	response.Success(w, http.StatusOK, "Access token refreshed", nil)
}

func (h *Handler) setTokenCookie(w http.ResponseWriter, name, value string, ttl time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(ttl.Seconds()),
	})
}
