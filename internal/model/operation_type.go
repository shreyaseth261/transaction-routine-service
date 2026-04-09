package model

type OperationType struct {
	ID          int64  `json:"operation_type_id"`
	Description string `json:"description"`
}

const (
	OperationNormalPurchase           int64 = 1
	OperationPurchaseWithInstallments int64 = 2
	OperationWithdrawal               int64 = 3
	OperationCreditVoucher            int64 = 4
)
