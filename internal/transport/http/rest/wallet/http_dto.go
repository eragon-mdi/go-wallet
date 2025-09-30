package wallettransport

import (
	"time"

	"github.com/eragon-mdi/wallet/internal/domain"
)

type ChangeWalletRequest struct {
	WalletId      string `json:"walletId" validate:"required,uuid"`
	OperationType string `json:"operationType" validate:"required,oneof=DEPOSIT WITHDRAW"`
	Amount        int    `json:"amount" validate:"required,gt=0"`
}

// oneof=DEPOSIT WITHDRAW" - гаранит валидации
func (cwr ChangeWalletRequest) ToDomain() domain.ChangeBalanceOper {
	var opType domain.OperationType
	switch cwr.OperationType {
	case "DEPOSIT":
		opType = domain.OperationType_Increase
	case "WITHDRAW":
		opType = domain.OperationType_Decrease
	}

	return domain.ChangeBalanceOper{
		WalletId:      domain.WalletIdFromString(cwr.WalletId),
		OperationType: opType,
		Amount:        domain.MoneyFromInt(cwr.Amount),
	}
}

type ChangeWalletResponse struct {
	Status        string         `json:"status"`
	WalletId      string         `json:"wallet_id"`
	OperationInfo *OperationInfo `json:"operation_info,omitempty"`
}

func changeWalletResponse(op domain.Operation, withOpInfo *OperationInfo) *ChangeWalletResponse {
	return &ChangeWalletResponse{
		Status:        op.StatusF.String(),
		WalletId:      op.WalletIdF.String(),
		OperationInfo: withOpInfo,
	}
}

type OperationInfo struct {
	OperationId   string     `json:"operation_id"`
	OperationType string     `json:"operation_type"`
	Status        string     `json:"status"`
	Amount        int        `json:"amount"`
	BalanceAfterF int        `json:"balance_after"`
	CreatedAt     time.Time  `json:"created_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
}

func operationInfo(op domain.Operation) *OperationInfo {
	opReq := &OperationInfo{
		OperationId:   op.IdF.String(),
		OperationType: op.TypeF.String(),
		Amount:        op.AmountF.Int(),
		BalanceAfterF: op.BalanceAfterF.Int(),
		CreatedAt:     op.CreatedAtF,
		Status:        op.StatusF.String(),
		CompletedAt:   nil,
	}

	if op.IsCompleted() {
		opReq.CompletedAt = &op.CompletedAtF
	}

	return opReq
}

type GetWalletResponse struct {
	WalletId string `json:"wallet_id"`
	Balance  int    `json:"balance"`
}

func getWalletResponse(wb domain.Wallet) *GetWalletResponse {
	wbRes := &GetWalletResponse{
		WalletId: wb.Id.String(),
		Balance:  wb.Balance.Int(),
	}

	return wbRes
}
