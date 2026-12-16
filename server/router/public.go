package routes

import (
	"template-go/core"
	"template-go/modules/health"
	"template-go/modules/user"
	"template-go/server/middleware"

	"github.com/gin-gonic/gin"
)

func registerPublicRoutes(router *gin.Engine, deps *core.HandlerDependencies, credentialGuard gin.HandlerFunc) {
	public := router.Group("/api/v1")
	health.SetRouter(public, deps.HealthCheckService)
	user.SetRouterAuthorize(public, deps.UserService, credentialGuard)

	authenticated := public.Group("", middleware.AuthorizeJWT(deps.Config))
	health.AuthenticatedSetRouter(authenticated, deps.HealthCheckService)
	user.SetRouterAuthenticated(authenticated, deps.UserService)
}
