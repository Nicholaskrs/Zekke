package api

import "testing"

func TestPaginateRequest_GetLimit(t *testing.T) {
	for _, tt := range []struct{ limit, want int }{
		{0, DefaultLimit},
		{-5, DefaultLimit},
		{1, 1},
		{MaxLimit, MaxLimit},
		{MaxLimit + 1, MaxLimit},
	} {
		if got := (&PaginateRequest{Page: 1, Limit: tt.limit}).GetLimit(); got != tt.want {
			t.Errorf("GetLimit() with limit %d = %d, want %d", tt.limit, got, tt.want)
		}
	}
}
