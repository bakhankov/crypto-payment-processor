package postgres

import (
	"crypto-payment-processor/storage/types"
	"math/big"
	"time"
)

type Order struct {
	ID        string
	Chain     string
	Token     string
	Address   string
	Amount    string
	Paid      *string
	ExpiredAt time.Time
	Status    string
}

func (o *Order) ToOrder() types.Order {
	amount, _ := new(big.Int).SetString(o.Amount, 10)
	var paid *big.Int
	if o.Paid != nil {
		paid, _ = new(big.Int).SetString(*o.Paid, 10)
	}
	return types.Order{
		ID:        o.ID,
		Chain:     o.Chain,
		Token:     o.Token,
		Address:   o.Address,
		Amount:    amount,
		Paid:      paid,
		ExpiredAt: o.ExpiredAt,
		Status:    types.OrderStatus(o.Status),
	}
}
