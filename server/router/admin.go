package routes

import (
	"context"
	"template-go/base/helpers"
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

	// Admin tokens are trusted for their lifetime on read routes; routes that change
	// accounts or permissions re-check the admin against the database first.
	authenticated := admin.Group("", middleware.AuthorizeAdminJWT(deps.Config))
	requireActiveAdmin := middleware.RequireActiveAdmin(adminSessionLookup(deps.UserAdminService))
	user.SetRouterAuthenticatedAdmin(authenticated, deps.UserAdminService, requireActiveAdmin)
	permission.SetRouterAdmin(authenticated, deps.PermissionAdminService, requireActiveAdmin)
}

// adminSessionLookup adapts UserAdminService to RequireActiveAdmin.
func adminSessionLookup(service userSvc.UserAdminService) middleware.AdminSessionLookup {
	return func(ctx context.Context, adminID int) (string, bool, error) {
		out := service.GetActiveAdminSession(ctx, &userSvc.GetActiveAdminSessionIn{
			Trace:       &logtrace.LogTrace{TraceId: "admin-session"},
			UserAdminId: adminID,
		})
		if out.Success == false {
			return "", false, helpers.Err(out.ErrorMessage)
		}
		return out.PrivilegeGroup, out.IsActive, nil
	}
}
