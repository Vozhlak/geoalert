package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

type contextKey string

const RequestIDKey contextKey = "request_id"

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqId := c.GetHeader("X-Request-ID")
		if reqId == "" {
			reqId = newRequestId()
		}

		ctx := context.WithValue(c.Request.Context(), RequestIDKey, reqId)
		c.Request = c.Request.WithContext(ctx)
		c.Writer.Header().Set("X-Request-ID", reqId)
		c.Next()
	}
}

func newRequestId() string {
	b := make([]byte, 16)
	rand.Read(b)

	return hex.EncodeToString(b)
}

// RequestIDFromContext извлекает request_id из контекста (для логгера и логики)
func RequestIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value(RequestIDKey).(string); ok {
		return id
	}

	return ""
}
