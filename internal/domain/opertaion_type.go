package domain

type OperationType string

const (
	OperationType_Increase = "DEPOSIT"
	OperationType_Decrease = "WITHDRAW"
)

func (ot OperationType) String() string {
	return string(ot)
}

func OperationTypeFromString(ot string) OperationType {
	return OperationType(ot)
}

func (ot OperationType) IsIncrease() bool {
	return ot == OperationType_Increase
}
