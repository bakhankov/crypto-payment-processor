package ethereum

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"strings"

	"crypto-payment-processor/blockchain"
	"crypto-payment-processor/blockchain/ethereum/contract"

	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	ethTypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/sirupsen/logrus"
)

type Ethereum struct {
	contracts map[string]*contract.Token

	client   *ethclient.Client
	_chainID *big.Int

	withdrawalEnabled           bool
	withdrawalGasTankPrivateKey *ecdsa.PrivateKey
	withdrawalRecipientAddress  *common.Address
	withdrawalFee               *big.Int

	logger *logrus.Entry
}

func New(config blockchain.ChainConfig, gasTankKey string, logger *logrus.Logger) (blockchain.Blockchain, error) {
	if config.Driver != "ethereum" {
		return nil, fmt.Errorf("invalid driver for ethereum: %s", config.Driver)
	}
	if config.RPCURL == "" {
		return nil, fmt.Errorf("RPC URL is required for ethereum")
	}
	if len(config.Tokens) == 0 {
		return nil, fmt.Errorf("at least one token is required for ethereum")
	}
	if config.WithdrawalFee < 0 {
		return nil, fmt.Errorf("withdrawal fee must be non-negative")
	} else if config.WithdrawalFee == 0 && config.WithdrawalEnabled {
		logger.Warn("withdrawal fee is zero, disabling withdrawal")
		config.WithdrawalEnabled = false
	}

	client, err := ethclient.Dial(config.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum client: %v", err)
	}
	contracts := make(map[string]*contract.Token)
	for _, token := range config.Tokens {
		c, err := contract.NewToken(common.HexToAddress(token.Address), client)
		if err != nil {
			return nil, fmt.Errorf("failed to create contract for token %s: %v", token.Symbol, err)
		}
		address := strings.ToLower(token.Address)
		contracts[address] = c
	}
	var withdrawalRecipientAddress *common.Address
	if config.WithdrawalRecipient != "" {
		addr := common.HexToAddress(config.WithdrawalRecipient)
		withdrawalRecipientAddress = &addr
	}
	var withdrawalGasTankPrivateKey *ecdsa.PrivateKey
	if gasTankKey != "" {
		privateKey, err := crypto.HexToECDSA(gasTankKey)
		if err != nil {
			return nil, fmt.Errorf("failed to convert hex to ECDSA: %w", err)
		}
		withdrawalGasTankPrivateKey = privateKey
	}
	return &Ethereum{
		contracts:                   contracts,
		client:                      client,
		withdrawalEnabled:           config.WithdrawalEnabled,
		withdrawalGasTankPrivateKey: withdrawalGasTankPrivateKey,
		withdrawalRecipientAddress:  withdrawalRecipientAddress,
		withdrawalFee:               big.NewInt(config.WithdrawalFee),
		logger:                      logger.WithField("component", config.ID),
	}, nil
}

func (e *Ethereum) NewAddress() (address string, privateKey string, err error) {
	pk, err := crypto.GenerateKey()
	if err != nil {
		return "", "", fmt.Errorf("error on crypto.GenerateKey, %v", err)
	}
	privateKey = hexutil.Encode(crypto.FromECDSA(pk))

	publicKey := pk.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return "", "", fmt.Errorf("error on casting public key to ECDSA")
	}

	address = crypto.PubkeyToAddress(*publicKeyECDSA).Hex()
	return address, privateKey, nil
}

func (e *Ethereum) GetBalance(ctx context.Context, address string, token string) (*big.Int, error) {
	contract, ok := e.contracts[strings.ToLower(token)]
	if !ok {
		return nil, fmt.Errorf("token %s not found", token)
	}
	balance, err := contract.BalanceOf(&bind.CallOpts{Context: ctx}, common.HexToAddress(address))
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %v", err)
	}
	return balance, nil
}

func (e *Ethereum) IsWithdrawalEnabled() bool {
	return e.withdrawalEnabled &&
		e.withdrawalGasTankPrivateKey != nil &&
		e.withdrawalRecipientAddress != nil &&
		e.withdrawalFee != nil
}

func (e *Ethereum) topupCoin(ctx context.Context, toAddress string, amount *big.Int) error {
	chainID, err := e.chainID(ctx)
	if err != nil {
		return fmt.Errorf("failed to get chain ID: %w", err)
	}

	publicKeyECDSA, ok := e.withdrawalGasTankPrivateKey.Public().(*ecdsa.PublicKey)
	if !ok {
		return fmt.Errorf("error on casting public key to ECDSA")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	nonce, err := e.client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return fmt.Errorf("error on PendingNonceAt for address %s: %v", fromAddress.Hex(), err)
	}

	tipCap, err := e.client.SuggestGasTipCap(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get gas tip cap: %w", err)
	}
	feeCap, err := e.client.SuggestGasPrice(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get gas price: %w", err)
	}

	to := common.HexToAddress(toAddress)

	signedTx, err := ethTypes.SignNewTx(
		e.withdrawalGasTankPrivateKey,
		ethTypes.LatestSignerForChainID(chainID),
		&ethTypes.DynamicFeeTx{
			ChainID:   chainID,
			Nonce:     nonce,
			GasTipCap: tipCap,
			GasFeeCap: feeCap,
			Gas:       21000,
			To:        &to,
			Value:     amount,
			Data:      nil,
		},
	)
	if err != nil {
		return fmt.Errorf("error on SignNewTx, %v", err)
	}

	err = e.client.SendTransaction(ctx, signedTx)
	if err != nil {
		return fmt.Errorf("error on SendTransaction, %v", err)
	}
	e.logger.Infof("topped up %s wei to address %s in tx %s", amount.String(), toAddress, signedTx.Hash().Hex())
	return nil
}

func (e *Ethereum) chainID(ctx context.Context) (*big.Int, error) {
	if e._chainID != nil {
		return e._chainID, nil
	}
	chainID, err := e.client.NetworkID(ctx)
	if err != nil {
		return nil, fmt.Errorf("error on getting chain ID, %v", err)
	}
	e._chainID = chainID
	return chainID, nil
}

func (e *Ethereum) PrepareWithdrawal(
	ctx context.Context,
	_address string,
	token string,
) (readyForWithdrawal bool, err error) {
	if !e.IsWithdrawalEnabled() {
		return false, fmt.Errorf("withdrawal is not enabled")
	}

	address := common.HexToAddress(_address)

	addressCoinBalance, err := e.client.BalanceAt(ctx, address, nil)
	if err != nil {
		return false, fmt.Errorf("failed to get address coin balance: %w", err)
	}
	if addressCoinBalance.Cmp(e.withdrawalFee) < 0 {
		coinAmountNeeded := new(big.Int).Sub(e.withdrawalFee, addressCoinBalance)
		err := e.topupCoin(ctx, _address, coinAmountNeeded)
		if err != nil {
			return false, fmt.Errorf("failed to top up coin balance: %w", err)
		}

		addressCoinBalance, err = e.client.BalanceAt(ctx, address, nil)
		if err != nil {
			return false, fmt.Errorf("failed to get address coin balance after top-up: %w", err)
		}
		e.logger.Infof("address %s coin balance after top-up: %s wei", _address, addressCoinBalance.String())
		return addressCoinBalance.Cmp(e.withdrawalFee) >= 0, nil
	}
	e.logger.Infof("address %s has sufficient balance for withdrawal", _address)
	return true, nil
}

func (e *Ethereum) Withdraw(
	ctx context.Context,
	address string,
	token string,
	pk string,
) (txHash string, err error) {
	contract, ok := e.contracts[strings.ToLower(token)]
	if !ok {
		return "", fmt.Errorf("token contract not found for token: %s", token)
	}

	addressBalance, err := contract.BalanceOf(&bind.CallOpts{Context: ctx}, common.HexToAddress(address))
	if err != nil {
		return "", fmt.Errorf("failed to get address balance: %w", err)
	}

	if addressBalance.Cmp(big.NewInt(0)) == 0 {
		e.logger.Warnf("address %s has zero balance for token %s, skipping withdrawal", address, token)
		return "", nil
	}

	pk = strings.TrimPrefix(pk, "0x")

	privateKey, err := crypto.HexToECDSA(pk)
	if err != nil {
		return "", fmt.Errorf("failed to convert hex to ECDSA: %w", err)
	}

	chainID, err := e.chainID(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get chain ID: %w", err)
	}

	nonce, err := e.client.PendingNonceAt(context.Background(), common.HexToAddress(address))
	if err != nil {
		return "", fmt.Errorf("error on PendingNonceAt, %v", err)
	}
	gasPrice, err := e.client.SuggestGasPrice(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get gas price: %w", err)
	}

	auth := bind.NewKeyedTransactor(privateKey, chainID)
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)
	auth.GasLimit = 90000 // TODO from config
	auth.GasPrice = gasPrice

	tx, err := contract.Transfer(auth, *e.withdrawalRecipientAddress, addressBalance)
	if err != nil {
		return "", fmt.Errorf("failed to create transfer transaction: %w", err)
	}
	e.logger.Infof("created transfer transaction: %s", tx.Hash().Hex())
	return tx.Hash().Hex(), nil
}
