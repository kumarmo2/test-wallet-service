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
)

type Store interface {
	InsertAccount(ctx context.Context, account models.Account) error
	ListAccounts(ctx context.Context) ([]models.AccountSummary, error)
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
