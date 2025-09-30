package domain

type WalletID string

func WalletIdFromString(id string) WalletID {
	return WalletID(id)
}

func (oId WalletID) String() string {
	return string(oId)
}

type OperationID string

func (oId OperationID) String() string {
	return string(oId)
}

func (oId *OperationID) fromString(s string) {
	*oId = OperationID(s)
}
