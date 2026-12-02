# Wallet service

> [!TIP]
> 🚀 **[Try the live Wallet demo →](https://wallet.kumarmo2.dev/)**

## Prerequisites (once per machine)

Install Git, Make, Go 1.22 or newer, a C compiler such as GCC, and Node.js with
npm (Node 20.19+ on the 20.x line, or Node 22.12+).

### Debian 13

```sh
sudo apt update
sudo apt install git build-essential golang-go nodejs npm
```

### Arch Linux and Arch-based distributions

```sh
sudo pacman -Syu --needed git base-devel go nodejs npm
```

Check your installed versions with `go version`, `node --version`, and
`npm --version` before continuing.

### Windows and macOS

Ask your own Agent 😀

## Run locally

> [!NOTE]
> Local setup was tested on **Arch Linux only**.

1. **Clone the repository (first time only).**

   ```sh
   git clone https://github.com/kumarmo2/test-wallet-service.git
   cd test-wallet-service
   ```

2. **Initialize SQLite (first time for each database directory).** From the
   repository root, run:

   ```sh
   make migrate
   ```

   This creates `backend/data/wallet.sqlite3` if needed. It's safe to rerun and
   won't erase existing data. If you use `DB_DIR=/path/to/data`, pass that same
   value to both `make migrate` and `make run`.

3. **Start the backend (each session).** Leave this terminal running. The API
   listens on `127.0.0.1:18080`.

   ```sh
   make run
   ```

4. **Start the frontend (each session).** Open a second terminal, change into
   the same repository root, and run:

   ```sh
   make run-frontend
   ```

   Make installs frontend dependencies on first run and when the dependency
   files change. No separate `npm install` is needed.

5. **Open the app.** Visit the URL Vite prints (usually
   `http://localhost:5173`). Vite forwards `/api` requests to the backend. Press
   `Ctrl+C` in each terminal when you're done.

### Try the API directly (optional)

With the backend running, create an account from another terminal:

```sh
curl -i -X PUT http://127.0.0.1:18080/api/accounts \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice Smith"}'
```

For deployment, see [deployment.md](deployment.md).
