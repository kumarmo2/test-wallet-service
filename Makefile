WALLET_BIN ?= wallet

.PHONY: build
build:
	cd backend && CGO_ENABLED=1 go build -o "$(WALLET_BIN)" ./src/cmd
