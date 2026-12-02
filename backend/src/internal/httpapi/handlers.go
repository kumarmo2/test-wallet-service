package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/kumarmo2/test-wallet-service/backend/src/internal/dto"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/wallet"
)

type AccountCreator interface {
	CreateAccount(ctx context.Context, name string) (string, error)
}

type WalletHandlers struct {
	wallet AccountCreator
	logger *slog.Logger
}

func NewWalletHandlers(wallet AccountCreator, logger *slog.Logger) *WalletHandlers {
	return &WalletHandlers{wallet: wallet, logger: logger}
}

func (h *WalletHandlers) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var request dto.CreateAccountRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "Expected a JSON object with a string name.")
		return
	}

	name := strings.TrimSpace(request.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "A non-blank name is required.")
		return
	}

	id, err := h.wallet.CreateAccount(r.Context(), name)
	switch {
	case errors.Is(err, wallet.ErrAccountNameTaken):
		writeError(w, http.StatusConflict, "An account with that name already exists.")
	case errors.Is(err, wallet.ErrAccountLimitReached):
		writeError(w, http.StatusConflict, fmt.Sprintf("This wallet service allows at most %d accounts.", wallet.MaxAccounts))
	case err != nil:
		h.logger.ErrorContext(r.Context(), "create account failed", "error", err)
		writeError(w, http.StatusInternalServerError, "Could not create the account.")
	default:
		writeJSON(w, http.StatusCreated, dto.Result[dto.CreateAccountResponse, string]{
			OK: &dto.CreateAccountResponse{AccountID: id},
		})
	}
}
