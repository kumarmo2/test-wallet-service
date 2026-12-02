package db

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"

	"github.com/jmoiron/sqlx"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/models"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/wallet"
	_ "github.com/mattn/go-sqlite3"
)

// This small take-home app embeds the schema so migrations don't need a
// separate SQL file at runtime.
//
//go:embed schema.sql
var schema string

var ErrNotInitialized = errors.New("wallet database is not initialized")

type Store struct {
	conn *sqlx.DB
}

// Open opens an existing wallet database without creating or migrating it.
func Open(ctx context.Context, dir string) (*Store, error) {
	path, err := databasePath(dir)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrNotInitialized, path)
	} else if err != nil {
		return nil, fmt.Errorf("check wallet database: %w", err)
	}

	conn, err := open(path, "rw")
	if err != nil {
		return nil, fmt.Errorf("open wallet database: %w", err)
	}

	var initialized bool
	const checkSchema = `SELECT EXISTS (
		SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = 'accounts'
	)`
	if err := conn.GetContext(ctx, &initialized, checkSchema); err != nil {
		conn.Close()
		return nil, fmt.Errorf("check wallet schema: %w", err)
	}
	if !initialized {
		conn.Close()
		return nil, fmt.Errorf("%w: %s", ErrNotInitialized, path)
	}
	return &Store{conn: conn}, nil
}

func (s *Store) Close() error {
	return s.conn.Close()
}

func (s *Store) InsertAccount(ctx context.Context, account models.Account) error {
	// Keep the capacity check in the write so concurrent requests can't exceed the limit.
	const insert = `INSERT INTO accounts (id, name, name_key)
		SELECT ?, ?, ?
		WHERE (SELECT COUNT(*) FROM accounts) < ?
		ON CONFLICT(name_key) DO NOTHING`
	result, err := s.conn.ExecContext(ctx, insert, account.ID, account.Name, account.NameKey, wallet.MaxAccounts)
	if err != nil {
		return fmt.Errorf("insert account: %w", err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get account insert result: %w", err)
	}
	if inserted > 0 {
		return nil
	}

	var nameTaken bool
	const checkName = `SELECT EXISTS (SELECT 1 FROM accounts WHERE name_key = ?)`
	if err := s.conn.GetContext(ctx, &nameTaken, checkName, account.NameKey); err != nil {
		return fmt.Errorf("check why account insert was refused: %w", err)
	}
	if nameTaken {
		return wallet.ErrAccountNameTaken
	}
	return wallet.ErrAccountLimitReached
}

func (s *Store) ListAccounts(ctx context.Context) ([]models.AccountSummary, error) {
	const query = `SELECT id, name FROM accounts ORDER BY name_key`
	var accounts []models.AccountSummary
	if err := s.conn.SelectContext(ctx, &accounts, query); err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	return accounts, nil
}

func (s *Store) Deposit(ctx context.Context, accountID string, amount int64) (int64, error) {
	const update = `UPDATE accounts SET balance = balance + ?
		WHERE id = ? AND balance <= ?
		RETURNING balance`
	var balance int64
	err := s.conn.GetContext(ctx, &balance, update, amount, accountID, math.MaxInt64-amount)
	if err == nil {
		return balance, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("deposit: %w", err)
	}

	var exists bool
	const checkAccount = `SELECT EXISTS (SELECT 1 FROM accounts WHERE id = ?)`
	if err := s.conn.GetContext(ctx, &exists, checkAccount, accountID); err != nil {
		return 0, fmt.Errorf("check deposit account: %w", err)
	}
	if !exists {
		return 0, wallet.ErrAccountNotFound
	}
	return 0, wallet.ErrBalanceOverflow
}

func (s *Store) GetBalance(ctx context.Context, accountID string) (int64, error) {
	const query = `SELECT balance FROM accounts WHERE id = ?`
	var balance int64
	if err := s.conn.GetContext(ctx, &balance, query, accountID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, wallet.ErrAccountNotFound
		}
		return 0, fmt.Errorf("get balance: %w", err)
	}
	return balance, nil
}

// Migrate creates the wallet database if needed and applies the schema.
func Migrate(ctx context.Context, dir string) error {
	path, err := databasePath(dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create database directory: %w", err)
	}

	conn, err := open(path, "rwc")
	if err != nil {
		return fmt.Errorf("open wallet database: %w", err)
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("apply schema to %s: %w", path, err)
	}
	return nil
}

func databasePath(dir string) (string, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve database directory: %w", err)
	}
	return filepath.Join(absDir, "wallet.sqlite3"), nil
}

func open(path, mode string) (*sqlx.DB, error) {
	params := url.Values{"mode": {mode}}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: params.Encode()}
	return sqlx.Open("sqlite3", dsn.String())
}
