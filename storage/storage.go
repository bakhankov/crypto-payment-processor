package storage

import (
	"context"
	"math/big"
	"time"

	"crypto-payment-processor/storage/types"
)

type Storage interface {
	CreateAddress(ctx context.Context, address string, encryptedPrivateKey string, blockchain string) error
	GetAddressPrivateKey(ctx context.Context, address string, blockchain string) (key string, err error)
	CreateOrder(
		ctx context.Context,
		orderID string,
		chain string,
		token string,
		address string,
		amount *big.Int,
		expiredAt time.Time,
	) error
	UpdateOrder(ctx context.Context, order types.Order) error
	GetOrder(ctx context.Context, orderID string) (types.Order, error)
	DeleteOrder(ctx context.Context, orderID string) (bool, error)
	GetOrdersByStatus(ctx context.Context, status types.OrderStatus) ([]types.Order, error)

	GetOrdersForWebhook(ctx context.Context) ([]types.Order, error)
	MarkWebhookSent(ctx context.Context, orderID string) error

	GetOrdersForWithdrawal(ctx context.Context) ([]types.Order, error)
	MarkWithdrawalProcessed(ctx context.Context, orderID string, txHash string) error
	Close() error
}
