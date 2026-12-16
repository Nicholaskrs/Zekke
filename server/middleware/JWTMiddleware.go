package middleware

import (
	"net/http"
	"strings"
	"template-go/base/auth"
	"template-go/base/constants"
	"template-go/util/config"

	"github.com/gin-gonic/gin"
)

const bearerSchema = "Bearer "

// bearerToken extracts the token from the Authorization cookie or header. It returns
// false when both are missing or the value does not use the Bearer scheme.
func bearerToken(c *gin.Context) (string, bool) {
	var authHeader string
	if cookie, err := c.Request.Cookie("Authorization"); err == nil {
		authHeader = cookie.Value
	}
	if authHeader == "" {
		authHeader = c.GetHeader("Authorization")
	}
	if !strings.HasPrefix(authHeader, bearerSchema) {
		return "", false
	}
	token := strings.TrimSpace(authHeader[len(bearerSchema):])
	return token, token != ""
}

func abortUnauthorized(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": http.StatusUnauthorized, "message": message})
}

// AuthorizeJWT accepts only user access tokens.
func AuthorizeJWT(config config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := bearerToken(c)
		if !ok {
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

// AuthorizeAdminJWT accepts only admin access tokens.
func AuthorizeAdminJWT(config config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := bearerToken(c)
		if !ok {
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
