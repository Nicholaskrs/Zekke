package middleware

import (
	"net/http"
	"template-go/api"
	"template-go/util/config"

	"github.com/gin-gonic/gin"
)

func InternalMiddleware(config config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKeyConfig := config.ApiKey
		apiKeyHeader := c.GetHeader("X-API-Key")

		if apiKeyHeader == "" || apiKeyHeader != apiKeyConfig {
			api.AbortWithMessage(c, http.StatusUnauthorized, "Unauthorized access, Invalid/Missing token")
			return
		}

		c.Next()
	}
}
