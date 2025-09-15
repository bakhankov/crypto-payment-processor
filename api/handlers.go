package api

import (
	"context"
	"math/big"
	"net/http"
	"time"

	"crypto-payment-processor/api/protocol"
	"crypto-payment-processor/storage/types"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/google/uuid"
)

func (server *Server) createOrderHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(server.ctx, time.Second*10)
		defer cancel()

		var req protocol.CreateOrderRequest
		err := c.ShouldBindBodyWith(&req, binding.JSON)
		if err != nil {
			c.JSON(
				http.StatusBadRequest,
				protocol.ErrorResponse{Error: "failed to parse request body"},
			)
			return
		}

		if req.Amount == nil || req.Amount.Cmp(big.NewInt(0)) <= 0 {
			c.JSON(
				http.StatusBadRequest,
				protocol.ErrorResponse{Error: "invalid amount"},
			)
			return
		}

		blockchain, ok := server.blockchains[req.Blockchain]
		if !ok {
			c.JSON(
				http.StatusBadRequest,
				protocol.ErrorResponse{Error: "unknown blockchain"},
			)
			return
		}

		addr, pk, err := blockchain.NewAddress()
		if err != nil {
			c.JSON(
				http.StatusInternalServerError,
				protocol.ErrorResponse{Error: "failed to generate address"},
			)
			return
		}

		encryptedPk, err := server.encryptor.Encrypt([]byte(pk))
		if err != nil {
			c.JSON(
				http.StatusInternalServerError,
				protocol.ErrorResponse{Error: "failed to encrypt private key"},
			)
			return
		}

		err = server.storage.CreateAddress(ctx, addr, encryptedPk, req.Blockchain)
		if err != nil {
			c.JSON(
				http.StatusInternalServerError,
				protocol.ErrorResponse{Error: "failed to save address"},
			)
			return
		}

		orderID := uuid.New().String()
		expiredAt := time.Now().Add(server.orderExpiration)
		err = server.storage.CreateOrder(
			ctx,
			orderID,
			req.Blockchain,
			req.TokenAddress,
			addr,
			req.Amount,
			expiredAt,
		)
		if err != nil {
			server.logger.Errorf("Failed to create order: %v", err)
			c.JSON(
				http.StatusInternalServerError,
				protocol.ErrorResponse{Error: "failed to save order"},
			)
			return
		}

		c.JSON(http.StatusOK, protocol.OrderResponse{
			OrderID:      orderID,
			Blockchain:   req.Blockchain,
			TokenAddress: req.TokenAddress,
			Amount:       req.Amount,
			Address:      addr,
			Paid:         big.NewInt(0),
			Status:       string(types.OrderStatusPending),
			ExpiredAt:    expiredAt.Unix(),
		})
	}
}

func (server *Server) getOrderHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(server.ctx, time.Second*10)
		defer cancel()

		var req protocol.GetOrderRequest
		err := c.ShouldBindBodyWith(&req, binding.JSON)
		if err != nil {
			c.JSON(
				http.StatusBadRequest,
				protocol.ErrorResponse{Error: "failed to parse request body"},
			)
			return
		}

		order, err := server.storage.GetOrder(ctx, req.OrderID)
		if err != nil {
			server.logger.Errorf("Failed to get order: %v", err)
			c.JSON(
				http.StatusInternalServerError,
				protocol.ErrorResponse{Error: "failed to get order"},
			)
			return
		}

		c.JSON(http.StatusOK, protocol.OrderResponse{
			OrderID:      order.ID,
			Blockchain:   order.Chain,
			TokenAddress: order.Token,
			Amount:       order.Amount,
			Address:      order.Address,
			Paid:         order.Paid,
			Status:       string(order.Status),
			ExpiredAt:    order.ExpiredAt.Unix(),
		})
	}
}

func (server *Server) deleteOrderHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(server.ctx, time.Second*10)
		defer cancel()

		var req protocol.DeleteOrderRequest
		err := c.ShouldBindBodyWith(&req, binding.JSON)
		if err != nil {
			c.JSON(
				http.StatusBadRequest,
				protocol.ErrorResponse{Error: "failed to parse request body"},
			)
			return
		}

		updated, err := server.storage.DeleteOrder(ctx, req.OrderID)
		if err != nil {
			server.logger.Errorf("Failed to delete order: %v", err)
			c.JSON(
				http.StatusInternalServerError,
				protocol.ErrorResponse{Error: "failed to delete order"},
			)
			return
		}

		c.JSON(http.StatusOK, protocol.DeleteOrderResponse{Success: updated})
	}
}

func (server *Server) getTokensHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json", server.chainsInfo)
	}
}
