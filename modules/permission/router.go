package permission

import (
	permissionSvc "template-go/modules/permission/svc"

	"github.com/gin-gonic/gin"
)

// SetRouterAdmin registers the permission routes directly on masterGroup
// (/privilege-group/... and /privilege/...). privilegedGuards (e.g.
// middleware.RequireActiveAdmin) run before the routes that change permissions.
func SetRouterAdmin(masterGroup *gin.RouterGroup, permissionAdminService permissionSvc.PermissionAdminService, privilegedGuards ...gin.HandlerFunc) *gin.RouterGroup {
	handler := NewPermissionHandler(permissionAdminService)
	masterGroup.POST("/privilege-group/filter", handler.FilterAdminGroup)
	masterGroup.POST("/privilege/filter", handler.FilterPrivilegeGroupPrivileges)

	privileged := masterGroup.Group("", privilegedGuards...)
	privileged.POST("/privilege-group/create", handler.CreatePrivilegeGroup)
	privileged.POST("/privilege-group/assign", handler.AssignAdminUserToPrivilegeGroup)
	privileged.POST("/privilege/assign", handler.AssignPrivilegeToGroup)
	return masterGroup
}
