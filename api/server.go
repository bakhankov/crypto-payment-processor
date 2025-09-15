package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"crypto-payment-processor/api/protocol"
	"crypto-payment-processor/blockchain"
	"crypto-payment-processor/crypto"
	"crypto-payment-processor/middleware"
	"crypto-payment-processor/storage"

	"github.com/gin-gonic/gin"
	"github.com/goccy/go-json"
	"github.com/sirupsen/logrus"
)

type Server struct {
	*http.Server
	ctx         context.Context
	encryptor   crypto.Encryption
	storage     storage.Storage
	blockchains map[string]blockchain.Blockchain
	chainsInfo  []byte

	orderExpiration time.Duration

	logger *logrus.Entry
}

type ServerParams struct {
	Addr            string
	Ctx             context.Context
	Encryptor       crypto.Encryption
	Storage         storage.Storage
	Blockchains     map[string]blockchain.Blockchain
	ChainsInfo      []protocol.ChainInfo
	OrderExpiration time.Duration
	APISignatureKey string
	Logger          *logrus.Logger
}

func New(params ServerParams) (*Server, error) {
	if params.Addr == "" {
		return nil, fmt.Errorf("address is required")
	}
	if params.Ctx == nil {
		return nil, fmt.Errorf("context is required")
	}
	if params.Encryptor == nil {
		return nil, fmt.Errorf("encryptor is required")
	}
	if params.Storage == nil {
		return nil, fmt.Errorf("storage is required")
	}
	if params.Blockchains == nil {
		return nil, fmt.Errorf("blockchains are required")
	}
	if len(params.Blockchains) == 0 {
		return nil, fmt.Errorf("at least one blockchain is required")
	}
	if params.ChainsInfo == nil {
		return nil, fmt.Errorf("chains info is required")
	}
	if len(params.ChainsInfo) == 0 {
		return nil, fmt.Errorf("at least one chain info is required")
	}
	if params.OrderExpiration == 0 {
		return nil, fmt.Errorf("order expiration is required")
	}
	if params.Logger == nil {
		return nil, fmt.Errorf("logger is required")
	}

	chainsInfo, err := json.Marshal(protocol.ListTokensResponse{Chains: params.ChainsInfo})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal chains info: %w", err)
	}

	router := gin.New()

	router.Use(
		middleware.SignatureRequired(
			params.APISignatureKey,
			[]string{http.MethodPost, http.MethodDelete},
			params.Logger,
		),
	)

	server := Server{
		Server: &http.Server{
			Addr:    params.Addr,
			Handler: router,
		},
		ctx:             params.Ctx,
		encryptor:       params.Encryptor,
		storage:         params.Storage,
		blockchains:     params.Blockchains,
		chainsInfo:      chainsInfo,
		orderExpiration: params.OrderExpiration,
		logger:          params.Logger.WithField("component", "api"),
	}

	router.POST("/order", server.createOrderHandler())
	router.GET("/order", server.getOrderHandler())
	router.DELETE("/order", server.deleteOrderHandler())
	router.GET("/tokens", server.getTokensHandler())

	return &server, nil
}

func (s *Server) Run() error {
	s.logger.Infof("Starting API server on %s", s.Addr)

	errChan := make(chan error, 1)
	go s.run(errChan)

	select {
	case <-s.ctx.Done():
		s.logger.Info("API server context done, shutting down")
		s.Stop()
		return nil
	case err := <-errChan:
		s.logger.Errorf("API server exited with error: %v", err)
		return err
	}
}

func (s *Server) run(errChan chan<- error) {
	err := s.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		errChan <- fmt.Errorf("error from ListenAndServe: %w", err)
	}
}

func (s *Server) Stop() {
	s.logger.Info("Stopping API server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil {
		s.logger.Errorf("Error shutting down server: %v", err)
	} else {
		s.logger.Info("Server shut down gracefully")
	}
}
