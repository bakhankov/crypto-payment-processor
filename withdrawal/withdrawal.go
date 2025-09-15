package withdrawal

import (
	"context"
	"fmt"
	"math/big"

	"crypto-payment-processor/blockchain"
	"crypto-payment-processor/crypto"
	"crypto-payment-processor/storage"
	"crypto-payment-processor/storage/types"

	"github.com/bakhankov/go-ticker"
	"github.com/sirupsen/logrus"
)

type Withdrawal struct {
	blockchains map[string]blockchain.Blockchain
	storage     storage.Storage
	decryptor   crypto.Dencryption

	ctx              context.Context
	withdrawalTicker *ticker.ManagedTicker

	logger *logrus.Entry
}

type WithdrawalParams struct {
	Blockchains      map[string]blockchain.Blockchain
	Storage          storage.Storage
	Decryptor        crypto.Dencryption
	Ctx              context.Context
	WithdrawalTicker *ticker.ManagedTicker
	Logger           *logrus.Logger
}

func New(params WithdrawalParams) (*Withdrawal, error) {
	if params.Blockchains == nil {
		return nil, fmt.Errorf("blockchains are required")
	}
	if len(params.Blockchains) == 0 {
		return nil, fmt.Errorf("at least one blockchain is required")
	}
	if params.Storage == nil {
		return nil, fmt.Errorf("storage is required")
	}
	if params.Decryptor == nil {
		return nil, fmt.Errorf("decryptor is required")
	}
	if params.Ctx == nil {
		return nil, fmt.Errorf("context is required")
	}
	if params.WithdrawalTicker == nil {
		return nil, fmt.Errorf("withdrawal ticker is required")
	}
	if params.Logger == nil {
		return nil, fmt.Errorf("logger is required")
	}
	return &Withdrawal{
		blockchains:      params.Blockchains,
		storage:          params.Storage,
		decryptor:        params.Decryptor,
		ctx:              params.Ctx,
		withdrawalTicker: params.WithdrawalTicker,
		logger:           params.Logger.WithField("component", "withdrawal"),
	}, nil
}

func (w *Withdrawal) Run() error {
	w.logger.Info("Withdrawal processor started")
	for {
		select {
		case <-w.ctx.Done():
			w.logger.Info("Withdrawal processor stopped")
			return nil
		case <-w.withdrawalTicker.C:
			err := w.processWithdrawals()
			if err != nil {
				return fmt.Errorf("error on processWithdrawals, %v", err)
			}
		}
	}
}

func (w *Withdrawal) processWithdrawals() error {
	orders, err := w.storage.GetOrdersForWithdrawal(w.ctx)
	if err != nil {
		return fmt.Errorf("failed to get pending withdrawals: %w", err)
	}

	for _, order := range orders {
		err := w.processWithdrawal(order)
		if err != nil {
			w.logger.Errorf("failed to process withdrawal %s: %v", order.ID, err)
		}
	}
	return nil
}

func (w *Withdrawal) processWithdrawal(order types.Order) error {
	bc, ok := w.blockchains[order.Chain]
	if !ok {
		return fmt.Errorf("unsupported blockchain: %s", order.Chain)
	}

	if !bc.IsWithdrawalEnabled() {
		return fmt.Errorf("withdrawals are not enabled for blockchain: %s", order.Chain)
	}

	addressBalance, err := bc.GetBalance(w.ctx, order.Address, order.Token)
	if err != nil {
		return fmt.Errorf("failed to get address balance for blockchain %s: %w", order.Chain, err)
	}
	if addressBalance.Cmp(big.NewInt(0)) == 0 {
		err := w.storage.MarkWithdrawalProcessed(w.ctx, order.ID, "")
		if err != nil {
			return fmt.Errorf("failed to mark withdrawal as processed for order %s: %w", order.ID, err)
		}
		return fmt.Errorf(
			"address %s has zero balance for token %s on blockchain %s, marking withdrawal as processed",
			order.Address, order.Token, order.Chain)
	}

	readyForWithdrawal, err := bc.PrepareWithdrawal(w.ctx, order.Address, order.Token)
	if err != nil {
		return fmt.Errorf("failed to prepare withdrawal for order %s: %w", order.ID, err)
	}

	if !readyForWithdrawal {
		w.logger.Infof("address %s is not ready for withdrawal for token %s on blockchain %s, skipping",
			order.Address, order.Token, order.Chain)
		return nil
	}

	encryptedAddressPK, err := w.storage.GetAddressPrivateKey(w.ctx, order.Address, order.Chain)
	if err != nil {
		return fmt.Errorf("failed to get address private key for order %s: %w", order.ID, err)
	}

	decryptedAddressPK, err := w.decryptor.Decrypt(encryptedAddressPK)
	if err != nil {
		return fmt.Errorf("failed to decrypt address private key for order %s: %w", order.ID, err)
	}

	txHash, err := bc.Withdraw(w.ctx, order.Address, order.Token, decryptedAddressPK)
	if err != nil {
		return fmt.Errorf("failed to withdraw for order %s: %w", order.ID, err)
	}

	err = w.storage.MarkWithdrawalProcessed(w.ctx, order.ID, txHash)
	if err != nil {
		return fmt.Errorf("failed to mark withdrawal as processed for order %s: %w", order.ID, err)
	}
	return nil
}
