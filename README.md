# Wallet service

## Build requirements

- Go 1.22 or newer.
- A C compiler such as GCC and `CGO_ENABLED=1` for the `mattn/go-sqlite3` driver.

The default build compiles the driver's bundled SQLite source. You don't need the
`sqlite3` command or a system SQLite library. If you opt into the `libsqlite3`
build tag, you need the system SQLite development library and headers instead.

## Initialize the database

From the repository root:

```sh
cd backend && CGO_ENABLED=1 go run ./src/cmd --db-dir ./data --db-migrate
```

This creates `backend/data/wallet.sqlite3` and applies the schema. It is safe to
rerun. Running the app with no arguments prints usage. The `run` command is
reserved for starting the HTTP service and panics until the service is implemented.
