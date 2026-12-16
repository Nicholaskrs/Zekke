package routes

import (
	"context"
	"errors"
	"template-go/core"
	"template-go/modules/permission"
	"template-go/modules/user"
	userSvc "template-go/modules/user/svc"
	"template-go/server/middleware"
	"template-go/util/logtrace"

	"github.com/gin-gonic/gin"
)

func registerAdminRoutes(router *gin.Engine, deps *core.HandlerDependencies, credentialGuard gin.HandlerFunc) {
	admin := router.Group("/api/admin")
	user.SetRouterAuthorizeAdmin(admin, deps.UserAdminService, credentialGuard)

	authenticated := admin.Group("", middleware.AuthorizeAdminJWT(deps.Config, adminSessionLookup(deps.UserAdminService)))
	user.SetRouterAuthenticatedAdmin(authenticated, deps.UserAdminService)
	permission.SetRouterAdmin(authenticated, deps.PermissionAdminService)
}

// adminSessionLookup adapts UserAdminService to the admin JWT middleware.
func adminSessionLookup(service userSvc.UserAdminService) middleware.AdminSessionLookup {
	return func(ctx context.Context, adminID int) (string, bool, error) {
		out := service.GetActiveAdminSession(ctx, &userSvc.GetActiveAdminSessionIn{
			Trace:       &logtrace.LogTrace{TraceId: "admin-session"},
			UserAdminId: adminID,
		})
		if !out.Success {
			return "", false, errors.New(out.ErrorMessage)
		}
		return out.PrivilegeGroup, out.IsActive, nil
	}
}
