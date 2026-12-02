package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/kumarmo2/test-wallet-service/backend/src/internal/dto"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, dto.Result[struct{}, string]{Err: &message})
}

func writeBalance(w http.ResponseWriter, balancePaise int64) {
	writeJSON(w, http.StatusOK, dto.Result[dto.BalanceResponse, string]{
		OK: &dto.BalanceResponse{Balance: balanceInRupees(balancePaise)},
	})
}
