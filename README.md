# Wallet service

## Build requirements

- Go 1.22 or newer.
- A C compiler such as GCC and `CGO_ENABLED=1` for the `mattn/go-sqlite3` driver.

The default build compiles the driver's bundled SQLite source. You don't need the
`sqlite3` command or a system SQLite library. If you opt into the `libsqlite3`
build tag, you need the system SQLite development library and headers instead.

## Run the backend

From the repository root:

```sh
make migrate
make run
```

Migration creates `backend/data/wallet.sqlite3` and is safe to rerun. To use a
different directory, set `DB_DIR=/path/to/data` on both commands.

Create an account from another terminal:

```sh
curl -i -X PUT http://127.0.0.1:18080/api/accounts \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice Smith"}'
```
