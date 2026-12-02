WALLET_BIN ?= wallet
DB_DIR ?= ./data

.SILENT:
.PHONY: build run migrate run-frontend
build:
	cd backend && CGO_ENABLED=1 go build -o "$(WALLET_BIN)" ./src/cmd

define run_wallet
cd backend && bin="$(WALLET_BIN)" && \
	case "$$bin" in /*) ;; *) bin="./$$bin" ;; esac && \
	exec "$$bin" $(1) --db-dir "$(DB_DIR)"
endef

run: build
	$(call run_wallet,run)

migrate: build
	$(call run_wallet,--db-migrate)
	printf '%s\n' 'Database migration complete.'

frontend/node_modules/.wallet-deps-installed: frontend/package.json frontend/package-lock.json
	cd frontend && npm ci --include=dev
	touch "$@"

run-frontend: frontend/node_modules/.wallet-deps-installed
	cd frontend && npm run --silent dev
