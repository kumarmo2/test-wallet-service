package wallet

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/models"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

const MaxAccounts = 10

var (
	ErrAccountNameTaken    = errors.New("an account with that name already exists")
	ErrAccountLimitReached = errors.New("account limit reached")
	ErrAccountNotFound     = errors.New("account not found")
	ErrBalanceOverflow     = errors.New("balance limit exceeded")
	ErrInvalidAmount       = errors.New("amount must be positive")
	ErrInsufficientFunds   = errors.New("insufficient funds")
	ErrSameAccount         = errors.New("sender and recipient must be different accounts")
)

type Store interface {
	InsertAccount(ctx context.Context, account models.Account) error
	ListAccounts(ctx context.Context) ([]models.AccountSummary, error)
	Deposit(ctx context.Context, accountID string, amount int64) (int64, error)
	GetBalance(ctx context.Context, accountID string) (int64, error)
	Transfer(ctx context.Context, fromID, toID string, amountPaise int64) error
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) CreateAccount(ctx context.Context, name string) (string, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return "", fmt.Errorf("generate account ID: %w", err)
	}
	account := models.Account{
		ID:      id.String(),
		Name:    name,
		NameKey: norm.NFC.String(cases.Fold().String(norm.NFC.String(name))),
	}
	if err := s.store.InsertAccount(ctx, account); err != nil {
		return "", err
	}
	return account.ID, nil
}

func (s *Service) ListAccounts(ctx context.Context) ([]models.AccountSummary, error) {
	return s.store.ListAccounts(ctx)
}

func (s *Service) Deposit(ctx context.Context, accountID string, amount int64) (int64, error) {
	if amount <= 0 {
		return 0, ErrInvalidAmount
	}
	return s.store.Deposit(ctx, accountID, amount)
}

func (s *Service) GetBalance(ctx context.Context, accountID string) (int64, error) {
	return s.store.GetBalance(ctx, accountID)
}

func (s *Service) Transfer(ctx context.Context, fromID, toID string, amountPaise int64) error {
	if amountPaise <= 0 {
		return ErrInvalidAmount
	}
	if fromID == toID {
		return ErrSameAccount
	}
	return s.store.Transfer(ctx, fromID, toID, amountPaise)
}
