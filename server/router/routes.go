package routes

import (
	"template-go/core"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, deps *core.HandlerDependencies) {
	router.RedirectTrailingSlash = true

	registerPublicRoutes(router, deps)
	registerAdminRoutes(router, deps)
	registerInternalRoutes(router, deps)

	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"error": 404, "message": "API Not found"})
	})
}
