package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestRequirePermission(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("allows request when required permission is present", func(t *testing.T) {
		w := httptest.NewRecorder()
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Set("permissions", []string{"READ_MEDICINE", "MARK_PRESCRIPTION_DONE"})
			c.Next()
		})
		r.GET("/test", RequirePermission("MARK_PRESCRIPTION_DONE"), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", w.Code)
		}
	})

	t.Run("returns blind 404 when actor lacks required permission", func(t *testing.T) {
		w := httptest.NewRecorder()
		r := gin.New()
		actorID := uuid.New().String()
		r.Use(func(c *gin.Context) {
			c.Set("userID", actorID)
			c.Set("permissions", []string{"READ_MEDICINE"})
			c.Next()
		})
		r.GET("/test", RequirePermission("MANAGE_SYSTEM"), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusNotFound {
			t.Fatalf("expected blind mitigation 404 Not Found, got %d", w.Code)
		}
	})
}
