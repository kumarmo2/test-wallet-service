package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/kumarmo2/test-wallet-service/backend/src/internal/db"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/httpapi"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/wallet"
)

const listenAddr = "127.0.0.1:18080"

func main() {
	dbDir := flag.String("db-dir", "", "directory for the wallet database")
	migrate := flag.Bool("db-migrate", false, "apply the database schema and exit")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), `Usage:
  wallet run --db-dir <directory>
  wallet --db-dir <directory> --db-migrate
  wallet -h | --help

Commands:
  run                   Start the HTTP service on %s

Options:
  --db-dir <directory>  Directory for the wallet database
  --db-migrate          Apply the database schema and exit
  -h, --help            Show this usage message
`, listenAddr)
	}
	args := os.Args[1:]
	run := len(args) > 0 && args[0] == "run"
	if run {
		args = args[1:]
	}
	flag.CommandLine.Parse(args)
	if flag.NArg() > 0 {
		log.Fatalf("unexpected argument: %q", flag.Arg(0))
	}

	if run {
		runService(*dbDir, *migrate)
		return
	}
	if !*migrate {
		flag.Usage()
		return
	}
	if *dbDir == "" {
		log.Fatal("--db-dir is required with --db-migrate")
	}
	if err := db.Migrate(context.Background(), *dbDir); err != nil {
		log.Fatal(err)
	}
}

func runService(dbDir string, migrate bool) {
	if migrate {
		log.Fatal("--db-migrate cannot be used with run")
	}
	if dbDir == "" {
		fmt.Fprintln(os.Stderr, "--db-dir is required with run")
		os.Exit(1)
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := serve(dbDir, logger); err != nil {
		logger.Error("HTTP service stopped", "error", err)
		os.Exit(1)
	}
}

func serve(dbDir string, logger *slog.Logger) error {
	store, err := db.Open(context.Background(), dbDir)
	if errors.Is(err, db.ErrNotInitialized) {
		return fmt.Errorf("%w; run make migrate with the same database directory first", err)
	}
	if err != nil {
		return err
	}
	defer store.Close()

	service := wallet.NewService(store)
	handlers := httpapi.NewWalletHandlers(service, logger)
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/accounts", handlers.CreateAccount)
	mux.HandleFunc("GET /api/accounts", handlers.ListAccounts)
	mux.HandleFunc("POST /api/accounts/{accountId}/deposits", handlers.Deposit)
	mux.HandleFunc("GET /api/accounts/{accountId}/balance", handlers.GetBalance)
	mux.HandleFunc("POST /api/transfers", handlers.Transfer)

	server := &http.Server{
		Addr:              listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	logger.Info("starting HTTP service", "addr", server.Addr)
	return server.ListenAndServe()
}
