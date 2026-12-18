package account

import (
	"errors"
	"net/http"

	"github.com/Yuossof/internal/api/http/middlewares"
	"github.com/Yuossof/internal/api/http/request"
	"github.com/Yuossof/internal/api/http/response"
	"github.com/Yuossof/internal/api/usecase/account"
	"github.com/Yuossof/internal/domain"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type Handler struct {
	usecase  *account.Usecase
	validate *validator.Validate
}

func NewHandler(usecase *account.Usecase, validate *validator.Validate) *Handler {
	return &Handler{
		usecase:  usecase,
		validate: validate,
	}
}

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middlewares.UserIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req AccountReq
	err := request.DecodeJSON(w, r, &req)
	if err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}

	account, err := h.usecase.CreateAccount(r.Context(), userID.String(), req.Currency)
	if err != nil {
		if errors.Is(err, domain.ErrAccountAlreadyExists) {
			response.Fail(w, http.StatusConflict, "", err.Error(), nil)
			return
		}
		response.Fail(w, http.StatusBadRequest, "", "Failed to create account", err.Error())
		return
	}

	response.JSON(w, http.StatusCreated, response.Response{
		Success: true,
		Message: "Account create successfully",
		Data:    account,
		Error:   nil,
	})
}
