package health

import (
	"net/http"
	"template-go/api"
	apiPublic "template-go/api/public"
	"template-go/base/constants"
	"template-go/modules/health/svc"
	"template-go/util/logtrace"

	"github.com/gin-gonic/gin"
)

type HealthCheckHandler struct {
	HealthCheckService svc.HealthCheckService
}

func NewHealthCheckHandler(
	HealthCheckService svc.HealthCheckService,
) *HealthCheckHandler {
	return &HealthCheckHandler{
		HealthCheckService: HealthCheckService,
	}
}

// TestHealth used to check service by return success.
func (handler *HealthCheckHandler) TestHealth(c *gin.Context) {
	response := &apiPublic.HealthCheckResp{}
	trace := logtrace.GetLogTrace(c)
	request := apiPublic.HealthCheckReq{}
	if err := c.ShouldBind(&request); err != nil {
		api.ReturnBindError(c, "health", constants.MethodGet, &request, err, trace.TraceId)
		return
	}

	// Call service
	healthCheckOut := handler.HealthCheckService.TestHealth(&svc.TestHealthIn{Trace: trace})
	if healthCheckOut.Success == false {
		api.ReturnResponse(c, "health", constants.MethodGet, response, healthCheckOut.ErrorMessage, healthCheckOut.ErrorCode, trace.TraceId)
		return
	}

	health := apiPublic.ParseHealth(healthCheckOut.Health)
	response.Health = health

	// Send response
	api.ReturnResponse(c, "health", constants.MethodGet, response, "", http.StatusOK, trace.TraceId)
}
