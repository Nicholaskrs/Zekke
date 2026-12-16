package user

import (
	userSvc "template-go/modules/user/svc"

	"github.com/gin-gonic/gin"
)

// SetRouterAuthorize registers the unauthenticated credential routes. credentialGuards
// (e.g. a rate limiter) run before login and refresh.
func SetRouterAuthorize(masterGroup *gin.RouterGroup, userService userSvc.UserService, credentialGuards ...gin.HandlerFunc) *gin.RouterGroup {
	handler := NewUserHandler(userService)
	group := masterGroup.Group("/auth")
	{
		group.POST("/login", append(credentialGuards, handler.Login)...)
	}

	// Refresh is authenticated by the refresh token itself, so it must stay reachable
	// after the access token has expired.
	masterGroup.POST("/user/refresh", append(credentialGuards, handler.Refresh)...)

	return group
}

func SetRouterInternal(masterGroup *gin.RouterGroup, userService userSvc.UserService) *gin.RouterGroup {
	handler := NewUserHandler(userService)
	group := masterGroup.Group("/user")
	{
		group.POST("/register", handler.Register)
	}

	return group
}

func SetRouterAuthenticated(masterGroup *gin.RouterGroup, userService userSvc.UserService) *gin.RouterGroup {
	handler := NewUserHandler(userService)
	group := masterGroup.Group("/user")
	{
		group.GET("/profile", handler.GetUserProfile)
		group.POST("/fcm-token/insert", handler.InsertFcmToken)
		group.POST("/fcm-token/delete", handler.DeleteFcmToken)

	}

	return group
}

// SetRouterAuthorizeAdmin registers the unauthenticated admin credential routes.
// credentialGuards (e.g. a rate limiter) run before login and refresh.
func SetRouterAuthorizeAdmin(masterGroup *gin.RouterGroup, userAdminService userSvc.UserAdminService, credentialGuards ...gin.HandlerFunc) *gin.RouterGroup {
	handler := NewUserAdminHandler(userAdminService)
	group := masterGroup.Group("/auth")
	{
		group.POST("/login", append(credentialGuards, handler.Login)...)
	}

	// Refresh is authenticated by the refresh token itself, so it must stay reachable
	// after the access token has expired.
	masterGroup.POST("/user/refresh", append(credentialGuards, handler.Refresh)...)

	return group
}

func SetRouterAuthenticatedAdmin(masterGroup *gin.RouterGroup, userAdminService userSvc.UserAdminService) *gin.RouterGroup {
	handler := NewUserAdminHandler(userAdminService)
	group := masterGroup.Group("/user")
	{

		group.POST("/filter", handler.FilterUser)
		group.DELETE("/user", handler.DeleteUser)
		group.POST("/change-password", handler.ChangePassword)
		group.POST("/register", handler.RegisterNewAdmin)

	}

	return group

}
