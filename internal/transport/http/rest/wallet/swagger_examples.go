//nolint:all
package wallettransport

import "time"

// ----- Входные данные -----
type _ChangeWalletRequest struct {
	WalletID      string `json:"wallet_id" example:"11111111-1111-1111-1111-111111111111"`
	OperationType string `json:"operation_type" example:"WITHDRAW"` // или DEPOSIT
	Amount        int    `json:"amount" example:"10"`
}

// ----- Успешные ответы -----
type _ChangeWalletResponse struct {
	Status        string                   `json:"status" example:"COMPLETED"`
	WalletID      string                   `json:"wallet_id" example:"11111111-1111-1111-1111-111111111111"`
	OperationInfo *_OperationInfoCompleted `json:"operation_info"`
}

type _ChangeWalletAcceptedResponse struct {
	Status   string `json:"status" example:"PENDING"`
	WalletID string `json:"wallet_id" example:"11111111-1111-1111-1111-111111111111"`
}

type _GetWalletResponse struct {
	WalletID string `json:"wallet_id" example:"11111111-1111-1111-1111-111111111111"`
	Balance  int    `json:"balance" example:"1000"`
}

// ----- Информация об операции -----
type _OperationInfoCompleted struct {
	OperationID   string    `json:"operation_id" example:"d7753ed4-8b26-4077-8803-148aaba2174e"`
	OperationType string    `json:"operation_type" example:"WITHDRAW"`
	Status        string    `json:"status" example:"COMPLETED"`
	Amount        int       `json:"amount" example:"10"`
	BalanceAfter  int       `json:"balance_after" example:"990"`
	CreatedAt     time.Time `json:"created_at" example:"2025-09-30T15:01:32.357903581+03:00"`
	CompletedAt   time.Time `json:"completed_at" example:"2025-09-30T12:01:32.36911Z"`
}

// ----- Ошибки -----
type _ErrorBadReqBody struct {
	Error   string `json:"error" example:"BAD_REQUEST"`
	Details string `json:"details" example:"code=400, message=bad request body"`
}

type _ErrorValidationErr struct {
	Error   string `json:"error" example:"VALIDATION_ERROR"`
	Details string `json:"details" example:"code=422, message=bad request body"`
}

type _ErrorBadId struct {
	Error   string `json:"error" example:"VALIDATION_ERROR"`
	Details string `json:"details" example:"code=422, message=bad id"`
}

type _ErrorNotFound struct {
	Error   string `json:"error" example:"NO_DATA"`
	Details string `json:"details" example:"no content found"`
}

type _ErrorInternal struct {
	Error   string `json:"error" example:"INTERNAL_ERROR"`
	Details string `json:"details" example:"Something went wrong. Pls try again later..."`
}
