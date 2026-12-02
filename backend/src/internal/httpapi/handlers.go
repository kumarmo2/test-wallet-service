package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/dto"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/models"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/wallet"
)

type AccountService interface {
	CreateAccount(ctx context.Context, name string) (string, error)
	ListAccounts(ctx context.Context) ([]models.AccountSummary, error)
	Deposit(ctx context.Context, accountID string, amount int64) (int64, error)
	GetBalance(ctx context.Context, accountID string) (int64, error)
	Transfer(ctx context.Context, fromID, toID string, amountPaise int64) error
}

type WalletHandlers struct {
	wallet AccountService
	logger *slog.Logger
}

func NewWalletHandlers(wallet AccountService, logger *slog.Logger) *WalletHandlers {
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

func (h *WalletHandlers) ListAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.wallet.ListAccounts(r.Context())
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list accounts failed", "error", err)
		writeError(w, http.StatusInternalServerError, "Could not load accounts.")
		return
	}

	summaries := make([]dto.AccountSummary, len(accounts))
	for i, account := range accounts {
		summaries[i] = dto.AccountSummary{AccountID: account.ID, Name: account.Name}
	}
	writeJSON(w, http.StatusOK, dto.Result[[]dto.AccountSummary, string]{OK: &summaries})
}

func (h *WalletHandlers) Deposit(w http.ResponseWriter, r *http.Request) {
	accountID, err := uuid.Parse(r.PathValue("accountId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "Account ID must be a valid UUID.")
		return
	}

	var request dto.DepositRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "Expected a JSON object with an amount in rupees.")
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, http.StatusBadRequest, "Expected exactly one JSON object.")
		return
	}
	amountPaise, valid := parseRupees(request.Amount)
	if !valid {
		writeError(w, http.StatusBadRequest, "Amount must be a positive number in rupees, within range and with at most two decimal places.")
		return
	}

	balancePaise, err := h.wallet.Deposit(r.Context(), accountID.String(), amountPaise)
	switch {
	case errors.Is(err, wallet.ErrAccountNotFound):
		writeError(w, http.StatusNotFound, "Account not found.")
	case errors.Is(err, wallet.ErrBalanceOverflow):
		writeError(w, http.StatusConflict, "This deposit would exceed the maximum balance.")
	case err != nil:
		h.logger.ErrorContext(r.Context(), "deposit failed", "error", err)
		writeError(w, http.StatusInternalServerError, "Could not complete the deposit.")
	default:
		writeBalance(w, balancePaise)
	}
}

func (h *WalletHandlers) GetBalance(w http.ResponseWriter, r *http.Request) {
	accountID, err := uuid.Parse(r.PathValue("accountId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "Account ID must be a valid UUID.")
		return
	}

	balancePaise, err := h.wallet.GetBalance(r.Context(), accountID.String())
	switch {
	case errors.Is(err, wallet.ErrAccountNotFound):
		writeError(w, http.StatusNotFound, "Account not found.")
	case err != nil:
		h.logger.ErrorContext(r.Context(), "get balance failed", "error", err)
		writeError(w, http.StatusInternalServerError, "Could not load the balance.")
	default:
		writeBalance(w, balancePaise)
	}
}
