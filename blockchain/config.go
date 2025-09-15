package blockchain

import (
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
)

type TokenConfig struct {
	Symbol   string `yaml:"symbol"`
	Address  string `yaml:"address"`
	Decimals int64  `yaml:"decimals"`
}

type ChainConfig struct {
	Name                string        `yaml:"name"`
	ID                  string        `yaml:"id"`
	Driver              string        `yaml:"driver"`
	RPCURL              string        `yaml:"rpc_url"`
	WithdrawalRecipient string        `yaml:"withdrawal_recipient"`
	WithdrawalFee       int64         `yaml:"withdrawal_fee"`
	WithdrawalEnabled   bool          `yaml:"withdrawal_enabled"`
	Tokens              []TokenConfig `yaml:"tokens"`
}

func LoadChainConfigs(path string) ([]ChainConfig, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var configs []ChainConfig
	if err := yaml.NewDecoder(file).Decode(&configs); err != nil {
		return nil, fmt.Errorf("failed to decode config file: %w", err)
	}
	return configs, nil
}
