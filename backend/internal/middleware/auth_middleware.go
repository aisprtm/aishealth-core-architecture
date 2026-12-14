package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"simrs-backend/internal/database"
	"simrs-backend/internal/models"
	"simrs-backend/internal/utils"
)

type RBACFallbackService interface {
	GetPermissionsByUserID(ctx context.Context, userID uuid.UUID) ([]string, error)
}

func EnforceClientFingerprint() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}

		clientHeader := c.GetHeader("X-AisHealth-Client")
		acceptHeader := c.GetHeader("Accept")
		isSSE := acceptHeader == "text/event-stream"
		isWS := c.IsWebsocket() || strings.ToLower(c.GetHeader("Upgrade")) == "websocket"

		if clientHeader != "Enterprise-Web" && !isSSE && !isWS {
			_, strikeCount := utils.SecRegistry.TrackAndEvaluateStrike(c.ClientIP())
			utils.LogSecurityEvent(c.Request.Context(), "INVALID_CLIENT_FINGERPRINT", "UNKNOWN", c.ClientIP(), c.Request.URL.Path, "Missing or invalid X-AisHealth-Client header")
			utils.TarpitActor(c.Request.Context(), strikeCount)
			utils.ResFail(c, http.StatusForbidden, "Access denied: unrecognized client agent", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}

func RequireAuth(db *gorm.DB, jwtSecret []byte, rbacFallback RBACFallbackService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}

		tokenStr, err := c.Cookie("auth_token")
		if (err != nil || tokenStr == "") && (c.IsWebsocket() || strings.ToLower(c.GetHeader("Upgrade")) == "websocket") {
			tokenStr = c.Query("token")
		}

		if tokenStr == "" {
			utils.ResFail(c, http.StatusUnauthorized, "Invalid or unauthenticated session", nil)
			c.Abort()
			return
		}

		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return jwtSecret, nil
		})

		if err != nil || token == nil || !token.Valid {
			_, strikeCount := utils.SecRegistry.TrackAndEvaluateStrike(c.ClientIP())
			utils.LogSecurityEvent(c.Request.Context(), "JWT_TAMPERING_ATTEMPT", "UNKNOWN", c.ClientIP(), c.Request.URL.Path, "Malformed or expired JWT token")
			utils.TarpitActor(c.Request.Context(), strikeCount)
			utils.ResFail(c, http.StatusUnauthorized, "Invalid or expired session token", nil)
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			_, strikeCount := utils.SecRegistry.TrackAndEvaluateStrike(c.ClientIP())
			utils.LogSecurityEvent(c.Request.Context(), "JWT_CLAIMS_INVALID", "UNKNOWN", c.ClientIP(), c.Request.URL.Path, "Failed to parse JWT MapClaims")
			utils.TarpitActor(c.Request.Context(), strikeCount)
			utils.ResFail(c, http.StatusUnauthorized, "Invalid session claims", nil)
			c.Abort()
			return
		}

		if _, expExists := claims["exp"]; !expExists {
			_, strikeCount := utils.SecRegistry.TrackAndEvaluateStrike(c.ClientIP())
			utils.LogSecurityEvent(c.Request.Context(), "JWT_NO_EXPIRATION", "UNKNOWN", c.ClientIP(), c.Request.URL.Path, "Token missing exp claim")
			utils.TarpitActor(c.Request.Context(), strikeCount)
			utils.ResFail(c, http.StatusUnauthorized, "Invalid session expiration", nil)
			c.Abort()
			return
		}

		var userPermissions []string
		var sessionUUIDStr string

		if sessionUUID, uuidExists := claims["session_uuid"].(string); uuidExists {
			sessionUUIDStr = sessionUUID
			var session models.UserSession

			if err := db.WithContext(c.Request.Context()).Select("id").Where("session_uuid = ? AND is_active = ?", sessionUUID, true).First(&session).Error; err != nil {
				utils.ResFail(c, http.StatusUnauthorized, "Session has been revoked remotely; please sign in again", nil)
				c.Abort()
				return
			}

			redisKey := "session:" + sessionUUIDStr + ":permissions"
			permissionsJSON, errCache := database.GetCache(c.Request.Context(), redisKey)

			if errCache == nil && permissionsJSON != "" {
				_ = json.Unmarshal([]byte(permissionsJSON), &userPermissions)
			} else if rbacFallback != nil {
				if subjectStr, subExists := claims["sub"].(string); subExists {
					if userIDUUID, errParse := uuid.Parse(subjectStr); errParse == nil {
						if fallbackPerms, errFallback := rbacFallback.GetPermissionsByUserID(c.Request.Context(), userIDUUID); errFallback == nil {
							userPermissions = fallbackPerms
							if jsonBytes, errMarshal := json.Marshal(userPermissions); errMarshal == nil {
								_ = database.SetCache(c.Request.Context(), redisKey, string(jsonBytes), 24*time.Hour)
							}
						}
					}
				}
			}
		}

		if userPermissions == nil {
			userPermissions = make([]string, 0)
		}

		actorID := "UNKNOWN"
		var actorUUID uuid.UUID
		if sub, ok := claims["sub"].(string); ok {
			actorID = sub
			if parsed, errParse := uuid.Parse(sub); errParse == nil {
				actorUUID = parsed
			}
		}

		var userBranchUUID uuid.UUID
		if bIDVal, exists := claims["branch_id"]; exists && bIDVal != nil {
			if bIDStr, ok := bIDVal.(string); ok && bIDStr != "" {
				if parsedBID, err := uuid.Parse(bIDStr); err == nil && parsedBID != uuid.Nil {
					userBranchUUID = parsedBID
				}
			}
		}

		roleClaim := ""
		if r, ok := claims["role"].(string); ok {
			roleClaim = r
		}

		c.Set("permissions", userPermissions)
		c.Set("userID", actorID)
		c.Set("user_id", actorID)
		c.Set("id", actorID)
		c.Set("userRole", roleClaim)
		c.Set("role", roleClaim)
		c.Set("session_uuid", sessionUUIDStr)

		if userBranchUUID != uuid.Nil {
			c.Set("userBranchID", userBranchUUID)
			c.Set("branch_id", userBranchUUID.String())
		}

		reqCtx := c.Request.Context()
		reqCtx = context.WithValue(reqCtx, "userID", actorID)
		reqCtx = context.WithValue(reqCtx, "permissions", userPermissions)
		reqCtx = context.WithValue(reqCtx, "userRole", roleClaim)

		if actorUUID != uuid.Nil {
			reqCtx = context.WithValue(reqCtx, "userUUID", actorUUID)
		}
		if userBranchUUID != uuid.Nil {
			reqCtx = context.WithValue(reqCtx, "userBranchID", userBranchUUID)
		}
		reqCtx = context.WithValue(reqCtx, "session_uuid", sessionUUIDStr)
		c.Request = c.Request.WithContext(reqCtx)

		c.Next()
	}
}
