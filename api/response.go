package api

import (
	"errors"
	"fmt"
	"net/http"
	"template-go/base/constants"
	"template-go/util/logtrace"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Response struct {
	TraceID          string            `json:"trace_id"`
	Message          string            `json:"message"`
	Data             interface{}       `json:"data"`
	Meta             *PaginationMeta   `json:"meta,omitempty"`
	ValidationErrors []ValidationError `json:"errors"`
}

func messagePrefix(module string, messageType constants.MethodType) string {
	if messageType != "" {
		return fmt.Sprintf("%s %s", messageType, module)
	}
	return module
}

// ReturnBindError responds to a request body that could not be bound: 422 with
// field errors when validation failed, 400 when the body itself is malformed.
// The parser's error text is not sent to the client.
func ReturnBindError(c *gin.Context, module string, messageType constants.MethodType, data interface{}, err error, traceID string) {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) == true {
		ReturnValidationError(c, module, messageType, data, ve, traceID)
		return
	}
	c.JSON(http.StatusBadRequest, Response{
		TraceID: traceID,
		Message: fmt.Sprintf("%s failed: invalid request body", messagePrefix(module, messageType)),
	})
}

// ReturnValidationError used to return json response with validation errors
func ReturnValidationError(c *gin.Context, module string, messageType constants.MethodType, data interface{}, err validator.ValidationErrors, traceID string) {
	prefix := messagePrefix(module, messageType)
	c.JSON(http.StatusUnprocessableEntity, Response{
		TraceID:          traceID,
		Message:          fmt.Sprintf("%s failed", prefix),
		ValidationErrors: SetValidationMessage(err, data),
	})
}

// ReturnResponse used to return json response. It will check response status.
// If response status == OK, the it will return data wil http status 200.
// Otherwise, it wull return based on parameter status code and return failed message.
func ReturnResponse(c *gin.Context, module string, messageType constants.MethodType, data interface{}, message string, statusCode int, traceID string) {
	prefix := messagePrefix(module, messageType)
	// A failure without a usable status code must not be sent as 200: gin ignores
	// WriteHeader(0) and would keep the default 200.
	if message != "" && statusCode < http.StatusBadRequest {
		statusCode = http.StatusInternalServerError
	}
	if statusCode == 0 {
		statusCode = http.StatusInternalServerError
	}

	if statusCode == http.StatusOK {
		data := Response{
			TraceID: traceID,
			Message: fmt.Sprintf("%s success", prefix),
			Data:    data,
		}
		c.JSON(http.StatusOK, data)
		return
	}

	c.JSON(statusCode, Response{
		TraceID: traceID,
		Message: fmt.Sprintf("%s failed: %s", prefix, message),
	})

}

// AbortWithMessage stops the request with the standard response body. It is used by
// middleware, which has no module or method to describe.
func AbortWithMessage(c *gin.Context, statusCode int, message string) {
	c.AbortWithStatusJSON(statusCode, Response{
		TraceID: logtrace.GetLogTrace(c).TraceId,
		Message: message,
	})
}
