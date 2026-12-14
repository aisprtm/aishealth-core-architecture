package utils

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetUserIDFromContext(c *gin.Context) (uuid.UUID, error) {
	userIDVal, exists := c.Get("userID")
	if !exists {
		return uuid.Nil, errors.New("unauthorized: userID not found in context")
	}

	switch v := userIDVal.(type) {
	case string:
		parsedUUID, err := uuid.Parse(v)
		if err != nil {
			return uuid.Nil, fmt.Errorf("server error: invalid UUID format in context (%w)", err)
		}
		return parsedUUID, nil
	case uuid.UUID:
		return v, nil
	default:
		return uuid.Nil, fmt.Errorf("server error: unrecognized userID type (%T), expected UUID string", userIDVal)
	}
}
