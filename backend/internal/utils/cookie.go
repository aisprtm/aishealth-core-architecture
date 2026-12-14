package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetAuthCookie(c *gin.Context, token string, isProduction bool) {
	maxAge := 86400
	c.SetSameSite(http.SameSiteNoneMode)
	c.SetCookie(
		"auth_token",
		token,
		maxAge,
		"/",
		"",
		true,
		true,
	)
}

func ClearAuthCookie(c *gin.Context, isProduction bool) {
	c.SetSameSite(http.SameSiteNoneMode)
	c.SetCookie("auth_token", "", -1, "/", "", true, true)
}

func SetWorkstationCookie(c *gin.Context, locationID string) {
	maxAge := 315360000
	c.SetSameSite(http.SameSiteNoneMode)
	c.SetCookie(
		"workstation_location_id",
		locationID,
		maxAge,
		"/",
		"",
		true,
		true,
	)
}

func ClearWorkstationCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteNoneMode)
	c.SetCookie("workstation_location_id", "", -1, "/", "", true, true)
}
