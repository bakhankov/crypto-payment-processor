package blockchain

import (
	"context"
	"math/big"
)

type Blockchain interface {
	NewAddress() (address string, privateKey string, err error)
	GetBalance(ctx context.Context, address string, token string) (*big.Int, error)

	IsWithdrawalEnabled() bool
	PrepareWithdrawal(ctx context.Context, address string, token string) (readyForWithdrawal bool, err error)
	Withdraw(ctx context.Context, address string, token string, addressPK string) (txHash string, err error)
}
