package middleware

import (
	"net/http"
	"runtime/debug"
	"template-go/core/telemetry/logger"
	"template-go/util/logtrace"

	"github.com/gin-gonic/gin"
)

// Recovery turns a panic in any later handler into a logged 500 response, so a
// single bad request cannot drop the connection without a trace.
func Recovery(log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				trace := logtrace.GetLogTrace(c)
				trace.ShouldLogRequest.Store(true)
				log.Error(trace).
					PanicError(rec).
					Str("stack", string(debug.Stack())).
					Msg("recovered from panic")

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"trace_id": trace.TraceId,
					"message":  "internal server error",
				})
			}
		}()
		c.Next()
	}
}
