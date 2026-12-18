package transfer

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Yuossof/internal/api/http/middlewares"
	"github.com/Yuossof/internal/api/http/request"
	"github.com/Yuossof/internal/api/http/response"
	"github.com/Yuossof/internal/api/usecase/transfer"
	"github.com/Yuossof/internal/domain"
	"github.com/Yuossof/internal/domain/entity"
	"github.com/google/uuid"
)

type Handler struct {
	usecase *transfer.Usecase
}

func NewHandler(usecase *transfer.Usecase) *Handler {
	return &Handler{
		usecase: usecase,
	}
}

func (h *Handler) CreateTransfer(w http.ResponseWriter, r *http.Request) {
	var req TransferReq
	if err := request.DecodeJSON(w, r, &req); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	fromAccountID, err := uuid.Parse(req.FromAccountID)
	if err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid_request", "from_account_id must be a UUID", nil)
		return
	}
	toAccountID, err := uuid.Parse(req.ToAccountID)
	if err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid_request", "to_account_id must be a UUID", nil)
		return
	}
	if req.Amount <= 0 {
		response.Fail(w, http.StatusBadRequest, "invalid_request", "amount must be greater than zero", nil)
		return
	}
	if fromAccountID == toAccountID {
		response.Fail(w, http.StatusBadRequest, "invalid_request", "source and destination accounts must differ", nil)
		return
	}
	// userID, ok := r.Context().Value(middlewares.UserIDKey).(uuid.UUID)
	// if !ok {
	// 	http.Error(w, "Unauthorized", http.StatusUnauthorized)
	// 	return
	// }

	err = h.usecase.CreateTransfer(r.Context(), entity.Transfer{
		FromAccountID: req.FromAccountID,
		Amount:        req.Amount,
		ToAccountID:   req.ToAccountID,
	})

	if err != nil {
		slog.ErrorContext(r.Context(), "create transfer failed", "error", err)
		switch {
		case errors.Is(err, domain.ErrInsufficientBalance):
			response.Fail(w, http.StatusUnprocessableEntity, "insufficient_balance", err.Error(), nil)
		case errors.Is(err, domain.ErrAccountNotFound):
			response.Fail(w, http.StatusNotFound, "account_not_found", err.Error(), nil)
		default:
			response.Fail(w, http.StatusInternalServerError, "internal_error", "something went wrong", nil)
		}
		return
	}

	response.JSON(w, http.StatusAccepted, "transfer successed")
}

func (h *Handler) ListAccountTransfers(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middlewares.UserIDKey).(uuid.UUID)
	if !ok {
		response.Fail(
			w,
			http.StatusUnauthorized,
			"UNAUTHORIZED",
			"Unauthorized",
			nil,
		)
		return
	}

	transfers, err := h.usecase.ListAccountTransfers(r.Context(), userID.String())
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidUUID):
			response.Fail(
				w,
				http.StatusBadRequest,
				"INVALID_USER_ID",
				"Invalid user ID",
				nil,
			)

		default:
			response.Fail(
				w,
				http.StatusInternalServerError,
				"INTERNAL_SERVER_ERROR",
				"Something went wrong",
				nil,
			)
		}
		return
	}

	response.Success(
		w,
		http.StatusOK,
		"Transfers retrieved successfully",
		transfers,
	)
}
