package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func CORSMiddleware(allowedOriginsStr string, appEnv string) gin.HandlerFunc {
	allowedOrigins := strings.Split(allowedOriginsStr, ",")

	return func(c *gin.Context) {
		requestOrigin := c.Request.Header.Get("Origin")

		isAllowed := false
		for _, origin := range allowedOrigins {
			if strings.TrimSpace(origin) == requestOrigin {
				isAllowed = true
				break
			}
		}

		if isAllowed {
			c.Writer.Header().Set("Access-Control-Allow-Origin", requestOrigin)
		} else if appEnv != "production" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", strings.TrimSpace(allowedOrigins[0]))
		}

		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, Accept-Language, X-AisHealth-Client")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
