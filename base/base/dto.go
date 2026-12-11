package dto

import (
	"context"
	"errors"
	"net/http"
)

type BaseOut struct {
	Success      bool
	ErrorMessage string
	ErrorCode    int
}

func (b *BaseOut) SetErr(err error) (shouldLog bool) {
	b.Success = false
	switch {
	case errors.Is(err, context.Canceled):
		b.ErrorCode, b.ErrorMessage = 499, "request canceled"
		return false
	case errors.Is(err, context.DeadlineExceeded):
		b.ErrorCode, b.ErrorMessage = http.StatusGatewayTimeout, "request timed out"
		return true
	default:
		b.ErrorCode, b.ErrorMessage = http.StatusInternalServerError, "internal server error"
		return true
	}
}

type PaginateIn struct {
	Limit int
	Page  int
}

func (p *PaginateIn) GetOffset() int {
	// Subtracting 1 from page number because pages usually start at 1, but offsets in SQL start at 0.
	// Then, multiply by the limit to get the offset.
	return (p.Page - 1) * p.Limit
}
