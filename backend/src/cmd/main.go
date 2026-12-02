package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/kumarmo2/test-wallet-service/backend/src/internal/db"
)

func main() {
	dbDir := flag.String("db-dir", "", "directory for the wallet database")
	migrate := flag.Bool("db-migrate", false, "apply the database schema and exit")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), `Usage:
  wallet run --db-dir <directory>
  wallet --db-dir <directory> --db-migrate
  wallet -h | --help

Commands:
  run                   Start the HTTP service (not implemented yet)

Options:
  --db-dir <directory>  Directory for the wallet database
  --db-migrate          Apply the database schema and exit
  -h, --help            Show this usage message`)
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
	panic("HTTP service not implemented yet")
}
