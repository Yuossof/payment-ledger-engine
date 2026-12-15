package transfer

import (
	"errors"
	"net/http"

	"github.com/Yuossof/internal/api/http/request"
	"github.com/Yuossof/internal/api/http/response"
	"github.com/Yuossof/internal/api/usecase/transfer"
	"github.com/Yuossof/internal/domain"
	"github.com/Yuossof/internal/domain/entity"
)

type Handler struct {
	usecase *transfer.Usecase
}

func (h *Handler) CreateTransfer(w http.ResponseWriter, r *http.Request) {
	var req TransferReq
	if err := request.DecodeJSON(w, r, &req); err != nil {
		response.Fail(w, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	userId, ok := r.Context().Value("userID").(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	err := h.usecase.CreateTransfer(r.Context(), entity.Transfer{
		FromAccountID: userId,
		Amount:        req.Amount,
		ToAccountID:   req.ToAccountID,
	})

	if err != nil {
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
}

func (h *Handler) ListAccountTransfers(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value("userID").(string)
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

	transfers, err := h.usecase.ListAccountTransfers(r.Context(), userId)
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
