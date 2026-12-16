package middleware

import (
	"net/http"
	"strings"
	"template-go/base/constants"
	"template-go/util/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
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

// validClaims parses the token and returns its claims only if the token is valid.
func validClaims(config config.Config, tokenString string) (jwt.MapClaims, bool) {
	token, err := JWTAuthService(config).ValidateToken(tokenString)
	if err != nil || token == nil || !token.Valid {
		return nil, false
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	return claims, ok
}

// numericClaim reads a positive integer claim. JSON numbers decode as float64.
func numericClaim(claims jwt.MapClaims, key string) (int, bool) {
	value, ok := claims[key].(float64)
	if !ok || value <= 0 {
		return 0, false
	}
	return int(value), true
}

func AuthorizeJWT(config config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := bearerToken(c)
		if !ok {
			abortUnauthorized(c, "Unauthorized access, Invalid/Missing token")
			return
		}

		claims, ok := validClaims(config, tokenString)
		if !ok {
			abortUnauthorized(c, "Unauthorized access, Invalid token")
			return
		}

		userID, ok := numericClaim(claims, "ID")
		if !ok {
			abortUnauthorized(c, "Unauthorized access, Invalid token")
			return
		}

		// save user's name, role and id
		c.Set(constants.ContextUserID, userID)
		c.Set("fullName", claims["FullName"])
		c.Set("email", claims["Email"])
		c.Set("role", claims["Role"])
		c.Next()
	}
}

func AuthorizeAdminJWT(config config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := bearerToken(c)
		if !ok {
			abortUnauthorized(c, "Unauthorized access, Invalid/Missing token")
			return
		}

		claims, ok := validClaims(config, tokenString)
		if !ok {
			abortUnauthorized(c, "Unauthorized access, Invalid token")
			return
		}

		adminID, ok := numericClaim(claims, "AdminID")
		if !ok {
			abortUnauthorized(c, "Unauthorized access, Invalid token")
			return
		}
		privilegeGroup, _ := claims["PrivilegeGroup"].(string)

		// save user's name, role and id
		c.Set(constants.ContextAdminID, adminID)
		c.Set("fullName", claims["FullName"])
		c.Set("email", claims["Email"])
		c.Set(constants.ContextAdminPrivilegeGroup, privilegeGroup)
		c.Next()
	}
}
