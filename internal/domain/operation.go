package domain

import "time"

type Operation struct {
	IdF           OperationID
	StatusF       OperationStatus
	WalletIdF     WalletID
	CreatedAtF    time.Time
	CompletedAtF  time.Time
	TypeF         OperationType
	AmountF       Money
	BalanceAfterF Money
}

func (o Operation) IsCompleted() bool {
	return o.StatusF.isComlepted()
}

func (o Operation) IsFailed() bool {
	return o.StatusF.isFailed()
}

func (o *Operation) Complete(tt time.Time, balance Money) {
	o.CompletedAtF = tt
	o.BalanceAfterF = balance
	o.StatusF.comlepted()
}

func (o *Operation) Failed(tt time.Time) {
	o.CompletedAtF = tt
	o.StatusF.failed()
}

type operationBuilder interface {
	Build() Operation
	FromWallet(co ChangeBalanceOper) operationBuilder
	Id(string) operationBuilder
	CreatedAt(time.Time) operationBuilder
}

func BuildOperation() operationBuilder {
	return &Operation{
		StatusF: OperationStatusType_Pending,
	}
}

func (ob *Operation) Build() Operation {
	return *ob
}

func (ob *Operation) FromWallet(co ChangeBalanceOper) operationBuilder {
	ob.WalletIdF = co.WalletId
	ob.TypeF = co.OperationType
	ob.AmountF = co.Amount
	return ob
}

func (ob *Operation) Id(id string) operationBuilder {
	ob.IdF.fromString(id)
	return ob
}

func (ob *Operation) CreatedAt(tt time.Time) operationBuilder {
	ob.CreatedAtF = tt
	return ob
}
