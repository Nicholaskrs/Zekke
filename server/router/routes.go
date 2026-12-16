package routes

import (
	"template-go/core"
	"template-go/server/middleware"
	"time"

	"github.com/gin-gonic/gin"
)

// Credential endpoints (login and refresh) allow a burst of credentialBurst requests
// per client IP, then one every credentialRefill.
const (
	credentialBurst  = 10
	credentialRefill = 6 * time.Second
)

func RegisterRoutes(router *gin.Engine, deps *core.HandlerDependencies) {
	router.RedirectTrailingSlash = true

	credentialLimiter := middleware.NewRateLimiter(credentialRefill, credentialBurst).Middleware()

	registerPublicRoutes(router, deps, credentialLimiter)
	registerAdminRoutes(router, deps, credentialLimiter)
	registerInternalRoutes(router, deps)

	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"error": 404, "message": "API Not found"})
	})
}
