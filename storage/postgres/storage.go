package postgres

import (
	"context"
	"crypto-payment-processor/storage/types"
	"fmt"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	pool *pgxpool.Pool
}

func New(postgresqlURL string) (*Storage, error) {
	dbpool, err := pgxpool.New(context.Background(), postgresqlURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}

	return &Storage{
		pool: dbpool,
	}, nil
}

func (s *Storage) Close() error {
	s.pool.Close()
	return nil
}

func (s *Storage) CreateAddress(ctx context.Context, address string, encryptedPrivateKey string, blockchain string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO addresses (address, key, chain_type) VALUES ($1, $2, $3)`,
		address, encryptedPrivateKey, blockchain,
	)
	if err != nil {
		return fmt.Errorf("failed to insert address: %w", err)
	}
	return nil
}

func (s *Storage) GetAddressPrivateKey(ctx context.Context, address string, blockchain string) (string, error) {
	var key string
	err := s.pool.QueryRow(ctx,
		`SELECT key FROM addresses WHERE address = $1 AND chain_type = $2`,
		address, blockchain,
	).Scan(&key)
	if err != nil {
		return "", fmt.Errorf("failed to get address: %w", err)
	}
	return key, nil
}

func (s *Storage) CreateOrder(
	ctx context.Context,
	orderID string,
	chain string,
	token string,
	address string,
	amount *big.Int,
	expiredAt time.Time,
) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO orders (id, chain, token, address, amount, status, expired_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		orderID, chain, token, address, amount, types.OrderStatusPending, expiredAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert order: %w", err)
	}
	return nil
}

func (s *Storage) SaveBalance(ctx context.Context, chain string, address string, token string, amount *big.Int) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO balances (chain, address, token, amount) VALUES ($1, $2, $3, $4)`,
		chain, address, token, amount,
	)
	if err != nil {
		return fmt.Errorf("failed to insert balance: %w", err)
	}
	return nil
}

func (s *Storage) GetOrdersByStatus(ctx context.Context, status types.OrderStatus) ([]types.Order, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, chain, token, address, amount, paid, expired_at FROM orders WHERE status = $1 ORDER BY updated_at`,
		status,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}
	defer rows.Close()

	rawOrders, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[Order])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to collect orders: %w", err)
	}
	var orders []types.Order
	for _, rawOrder := range rawOrders {
		order := rawOrder.ToOrder()
		order.Status = status
		orders = append(orders, order)
	}
	return orders, nil
}

func (s *Storage) UpdateOrder(ctx context.Context, order types.Order) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE orders SET paid = $1, updated_at = NOW(), status = $2 WHERE id = $3`,
		order.Paid, order.Status, order.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update order: %w", err)
	}
	return nil
}

func (s *Storage) GetOrder(ctx context.Context, orderID string) (types.Order, error) {
	row, err := s.pool.Query(ctx,
		`SELECT chain, token, address, amount, paid, expired_at, status FROM orders WHERE id = $1`,
		orderID,
	)
	if err != nil {
		return types.Order{}, fmt.Errorf("failed to get order: %w", err)
	}
	order, err := pgx.CollectOneRow(row, pgx.RowToStructByNameLax[Order])
	if err != nil {
		return types.Order{}, fmt.Errorf("failed to get order: %w", err)
	}
	order.ID = orderID
	return order.ToOrder(), nil
}

func (s *Storage) DeleteOrder(ctx context.Context, orderID string) (bool, error) {
	cmd, err := s.pool.Exec(ctx,
		`UPDATE orders SET status = $1 WHERE id = $2 AND status = $3`,
		types.OrderStatusCanceled, orderID, types.OrderStatusPending,
	)
	if err != nil {
		return false, fmt.Errorf("failed to delete order: %w", err)
	}
	return cmd.RowsAffected() > 0, nil
}

func (s *Storage) GetOrdersForWebhook(ctx context.Context) ([]types.Order, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, chain, token, address, amount, paid, status, expired_at
		 FROM orders
		 WHERE status = $1 AND id NOT IN (SELECT order_id FROM webhooks)
		 ORDER BY updated_at`,
		types.OrderStatusCompleted,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders for webhook: %w", err)
	}
	defer rows.Close()

	rawOrders, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[Order])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to collect orders: %w", err)
	}
	var orders []types.Order
	for _, rawOrder := range rawOrders {
		orders = append(orders, rawOrder.ToOrder())
	}
	return orders, nil
}

func (s *Storage) MarkWebhookSent(ctx context.Context, orderID string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO webhooks (order_id) VALUES ($1)`,
		orderID,
	)
	if err != nil {
		return fmt.Errorf("failed to mark webhook as sent: %w", err)
	}
	return nil
}

func (s *Storage) GetOrdersForWithdrawal(ctx context.Context) ([]types.Order, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, chain, token, address, amount, paid, status, expired_at
		 FROM orders
		 WHERE status = $1 AND id NOT IN (SELECT order_id FROM withdrawals)
		 ORDER BY paid DESC`,
		types.OrderStatusCompleted,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders for withdrawal: %w", err)
	}
	defer rows.Close()

	rawOrders, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[Order])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to collect orders: %w", err)
	}
	var orders []types.Order
	for _, rawOrder := range rawOrders {
		orders = append(orders, rawOrder.ToOrder())
	}
	return orders, nil
}

func (s *Storage) MarkWithdrawalProcessed(ctx context.Context, orderID string, txHash string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO withdrawals (order_id, tx_hash) VALUES ($1, $2)`,
		orderID, txHash,
	)
	if err != nil {
		return fmt.Errorf("failed to mark withdrawal as processed: %w", err)
	}
	return nil
}
