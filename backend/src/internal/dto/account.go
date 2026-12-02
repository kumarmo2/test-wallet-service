package dto

import "encoding/json"

type CreateAccountRequest struct {
	Name string `json:"name"`
}

type CreateAccountResponse struct {
	AccountID string `json:"accountId"`
}

type AccountSummary struct {
	AccountID string `json:"accountId"`
	Name      string `json:"name"`
}

type DepositRequest struct {
	Amount json.RawMessage `json:"amount"`
}

type DepositResponse struct {
	Balance json.Number `json:"balance"`
}
