package protocol

import "math/big"

type CreateOrderRequest struct {
	Blockchain   string   `json:"blockchain"`
	TokenAddress string   `json:"token_address"`
	Amount       *big.Int `json:"amount"`
}
type OrderResponse struct {
	OrderID      string   `json:"order_id"`
	Blockchain   string   `json:"blockchain"`
	TokenAddress string   `json:"token_address"`
	Amount       *big.Int `json:"amount"`
	Address      string   `json:"address"`
	Paid         *big.Int `json:"paid"`
	Status       string   `json:"status"`
	ExpiredAt    int64    `json:"expired_at"`
}

type GetOrderRequest struct {
	OrderID string `json:"order_id"`
}

type DeleteOrderRequest struct {
	OrderID string `json:"order_id"`
}
type DeleteOrderResponse struct {
	Success bool `json:"success"`
}

type TokenInfo struct {
	Symbol   string `json:"symbol"`
	Address  string `json:"address"`
	Decimals int64  `json:"decimals"`
}
type ChainInfo struct {
	Name   string      `json:"name"`
	ID     string      `json:"id"`
	Tokens []TokenInfo `json:"tokens"`
}
type ListTokensResponse struct {
	Chains []ChainInfo `json:"chains"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
