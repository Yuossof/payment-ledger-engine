package account

type AccountReq struct {
	Currency string `json:"currency" validate:"required,min=1,max=50"`
}
