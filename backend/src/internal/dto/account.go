package dto

type CreateAccountRequest struct {
	Name string `json:"name"`
}

type CreateAccountResponse struct {
	AccountID string `json:"accountId"`
}
