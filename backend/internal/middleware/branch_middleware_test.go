package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"simrs-backend/internal/models"
)

type stubBranchResolver struct {
	branches map[uuid.UUID]*models.ClinicBranch
	hq       *models.ClinicBranch
}

func (s *stubBranchResolver) GetBranchByID(_ context.Context, id uuid.UUID) (*models.ClinicBranch, error) {
	return s.branches[id], nil
}

func (s *stubBranchResolver) GetDefaultBranch(_ context.Context) (*models.ClinicBranch, error) {
	return s.hq, nil
}

func TestBranchTimezoneMiddlewareAntiSpoofing(t *testing.T) {
	gin.SetMode(gin.TestMode)

	hqID := uuid.Must(uuid.NewV7())
	branchB := uuid.Must(uuid.NewV7())

	resolver := &stubBranchResolver{
		hq: &models.ClinicBranch{
			PrimaryBase: models.PrimaryBase{ID: hqID},
			Timezone:    "Asia/Jakarta",
		},
		branches: map[uuid.UUID]*models.ClinicBranch{
			hqID:    {PrimaryBase: models.PrimaryBase{ID: hqID}, Timezone: "Asia/Jakarta"},
			branchB: {PrimaryBase: models.PrimaryBase{ID: branchB}, Timezone: "Asia/Makassar"},
		},
	}

	t.Run("locks operational staff to JWT branch despite X-Branch-ID spoofing header", func(t *testing.T) {
		w := httptest.NewRecorder()
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Set("userBranchID", hqID)
			c.Set("role", "APOTEKER")
			c.Next()
		})
		r.Use(BranchTimezoneMiddleware(resolver))
		r.GET("/stock", func(c *gin.Context) {
			gotBranch, _ := c.Get("branchID")
			if gotBranch != hqID.String() {
				t.Fatalf("expected locked branch %s, got %v", hqID.String(), gotBranch)
			}
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/stock", nil)
		req.Header.Set("X-Branch-ID", branchB.String())
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", w.Code)
		}
	})

	t.Run("allows executive roles to filter another branch on read-only GET", func(t *testing.T) {
		w := httptest.NewRecorder()
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Set("userBranchID", hqID)
			c.Set("role", "MANAGER")
			c.Next()
		})
		r.Use(BranchTimezoneMiddleware(resolver))
		r.GET("/report", func(c *gin.Context) {
			gotBranch, _ := c.Get("branchID")
			gotTZ, _ := c.Get("branchTimezone")
			if gotBranch != branchB.String() || gotTZ != "Asia/Makassar" {
				t.Fatalf("expected branchB/Asia/Makassar, got %v/%v", gotBranch, gotTZ)
			}
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/report", nil)
		req.Header.Set("X-Branch-ID", branchB.String())
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", w.Code)
		}
	})
}
