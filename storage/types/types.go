package types

import (
	"fmt"
	"math/big"
	"time"

	"github.com/goccy/go-json"
)

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusCanceled  OrderStatus = "canceled"
	OrderStatusCompleted OrderStatus = "completed"
	OrderStatusExpired   OrderStatus = "expired"
)

type Order struct {
	ID        string      `json:"id"`
	Chain     string      `json:"chain"`
	Token     string      `json:"token"`
	Address   string      `json:"address"`
	Amount    *big.Int    `json:"amount"`
	Paid      *big.Int    `json:"paid"`
	ExpiredAt time.Time   `json:"expired_at"`
	Status    OrderStatus `json:"status"`
}

func (o *Order) ToJSONBytes() ([]byte, error) {
	data, err := json.Marshal(o)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal order to JSON: %w", err)
	}
	return data, nil
}
