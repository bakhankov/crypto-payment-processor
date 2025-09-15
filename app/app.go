package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"crypto-payment-processor/api"
	"crypto-payment-processor/api/protocol"
	"crypto-payment-processor/blockchain"
	"crypto-payment-processor/blockchain/drivers"
	"crypto-payment-processor/crypto"
	"crypto-payment-processor/processor"
	"crypto-payment-processor/storage"
	"crypto-payment-processor/storage/postgres"
	"crypto-payment-processor/webhook"
	"crypto-payment-processor/withdrawal"

	"github.com/bakhankov/go-ticker"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

type App struct {
	config *Config
	logger *logrus.Logger

	chainConfigs []blockchain.ChainConfig
	encryptor    *crypto.Cryptor
	storage      storage.Storage

	blockchains map[string]blockchain.Blockchain
	chainsInfo  []protocol.ChainInfo
}

func NewApp(logger *logrus.Logger) (*App, error) {
	config := &Config{}
	err := godotenv.Load(".env")
	if err != nil {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}
	err = envconfig.Process("", config)
	if err != nil {
		return nil, fmt.Errorf("failed to process env vars: %w", err)
	}

	chainConfigs, err := blockchain.LoadChainConfigs(config.ChainConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load chain configs: %v", err)
	}
	encryptor, err := crypto.NewCryptor(config.PrivateKeyEncryptionSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to create encryptor: %v", err)
	}
	storage, err := postgres.New(config.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create storage: %v", err)
	}

	blockchains := make(map[string]blockchain.Blockchain)
	chainsInfo := make([]protocol.ChainInfo, 0, len(chainConfigs))
	for _, chainConfig := range chainConfigs {
		gasTankKey := config.GasTankPrivateKeyPerChain[chainConfig.ID]
		driver, err := drivers.GetDriver(chainConfig, gasTankKey, logger)
		if err != nil {
			logger.Errorf("failed to create driver for chain %s: %v", chainConfig.Name, err)
		}
		blockchains[chainConfig.ID] = driver
		tokens := make([]protocol.TokenInfo, 0, len(chainConfig.Tokens))
		for _, token := range chainConfig.Tokens {
			tokens = append(tokens, protocol.TokenInfo{
				Symbol:   token.Symbol,
				Address:  token.Address,
				Decimals: token.Decimals,
			})
		}
		chainsInfo = append(chainsInfo, protocol.ChainInfo{
			ID:     chainConfig.ID,
			Name:   chainConfig.Name,
			Tokens: tokens,
		})
	}

	return &App{
		config:       config,
		logger:       logger,
		chainConfigs: chainConfigs,
		encryptor:    encryptor,
		storage:      storage,
		blockchains:  blockchains,
		chainsInfo:   chainsInfo,
	}, nil
}

func (a *App) Run() error {
	defer a.storage.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	httpApi, err := api.New(
		api.ServerParams{
			Addr:            a.config.HttpApiURL,
			Ctx:             ctx,
			Encryptor:       a.encryptor,
			Storage:         a.storage,
			Blockchains:     a.blockchains,
			ChainsInfo:      a.chainsInfo,
			OrderExpiration: a.config.OrderExpiration,
			APISignatureKey: a.config.APISignatureKey,
			Logger:          a.logger,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to create http api: %v", err)
	}

	webHookTicker := ticker.NewTicker(a.config.WebhookScanInterval, true)
	defer webHookTicker.Stop()

	webHookProcessor, err := webhook.New(
		webhook.WebhookParams{
			Storage:        a.storage,
			Ctx:            ctx,
			WebHookTicker:  webHookTicker,
			EndpointURL:    a.config.WebhookURL,
			SignatureKey:   a.config.WebhookSignatureKey,
			Logger:         a.logger,
			RequestTimeout: a.config.WebhookRequestTimeout,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to create webhook processor: %v", err)
	}

	withdrawalTicker := ticker.NewTicker(a.config.WithdrawalScanInterval, true)
	defer withdrawalTicker.Stop()

	withdrawalProcessor, err := withdrawal.New(
		withdrawal.WithdrawalParams{
			Blockchains:      a.blockchains,
			Storage:          a.storage,
			Decryptor:        a.encryptor,
			Ctx:              ctx,
			WithdrawalTicker: withdrawalTicker,
			Logger:           a.logger,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to create withdrawal processor: %v", err)
	}

	paymentProcessor, err := processor.New(
		processor.ProcessorParams{
			Blockchains:      a.blockchains,
			Storage:          a.storage,
			Ctx:              ctx,
			ScanInterval:     a.config.ProcessorScanInterval,
			WebHookTicker:    webHookTicker,
			WithdrawalTicker: withdrawalTicker,
			Logger:           a.logger,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to create payment processor: %v", err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		a.logger.Info("Shutting down application...")
		cancel()
	}()

	errors := make(chan error, 4)
	go func(returnErr *error) {
		*returnErr = <-errors
		if *returnErr != nil {
			cancel()
		}
	}(&err)

	var wg sync.WaitGroup

	wg.Go(func() {
		if err := httpApi.Run(); err != nil {
			a.logger.Errorf("http api exited with error: %v", err)
			errors <- err
		}
	})

	wg.Go(func() {
		if err := webHookProcessor.Run(); err != nil {
			a.logger.Errorf("webhook processor exited with error: %v", err)
			errors <- err
		}
	})

	wg.Go(func() {
		if err := withdrawalProcessor.Run(); err != nil {
			a.logger.Errorf("withdrawal processor exited with error: %v", err)
			errors <- err
		}
	})

	wg.Go(func() {
		if err := paymentProcessor.Run(); err != nil {
			a.logger.Errorf("payment processor exited with error: %v", err)
			errors <- err
		}
	})

	wg.Wait()
	a.logger.Info("Application stopped")
	return err
}
