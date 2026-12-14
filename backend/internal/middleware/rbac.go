package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"simrs-backend/internal/utils"
)

func RequirePermission(requiredPermission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		permissionsVal, exists := c.Get("permissions")
		if !exists {
			utils.TriggerBlindMitigation(c, "UNAUTHORIZED_PBAC_BYPASS_ATTEMPT", "UNKNOWN", fmt.Sprintf("Attempted access without registered session permissions. Missing: %s", requiredPermission))
			c.Abort()
			return
		}

		var userPermissions []string
		switch v := permissionsVal.(type) {
		case []string:
			userPermissions = v
		case []interface{}:
			userPermissions = make([]string, 0, len(v))
			for _, p := range v {
				if str, ok := p.(string); ok {
					userPermissions = append(userPermissions, str)
				}
			}
		default:
			utils.TriggerBlindMitigation(c, "PBAC_CORRUPTED_CONTEXT_PAYLOAD", "UNKNOWN", "Malformed permissions slice in Gin context")
			c.Abort()
			return
		}

		hasAccess := false
		for _, perm := range userPermissions {
			if perm == requiredPermission {
				hasAccess = true
				break
			}
		}

		if !hasAccess {
			actorID := "UNKNOWN"
			if parsedUUID, err := utils.GetUserIDFromContext(c); err == nil && parsedUUID != uuid.Nil {
				actorID = parsedUUID.String()
			}

			utils.TriggerBlindMitigation(
				c,
				"PBAC_INSUFFICIENT_PRIVILEGE_VIOLATION",
				actorID,
				fmt.Sprintf("Unauthorized privilege invocation attempt. Required permission: %s", requiredPermission),
			)
			c.Abort()
			return
		}

		c.Next()
	}
}
