package drivers

import (
	"fmt"

	"crypto-payment-processor/blockchain"
	"crypto-payment-processor/blockchain/ethereum"

	"github.com/sirupsen/logrus"
)

var drivers = map[string]func(config blockchain.ChainConfig, gasTankKey string, logger *logrus.Logger) (blockchain.Blockchain, error){
	"ethereum": ethereum.New,
}

func GetDriver(
	config blockchain.ChainConfig,
	gasTankKey string,
	logger *logrus.Logger,
) (blockchain.Blockchain, error) {
	driverFunc, exists := drivers[config.Driver]
	if !exists {
		return nil, fmt.Errorf("unsupported driver: %s", config.Driver)
	}
	return driverFunc(config, gasTankKey, logger)
}
