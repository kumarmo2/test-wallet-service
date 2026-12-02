package db

import (
	"context"
	"fmt"
	"math"

	"github.com/jmoiron/sqlx"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/wallet"
)

func (s *Store) Transfer(ctx context.Context, fromID, toID string, amountPaise int64) error {
	tx, err := s.conn.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transfer: %w", err)
	}
	defer tx.Rollback()

	// Start with a guarded write, not a read that could become stale.
	const debit = `UPDATE accounts SET balance = balance - ?
		WHERE id = ? AND balance >= ?`
	if err := updateTransferBalance(ctx, tx, debit, fromID, amountPaise, amountPaise, wallet.ErrInsufficientFunds); err != nil {
		return fmt.Errorf("debit sender: %w", err)
	}

	const credit = `UPDATE accounts SET balance = balance + ?
		WHERE id = ? AND balance <= ?`
	if err := updateTransferBalance(ctx, tx, credit, toID, amountPaise, math.MaxInt64-amountPaise, wallet.ErrBalanceOverflow); err != nil {
		return fmt.Errorf("credit recipient: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transfer: %w", err)
	}
	return nil
}

func updateTransferBalance(ctx context.Context, tx *sqlx.Tx, query, accountID string, amountPaise, limit int64, refused error) error {
	result, err := tx.ExecContext(ctx, query, amountPaise, accountID, limit)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows > 0 {
		return nil
	}

	var exists bool
	const checkAccount = `SELECT EXISTS (SELECT 1 FROM accounts WHERE id = ?)`
	if err := tx.GetContext(ctx, &exists, checkAccount, accountID); err != nil {
		return err
	}
	if !exists {
		return wallet.ErrAccountNotFound
	}
	return refused
}
