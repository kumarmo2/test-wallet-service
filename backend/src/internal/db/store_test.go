package db

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/kumarmo2/test-wallet-service/backend/src/internal/wallet"
)

func TestTransfer(t *testing.T) {
	for _, tt := range []struct {
		name             string
		from, to, amount int64
		wantFrom, wantTo int64
		wantErr          error
	}{
		{"success", 50_050, 2_000, 12_550, 37_500, 14_550, nil},
		{"insufficient funds", 500, 200, 501, 500, 200, wallet.ErrInsufficientFunds},
		{"recipient overflow rolls back debit", 500, math.MaxInt64, 100, 500, math.MaxInt64, wallet.ErrBalanceOverflow},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			dir := t.TempDir()
			if err := Migrate(ctx, dir); err != nil {
				t.Fatal(err)
			}
			store, err := Open(ctx, dir)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = store.Close() })
			service := wallet.NewService(store)
			createFunded := func(name string, amount int64) string {
				t.Helper()
				id, err := service.CreateAccount(ctx, name)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := service.Deposit(ctx, id, amount); err != nil {
					t.Fatal(err)
				}
				return id
			}
			fromID := createFunded("Sender", tt.from)
			toID := createFunded("Recipient", tt.to)

			if err := service.Transfer(ctx, fromID, toID, tt.amount); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Transfer() error = %v, want %v", err, tt.wantErr)
			}
			checkBalance := func(name, id string, want int64) {
				t.Helper()
				balance, err := service.GetBalance(ctx, id)
				if err != nil || balance != want {
					t.Errorf("%s balance = %d, error = %v; want %d with no error", name, balance, err, want)
				}
			}
			checkBalance("sender", fromID, tt.wantFrom)
			checkBalance("recipient", toID, tt.wantTo)
		})
	}
}
