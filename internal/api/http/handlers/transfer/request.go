package transfer

type TransferReq struct {
	FromAccountID string `json:"from_account_id" validate:"required"`
	ToAccountID   string `json:"to_account_id" validate:"required"`
	Amount        int    `json:"amount" validate:"required,min=1"`
}
