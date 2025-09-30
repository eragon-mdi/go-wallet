package domain

import "errors"

var (
	OperationAccepted = errors.New("operation accepted, can't start now")
	ErrCantDecrease   = &ErrWallet{message: "not enough money to decrease"}
	ErrNotFound       = &ErrWallet{message: "no content found"}
	ErrValidation     = errors.New("bad expertion")
	ErrTimeout        = errors.New("timeout connection")
)

type ErrWallet struct {
	message string
}

func (ew *ErrWallet) Error() string {
	return ew.message
}
