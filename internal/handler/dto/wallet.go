package dto

import "github.com/google/uuid"

type WalletRequest struct {
	WalletID      uuid.UUID `json:"walletId"`
	OperationType string    `json:"operationType"` 
	Amount        int64     `json:"amount"`
}

type BalanceResponse struct {
	WalletID uuid.UUID `json:"walletId"`
	Balance  int64     `json:"balance"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type CreateWalletResponse struct {
	WalletID uuid.UUID `json:"walletId"`
}