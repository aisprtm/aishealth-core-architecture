package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"simrs-backend/internal/models"
	"simrs-backend/internal/utils"
)

type BranchResolver interface {
	GetBranchByID(ctx context.Context, id uuid.UUID) (*models.ClinicBranch, error)
	GetDefaultBranch(ctx context.Context) (*models.ClinicBranch, error)
}

// BranchTimezoneMiddleware enforces multi-tenant branch sovereignty against X-Branch-ID header spoofing
// and injects the resolved branch IANA timezone into the request context.
func BranchTimezoneMiddleware(resolver BranchResolver) gin.HandlerFunc {
	return func(c *gin.Context) {
		reqCtx := c.Request.Context()
		timezoneName := "Asia/Jakarta"
		var activeBranchID uuid.UUID

		userBranchVal, userHasBranch := c.Get("userBranchID")
		userRoleVal, _ := c.Get("role")
		userRole, _ := userRoleVal.(string)

		isExecutive := userRole == "SUPERADMIN" || userRole == "MANAGER"

		// Operational staff are strictly locked to their JWT-bound branch.
		if userHasBranch && userBranchVal != nil {
			if ubID, ok := userBranchVal.(uuid.UUID); ok && ubID != uuid.Nil {
				activeBranchID = ubID
			}
		}

		// X-Branch-ID override is permitted solely for read-only GET queries by executive roles.
		clientHeaderBranch := c.GetHeader("X-Branch-ID")
		if clientHeaderBranch != "" && isExecutive && c.Request.Method == http.MethodGet {
			if parsedHeaderID, err := uuid.Parse(clientHeaderBranch); err == nil && parsedHeaderID != uuid.Nil {
				activeBranchID = parsedHeaderID
			}
		}

		if activeBranchID == uuid.Nil {
			if defaultBranch, err := resolver.GetDefaultBranch(reqCtx); err == nil && defaultBranch != nil {
				activeBranchID = defaultBranch.ID
				timezoneName = defaultBranch.Timezone
			}
		} else {
			if branch, err := resolver.GetBranchByID(reqCtx, activeBranchID); err == nil && branch != nil {
				timezoneName = branch.Timezone
			}
		}

		loc := utils.GetLocation(timezoneName)

		reqCtx = context.WithValue(reqCtx, "branchLocation", loc)
		reqCtx = context.WithValue(reqCtx, "branchTimezone", timezoneName)
		if activeBranchID != uuid.Nil {
			reqCtx = context.WithValue(reqCtx, "branchID", activeBranchID)
		}
		c.Request = c.Request.WithContext(reqCtx)

		c.Set("branchLocation", loc)
		c.Set("branchTimezone", timezoneName)
		if activeBranchID != uuid.Nil {
			c.Set("branchID", activeBranchID.String())
		}

		c.Next()
	}
}
