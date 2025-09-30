package domain

import "time"

type Wallet struct {
	Id         WalletID
	Balance    Money
	LastUpdate time.Time
}

type ChangeBalanceOper struct {
	WalletId      WalletID
	OperationType OperationType
	Amount        Money
}
