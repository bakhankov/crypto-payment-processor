package middleware

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"crypto-payment-processor/api/protocol"
	"crypto-payment-processor/crypto"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const signatureHeader = "X-Signature"

func SignatureRequired(sharedKey string, methods []string, logger *logrus.Logger) gin.HandlerFunc {
	if sharedKey == "" {
		logger.Warn("signature middleware disabled, sharedKey is empty")
	}

	methodsToCheck := make(map[string]struct{})
	for _, method := range methods {
		methodsToCheck[method] = struct{}{}
	}

	return func(c *gin.Context) {
		if sharedKey == "" {
			c.Next()
			return
		}
		if _, ok := methodsToCheck[c.Request.Method]; !ok {
			c.Next()
			return
		}

		var requestSignature = c.GetHeader(signatureHeader)
		if requestSignature == "" {
			c.JSON(
				http.StatusBadRequest,
				protocol.ErrorResponse{Error: "missing signature header"},
			)
			return
		}

		var body []byte
		if c.Request.Body != nil {
			requestBody, err := io.ReadAll(c.Request.Body)
			if err != nil {
				c.JSON(
					http.StatusBadRequest,
					protocol.ErrorResponse{Error: "failed to read request body"},
				)
				return
			}

			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
			body, err = readBody(io.NopCloser(bytes.NewBuffer(requestBody)))
			if err != nil {
				c.JSON(
					http.StatusBadRequest,
					protocol.ErrorResponse{Error: "failed to read request body"},
				)
				return
			}
		}

		signatureValid, err := crypto.CheckSignature(requestSignature, sharedKey, body)
		if err != nil {
			c.JSON(
				http.StatusInternalServerError,
				protocol.ErrorResponse{Error: "error checking signature"},
			)
			logger.Errorf("error %v checking signature", err)
			return
		}

		if !signatureValid {
			c.JSON(
				http.StatusUnauthorized,
				protocol.ErrorResponse{Error: "invalid signature"},
			)
			return
		}

		c.Next()
	}
}

func readBody(reader io.Reader) ([]byte, error) {
	buf := new(bytes.Buffer)
	_, err := buf.ReadFrom(reader)
	if err != nil {
		return []byte{}, fmt.Errorf("can't read body: %w", err)
	}

	return buf.Bytes(), nil
}
