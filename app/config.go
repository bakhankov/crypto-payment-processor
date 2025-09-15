package app

import "time"

type Config struct {
	DatabaseURL string `envconfig:"DATABASE_URL" required:"true"`
	HttpApiURL  string `envconfig:"HTTP_API_URL" default:":8080"`
	WebhookURL  string `envconfig:"WEBHOOK_URL" default:""`

	APISignatureKey     string `envconfig:"API_SIGNATURE_KEY"`
	WebhookSignatureKey string `envconfig:"WEBHOOK_SIGNATURE_KEY"`

	WebhookScanInterval    time.Duration `envconfig:"WEBHOOK_SCAN_INTERVAL" default:"1m"`
	WebhookRequestTimeout  time.Duration `envconfig:"WEBHOOK_REQUEST_TIMEOUT" default:"10s"`
	WithdrawalScanInterval time.Duration `envconfig:"WITHDRAWAL_SCAN_INTERVAL" default:"1m"`
	ProcessorScanInterval  time.Duration `envconfig:"PROCESSOR_SCAN_INTERVAL" default:"1m"`
	OrderExpiration        time.Duration `envconfig:"ORDER_EXPIRATION" default:"10m"`

	PrivateKeyEncryptionSecret []byte `envconfig:"PRIVATE_KEY_ENCRYPTION_SECRET" required:"true"`

	GasTankPrivateKeyPerChain map[string]string `envconfig:"GAS_TANK_PRIVATE_KEY_PER_CHAIN"` // "k1:v1,k2:v2"

	ChainConfigPath string `envconfig:"CHAIN_CONFIG_PATH" default:"chains.yaml"`
}
