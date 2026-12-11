package routes

import (
	"template-go/core"
	"template-go/modules/user"
	"template-go/server/middleware"

	"github.com/gin-gonic/gin"
)

func registerInternalRoutes(router *gin.Engine, deps *core.HandlerDependencies) {
	internal := router.Group("/api-internal/v1", middleware.InternalMiddleware(deps.Config))
	user.SetRouterInternal(internal, deps.UserService)
}
