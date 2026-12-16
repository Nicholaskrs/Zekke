package middleware

import (
	"context"
	"net/http"
	"strings"
	"template-go/api"
	"template-go/base/auth"
	"template-go/base/constants"
	"template-go/util/config"

	"github.com/gin-gonic/gin"
)

const bearerSchema = "Bearer "

// bearerToken extracts the token from the Authorization header. It returns false
// when the header is missing or does not use the Bearer scheme. Cookies are not
// read: browsers attach them to cross-site requests, which would allow CSRF.
func bearerToken(c *gin.Context) (string, bool) {
	authHeader := c.GetHeader("Authorization")
	if strings.HasPrefix(authHeader, bearerSchema) == false {
		return "", false
	}
	token := strings.TrimSpace(authHeader[len(bearerSchema):])
	return token, token != ""
}

func abortUnauthorized(c *gin.Context, message string) {
	api.AbortWithMessage(c, http.StatusUnauthorized, message)
}

// AuthorizeJWT accepts only user access tokens.
func AuthorizeJWT(config config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := bearerToken(c)
		if ok == false {
			abortUnauthorized(c, "Unauthorized access, Invalid/Missing token")
			return
		}

		claims, err := auth.ParseUser(tokenString, config.JwtSecret, config.JwtIssuer)
		if err != nil || claims.ID == 0 {
			abortUnauthorized(c, "Unauthorized access, Invalid token")
			return
		}

		// save user's name, role and id
		c.Set(constants.ContextUserID, int(claims.ID))
		c.Set("fullName", claims.FullName)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// AuthorizeAdminJWT accepts only admin access tokens. It trusts the token's claims
// without a database lookup, so a deleted or demoted admin keeps read access until
// the token expires (constants.AccessTTL). Privileged write routes add
// RequireActiveAdmin, which re-checks the account against the database.
func AuthorizeAdminJWT(config config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := bearerToken(c)
		if ok == false {
			abortUnauthorized(c, "Unauthorized access, Invalid/Missing token")
			return
		}

		claims, err := auth.ParseAdmin(tokenString, config.JwtSecret, config.JwtIssuer)
		if err != nil || claims.AdminID == 0 {
			abortUnauthorized(c, "Unauthorized access, Invalid token")
			return
		}

		// save user's name, role and id
		c.Set(constants.ContextAdminID, int(claims.AdminID))
		c.Set("fullName", claims.FullName)
		c.Set("email", claims.Email)
		c.Set(constants.ContextAdminPrivilegeGroup, claims.PrivilegeGroup)
		c.Next()
	}
}

// AdminSessionLookup returns whether the admin account is still active and its
// current privilege group.
type AdminSessionLookup func(ctx context.Context, adminID int) (privilegeGroup string, active bool, err error)

// RequireActiveAdmin must run after AuthorizeAdminJWT. It checks the database that
// the admin still exists and still has a privilege group, and replaces the token's
// group with the current one, so a deleted or demoted admin cannot use privileged
// routes even while their access token is still valid.
func RequireActiveAdmin(lookup AdminSessionLookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		adminID := c.GetInt(constants.ContextAdminID)
		if adminID == 0 {
			abortUnauthorized(c, "Unauthorized access, Invalid/Missing token")
			return
		}

		privilegeGroup, active, err := lookup(c.Request.Context(), adminID)
		if err != nil {
			api.AbortWithMessage(c, http.StatusInternalServerError, "internal server error")
			return
		}
		if active == false {
			abortUnauthorized(c, "Unauthorized access, account is no longer active")
			return
		}

		c.Set(constants.ContextAdminPrivilegeGroup, privilegeGroup)
		c.Next()
	}
}
