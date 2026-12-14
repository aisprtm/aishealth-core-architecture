package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"simrs-backend/internal/database"
	"simrs-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

func RateLimiter(maxRequests int64, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database.Rdb == nil {
			c.Next()
			return
		}

		clientIP := c.ClientIP()
		if clientIP == "::1" || clientIP == "127.0.0.1" {
			c.Next()
			return
		}

		routePath := c.FullPath()
		if routePath == "" {
			routePath = c.Request.URL.Path
		}

		key := fmt.Sprintf("rate_limit:%s:%s", clientIP, routePath)

		// Detach from request context so a client abort mid-flight cannot leave keys without a TTL.
		redisCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		total, err := database.Rdb.Incr(redisCtx, key).Result()
		if err != nil {
			c.Next()
			return
		}

		if total == 1 {
			database.Rdb.Expire(redisCtx, key, window)
		} else {
			ttl, _ := database.Rdb.TTL(redisCtx, key).Result()
			if ttl == -1 {
				database.Rdb.Expire(redisCtx, key, window)
			}
		}

		if total > maxRequests {
			utils.ResFail(c, http.StatusTooManyRequests, "Too many requests from your device; please retry shortly", utils.ValidationError{
				"retry_after": fmt.Sprintf("%.0f", window.Seconds()),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
