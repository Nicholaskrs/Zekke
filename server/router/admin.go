package routes

import (
	"template-go/core"
	"template-go/modules/permission"
	"template-go/modules/user"
	"template-go/server/middleware"

	"github.com/gin-gonic/gin"
)

func registerAdminRoutes(router *gin.Engine, deps *core.HandlerDependencies) {
	admin := router.Group("/api/admin")
	user.SetRouterAuthorizeAdmin(admin, deps.UserAdminService)

	authenticated := admin.Group("", middleware.AuthorizeAdminJWT(deps.Config))
	user.SetRouterAuthenticatedAdmin(authenticated, deps.UserAdminService)
	permission.SetRouterAdmin(authenticated, deps.PermissionAdminService)
}
