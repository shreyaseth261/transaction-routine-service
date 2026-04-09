package strategy

import (
	"math"

	"github.com/shreyaseth/transaction-routine/internal/apperrors"
	"github.com/shreyaseth/transaction-routine/internal/model"
)

// AmountNormalizer is the strategy entrypoint used by the service layer.
// It chooses the correct sign-normalization strategy for each operation type.
type AmountNormalizer interface {
	Normalize(operationTypeID int64, amount float64) (float64, error)
}

// AmountSignStrategy represents one concrete rule for transforming an amount.
type AmountSignStrategy interface {
	Normalize(amount float64) float64
}

type NegativeAmountStrategy struct{}

func (NegativeAmountStrategy) Normalize(amount float64) float64 {
	return -amount
}

type PositiveAmountStrategy struct{}

func (PositiveAmountStrategy) Normalize(amount float64) float64 {
	return amount
}

type DefaultAmountNormalizer struct {
	strategies map[int64]AmountSignStrategy
}

// NewDefaultAmountNormalizer acts as a small strategy registry:
// purchase-like operations use the negative strategy, while credit voucher uses the positive strategy.
func NewDefaultAmountNormalizer() DefaultAmountNormalizer {
	return DefaultAmountNormalizer{
		strategies: map[int64]AmountSignStrategy{
			model.OperationNormalPurchase:           NegativeAmountStrategy{},
			model.OperationPurchaseWithInstallments: NegativeAmountStrategy{},
			model.OperationWithdrawal:               NegativeAmountStrategy{},
			model.OperationCreditVoucher:            PositiveAmountStrategy{},
		},
	}
}

func (n DefaultAmountNormalizer) Normalize(operationTypeID int64, amount float64) (float64, error) {
	// Unknown operation types are rejected here even if they slip past earlier validation.
	strategy, ok := n.strategies[operationTypeID]
	if !ok {
		return 0, apperrors.ErrOperationTypeInvalid
	}

	return strategy.Normalize(math.Abs(amount)), nil
}
