package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimiter_BlocksAfterBurstPerIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/login", NewRateLimiter(time.Hour, 3).Middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	request := func(ip string) int {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = ip + ":1234"
		router.ServeHTTP(w, req)
		return w.Code
	}

	for i := 0; i < 3; i++ {
		if code := request("10.0.0.1"); code != http.StatusOK {
			t.Fatalf("request %d: status = %d, want 200", i+1, code)
		}
	}
	if code := request("10.0.0.1"); code != http.StatusTooManyRequests {
		t.Fatalf("over the burst: status = %d, want 429", code)
	}
	if code := request("10.0.0.2"); code != http.StatusOK {
		t.Fatalf("another IP: status = %d, want 200", code)
	}
}

func TestRateLimiter_DropsIdleClients(t *testing.T) {
	limiter := NewRateLimiter(time.Hour, 1)
	start := time.Now()
	limiter.allow("10.0.0.1", start)
	limiter.allow("10.0.0.2", start.Add(2*idleClientTTL))
	if _, ok := limiter.clients["10.0.0.1"]; ok == true {
		t.Fatal("idle client was not removed")
	}
}
