package constants

import "github.com/gin-gonic/gin"

// HasPermission checks whether the authenticated Gin context contains the target PBAC permission.
func HasPermission(c *gin.Context, requiredPermission string) bool {
	userPermissionsObj, exists := c.Get("permissions")
	if !exists {
		return false
	}

	permissions, ok := userPermissionsObj.([]string)
	if !ok {
		return false
	}

	for _, p := range permissions {
		if p == requiredPermission {
			return true
		}
	}
	return false
}
