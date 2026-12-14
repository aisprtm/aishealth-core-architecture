package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"simrs-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/microcosm-cc/bluemonday"
)

func GlobalXSSSanitizer() gin.HandlerFunc {
	policy := bluemonday.StrictPolicy()

	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost && c.Request.Method != http.MethodPut && c.Request.Method != http.MethodPatch {
			c.Next()
			return
		}

		contentType := c.GetHeader("Content-Type")
		if !strings.Contains(contentType, "application/json") {
			c.Next()
			return
		}

		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			utils.ResError(c, http.StatusBadRequest, "Failed to read request body", nil)
			c.Abort()
			return
		}

		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		if len(bodyBytes) == 0 {
			c.Next()
			return
		}

		var rawData interface{}
		if err := json.Unmarshal(bodyBytes, &rawData); err != nil {
			c.Next()
			return
		}

		sanitizedData := sanitizeValue(rawData, policy)

		sanitizedBytes, err := json.Marshal(sanitizedData)
		if err != nil {
			utils.ResError(c, http.StatusInternalServerError, "Failed to sanitize JSON payload", nil)
			c.Abort()
			return
		}

		c.Request.Body = io.NopCloser(bytes.NewBuffer(sanitizedBytes))
		c.Request.ContentLength = int64(len(sanitizedBytes))

		c.Next()
	}
}

func sanitizeValue(value interface{}, policy *bluemonday.Policy) interface{} {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case string:
		return policy.Sanitize(v)
	case map[string]interface{}:
		sanitizedMap := make(map[string]interface{})
		for key, val := range v {
			sanitizedMap[key] = sanitizeValue(val, policy)
		}
		return sanitizedMap
	case []interface{}:
		sanitizedSlice := make([]interface{}, len(v))
		for i, val := range v {
			sanitizedSlice[i] = sanitizeValue(val, policy)
		}
		return sanitizedSlice
	default:
		return v
	}
}
