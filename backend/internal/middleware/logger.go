package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := uuid.New().String()
		c.Writer.Header().Set("X-Request-ID", rid)
		c.Set("RequestID", rid)
		c.Next()
	}
}

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		c.Next()
		latency := time.Since(start)

		rid, _ := c.Get("RequestID")
		log.Printf("[API] [%s] | %s | %d | %s | %s", rid, c.Request.Method, c.Writer.Status(), path, latency)
	}
}
