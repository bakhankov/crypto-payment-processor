package processor

import (
	"context"
	"fmt"
	"time"

	"crypto-payment-processor/blockchain"
	"crypto-payment-processor/storage"
	"crypto-payment-processor/storage/types"

	"github.com/bakhankov/go-ticker"
	"github.com/sirupsen/logrus"
)

type Processor struct {
	blockchains map[string]blockchain.Blockchain
	storage     storage.Storage
	ctx         context.Context

	logger *logrus.Entry

	scanInterval     time.Duration
	webHookTicker    *ticker.ManagedTicker
	withdrawalTicker *ticker.ManagedTicker
}

type ProcessorParams struct {
	Blockchains      map[string]blockchain.Blockchain
	Storage          storage.Storage
	Ctx              context.Context
	ScanInterval     time.Duration
	WebHookTicker    *ticker.ManagedTicker
	WithdrawalTicker *ticker.ManagedTicker
	Logger           *logrus.Logger
}

func New(params ProcessorParams) (*Processor, error) {
	if params.Blockchains == nil {
		return nil, fmt.Errorf("blockchains are required")
	}
	if len(params.Blockchains) == 0 {
		return nil, fmt.Errorf("at least one blockchain is required")
	}
	if params.Logger == nil {
		return nil, fmt.Errorf("logger is required")
	}
	if params.Storage == nil {
		return nil, fmt.Errorf("storage is required")
	}
	if params.Ctx == nil {
		return nil, fmt.Errorf("context is required")
	}
	if params.ScanInterval <= 0 {
		return nil, fmt.Errorf("scan interval must be greater than zero")
	}
	return &Processor{
		blockchains:      params.Blockchains,
		storage:          params.Storage,
		ctx:              params.Ctx,
		logger:           params.Logger.WithField("component", "processor"),
		scanInterval:     params.ScanInterval,
		webHookTicker:    params.WebHookTicker,
		withdrawalTicker: params.WithdrawalTicker,
	}, nil
}

func (p *Processor) Run() error {
	ticker := ticker.NewTicker(p.scanInterval, true)
	defer ticker.Stop()

	for {
		select {
		case <-p.ctx.Done():
			p.logger.Info("Processor stopped")
			return nil
		case <-ticker.C:
			err := p.processOrders()
			if err != nil {
				return fmt.Errorf("error on processOrders, %v", err)
			}
		}
	}
}

func (p *Processor) processOrders() error {
	orders, err := p.storage.GetOrdersByStatus(p.ctx, types.OrderStatusPending)
	if err != nil {
		return fmt.Errorf("failed to get orders: %w", err)
	}

	for _, order := range orders {
		err := p.processOrder(order)
		if err != nil {
			p.logger.Errorf("failed to process order %s: %v", order.ID, err)
		}
	}
	return nil
}

func (p *Processor) processOrder(order types.Order) error {
	defer func() {
		err := p.storage.UpdateOrder(p.ctx, order)
		if err != nil {
			p.logger.Errorf("failed to update order %s: %v", order.ID, err)
		} else if order.Status == types.OrderStatusCompleted {
			if p.withdrawalTicker != nil {
				p.withdrawalTicker.Tick()
			}
			if p.webHookTicker != nil {
				p.webHookTicker.Tick()
			}
		}
	}()

	blockchainClient, ok := p.blockchains[order.Chain]
	if !ok {
		return fmt.Errorf("unknown blockchain: %s", order.Chain)
	}

	balance, err := blockchainClient.GetBalance(p.ctx, order.Address, order.Token)
	if err != nil {
		return fmt.Errorf("failed to get balance: %w", err)
	}

	order.Paid = balance
	if balance.Cmp(order.Amount) >= 0 {
		p.logger.Infof("Order %s is fully paid", order.ID)
		order.Status = types.OrderStatusCompleted
	} else if time.Now().After(order.ExpiredAt) {
		order.Status = types.OrderStatusExpired
	}

	return nil
}
