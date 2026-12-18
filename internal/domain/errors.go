package domain

import "errors"

var ErrUsernameAlreadyExists = errors.New("username already exists")

var ErrInsufficientBalance = errors.New("account balance is insufficient.")

var ErrAccountNotFound = errors.New("account not found")

var ErrAccountAlreadyExists = errors.New("an account with this currency already exists")

var (
	ErrInvalidUUID = errors.New("invalid UUID")
	ErrInternal    = errors.New("internal server error")
)
