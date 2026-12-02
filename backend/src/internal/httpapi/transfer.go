package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/dto"
	"github.com/kumarmo2/test-wallet-service/backend/src/internal/wallet"
)

func (h *WalletHandlers) Transfer(w http.ResponseWriter, r *http.Request) {
	var request dto.TransferRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "Expected a JSON object with sender, recipient, and amount in rupees.")
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, http.StatusBadRequest, "Expected exactly one JSON object.")
		return
	}

	fromID, err := uuid.Parse(request.FromAccountID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Sender account ID must be a valid UUID.")
		return
	}
	toID, err := uuid.Parse(request.ToAccountID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Recipient account ID must be a valid UUID.")
		return
	}
	if fromID == toID {
		writeError(w, http.StatusBadRequest, "Sender and recipient must be different accounts.")
		return
	}

	amountPaise, valid := parseRupees(request.Amount)
	if !valid {
		writeError(w, http.StatusBadRequest, "Amount must be a positive number in rupees, within range and with at most two decimal places.")
		return
	}

	err = h.wallet.Transfer(r.Context(), fromID.String(), toID.String(), amountPaise)
	switch {
	case errors.Is(err, wallet.ErrAccountNotFound):
		writeError(w, http.StatusNotFound, "Sender or recipient account not found.")
	case errors.Is(err, wallet.ErrInsufficientFunds):
		writeError(w, http.StatusConflict, "The sender has insufficient funds.")
	case errors.Is(err, wallet.ErrBalanceOverflow):
		writeError(w, http.StatusConflict, "This transfer would exceed the recipient's maximum balance.")
	case err != nil:
		h.logger.ErrorContext(r.Context(), "transfer failed", "error", err)
		writeError(w, http.StatusInternalServerError, "Could not complete the transfer.")
	default:
		message := "Transfer successful."
		writeJSON(w, http.StatusOK, dto.Result[string, string]{OK: &message})
	}
}
