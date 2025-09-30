package domain

type OperationStatus string

const (
	OperationStatusType_Pending   = "PENDING"
	OperationStatusType_Completed = "COMPLETED"
	OperationStatusType_Failed    = "FAILED"
)

func (os OperationStatus) String() string {
	return string(os)
}

func (os *OperationStatus) comlepted() {
	*os = OperationStatusType_Completed
}

func (os *OperationStatus) failed() {
	*os = OperationStatusType_Failed
}

func (os *OperationStatus) isFailed() bool {
	return *os == OperationStatusType_Failed
}

func (os *OperationStatus) isComlepted() bool {
	return *os == OperationStatusType_Completed
}
