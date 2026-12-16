package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RateLimiter limits requests per client IP with a token bucket. It is meant for
// credential endpoints (login, refresh) to slow down password guessing.
type RateLimiter struct {
	limit rate.Limit
	burst int

	mu          sync.Mutex
	clients     map[string]*rateClient
	lastCleanup time.Time
}

type rateClient struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// idleClientTTL is how long an IP's bucket is kept after its last request.
const idleClientTTL = 10 * time.Minute

// NewRateLimiter allows burst requests at once per IP, refilled at one request per every.
func NewRateLimiter(every time.Duration, burst int) *RateLimiter {
	return &RateLimiter{
		limit:       rate.Every(every),
		burst:       burst,
		clients:     make(map[string]*rateClient),
		lastCleanup: time.Now(),
	}
}

func (r *RateLimiter) allow(key string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Drop idle buckets now and then so the map does not grow without bound.
	if now.Sub(r.lastCleanup) > idleClientTTL {
		for k, client := range r.clients {
			if now.Sub(client.lastSeen) > idleClientTTL {
				delete(r.clients, k)
			}
		}
		r.lastCleanup = now
	}

	client, ok := r.clients[key]
	if !ok {
		client = &rateClient{limiter: rate.NewLimiter(r.limit, r.burst)}
		r.clients[key] = client
	}
	client.lastSeen = now
	return client.limiter.AllowN(now, 1)
}

// Middleware rejects requests over the limit with 429.
func (r *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !r.allow(c.ClientIP(), time.Now()) {
			c.Header("Retry-After", "60")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":   http.StatusTooManyRequests,
				"message": "Too many requests, try again later",
			})
			return
		}
		c.Next()
	}
}
