package webhook

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"

	"crypto-payment-processor/crypto"
	"crypto-payment-processor/storage"
	"crypto-payment-processor/storage/types"

	"github.com/bakhankov/go-ticker"
	"github.com/sirupsen/logrus"
)

type WebhookProcessor struct {
	storage       storage.Storage
	ctx           context.Context
	webHookTicker *ticker.ManagedTicker
	endpointURL   string
	signatureKey  string

	client *http.Client

	logger *logrus.Entry
}

type WebhookParams struct {
	Storage        storage.Storage
	Ctx            context.Context
	WebHookTicker  *ticker.ManagedTicker
	EndpointURL    string
	SignatureKey   string
	Logger         *logrus.Logger
	RequestTimeout time.Duration
}

func New(params WebhookParams) (*WebhookProcessor, error) {
	if params.Storage == nil {
		return nil, fmt.Errorf("storage is required")
	}
	if params.Ctx == nil {
		return nil, fmt.Errorf("context is required")
	}
	if params.WebHookTicker == nil {
		return nil, fmt.Errorf("webhook ticker is required")
	}
	if params.Logger == nil {
		return nil, fmt.Errorf("logger is required")
	}
	if params.RequestTimeout <= 0 {
		return nil, fmt.Errorf("request timeout must be positive")
	}

	return &WebhookProcessor{
		storage:       params.Storage,
		ctx:           params.Ctx,
		webHookTicker: params.WebHookTicker,
		signatureKey:  params.SignatureKey,
		client:        &http.Client{Timeout: params.RequestTimeout},
		endpointURL:   params.EndpointURL,
		logger:        params.Logger.WithField("component", "webhook"),
	}, nil
}

func (p *WebhookProcessor) Run() error {
	if p.endpointURL == "" {
		p.logger.Warn("webhook endpoint URL is not set, webhook processor will not run")
		return nil
	}
	p.logger.Info("Webhook processor started")
	for {
		select {
		case <-p.ctx.Done():
			p.logger.Info("Webhook processor stopped")
			return nil
		case <-p.webHookTicker.C:
			err := p.processWebhooks()
			if err != nil {
				return fmt.Errorf("error on processWebhooks, %v", err)
			}
		}
	}
}

func (p *WebhookProcessor) processWebhooks() error {
	orders, err := p.storage.GetOrdersForWebhook(p.ctx)
	if err != nil {
		return fmt.Errorf("failed to get pending webhooks: %w", err)
	}

	for _, order := range orders {
		err := p.processWebhook(order)
		if err != nil {
			p.logger.Errorf("failed to process webhook %s: %v", order.ID, err)
		}
	}
	return nil
}

func (p *WebhookProcessor) processWebhook(order types.Order) error {
	orderBytes, err := order.ToJSONBytes()
	if err != nil {
		return fmt.Errorf("failed to marshal order to JSON: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, p.endpointURL, bytes.NewBuffer(orderBytes))
	if err != nil {
		return fmt.Errorf("failed to create request for order %s: %w", order.ID, err)
	}

	req.Header.Set("Content-Type", "application/json")

	if p.signatureKey != "" {
		signature, err := crypto.CreateSignature(p.signatureKey, orderBytes)
		if err != nil {
			return fmt.Errorf("failed to create signature for order %s: %w", order.ID, err)
		}
		req.Header.Set("X-Signature", signature)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send webhook for order %s: %w", order.ID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("webhook for order %s failed: %s", order.ID, resp.Status)
	}
	err = p.storage.MarkWebhookSent(p.ctx, order.ID)
	if err != nil {
		return fmt.Errorf("failed to mark webhook as sent for order %s: %w", order.ID, err)
	}
	p.logger.Infof("Webhook sent for order %s", order.ID)
	return nil
}
