package service

import (
	"context"
	"strings"

	"github.com/shreyaseth/transaction-routine/internal/apperrors"
	"github.com/shreyaseth/transaction-routine/internal/model"
)

type AccountRepository interface {
	Create(context.Context, model.Account) (model.Account, error)
	GetByID(context.Context, int64) (model.Account, error)
	Exists(context.Context, int64) (bool, error)
}

type AccountService struct {
	repo AccountRepository
}

// AccountService owns account-specific business validation before delegating persistence.
func NewAccountService(repo AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) Create(ctx context.Context, request model.CreateAccountRequest) (model.Account, error) {
	if strings.TrimSpace(request.DocumentNumber) == "" {
		return model.Account{}, apperrors.ErrDocumentRequired
	}

	account := model.Account{
		DocumentNumber: request.DocumentNumber,
	}

	return s.repo.Create(ctx, account)
}

func (s *AccountService) GetByID(ctx context.Context, accountID int64) (model.Account, error) {
	return s.repo.GetByID(ctx, accountID)
}
