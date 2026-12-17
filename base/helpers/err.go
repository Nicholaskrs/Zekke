package helpers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"template-go/base/dto"
	"template-go/core/telemetry/logger"
	"template-go/util/logtrace"
)

var _ error = (*AppErr)(nil)

type AppErr struct {
	msg     string
	wrapped error
}

func (e *AppErr) Error() string {
	// Wrap has no message of its own, so show only the wrapped error instead of
	// a leading ": ".
	if e.wrapped != nil && e.msg == "" {
		return e.wrapped.Error()
	}
	if e.wrapped != nil {
		return fmt.Sprintf("%s: %s", e.msg, e.wrapped.Error())
	}
	return e.msg
}

func (e *AppErr) Unwrap() error {
	return e.wrapped
}

func Err(msg string) *AppErr {
	return &AppErr{msg: msg}
}

func Wrap(err error) *AppErr {
	return &AppErr{wrapped: err}
}

// HandleErr fills the response error and logs it at a level based on the error type.
func HandleErr(l logger.Logger, trace *logtrace.LogTrace, out *dto.BaseOut, err error, msg string) {
	out.Success = false
	switch {
	case errors.Is(err, context.Canceled):
		out.ErrorCode, out.ErrorMessage = 499, "request canceled"
		l.WarnErr(trace, err).Msg(msg)
	case errors.Is(err, context.DeadlineExceeded):
		out.ErrorCode, out.ErrorMessage = http.StatusGatewayTimeout, "request timed out"
		l.WarnErr(trace, err).Msg(msg)
	case errors.Is(err, sql.ErrNoRows):
		out.ErrorCode, out.ErrorMessage = http.StatusNotFound, "not found"
	default:
		out.ErrorCode, out.ErrorMessage = http.StatusInternalServerError, "internal server error"
		l.ErrorErr(trace, err).Msg(msg)
	}
}
