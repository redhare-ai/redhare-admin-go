package httptransport

// rate_limit_middleware.go — Token-bucket rate limiter per client IP.
// Uses Go's standard library rate limiter — no external dependency needed.

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"redhare-admin/app/admin/service/internal/transport/httpx"
	kerrors "redhare-admin/pkg/apperrors"

	"golang.org/x/time/rate"
)

type ipRateLimiter struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
	rate     rate.Limit
	burst    int
}

func newIPRateLimiter(r rate.Limit, burst int) *ipRateLimiter {
	rl := &ipRateLimiter{
		limiters: make(map[string]*rate.Limiter),
		rate:     r,
		burst:    burst,
	}

	// Periodically clean up stale entries to prevent memory leaks.
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			rl.mu.Lock()
			rl.limiters = make(map[string]*rate.Limiter)
			rl.mu.Unlock()
		}
	}()

	return rl
}

func (rl *ipRateLimiter) getLimiter(ip string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, exists := rl.limiters[ip]
	if !exists {
		limiter = rate.NewLimiter(rl.rate, rl.burst)
		rl.limiters[ip] = limiter
	}

	return limiter
}

// newRateLimitMiddleware creates a per-IP token-bucket rate limiter.
// rps = requests per second; burst = max burst size.
func newRateLimitMiddleware(rps float64, burst int) gin.HandlerFunc {
	limiter := newIPRateLimiter(rate.Limit(rps), burst)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !limiter.getLimiter(ip).Allow() {
			httpx.WriteProtoError(c, kerrors.New(
				http.StatusTooManyRequests,
				"RATE_LIMITED",
				"too many requests, please try again later",
			))
			c.Abort()
			return
		}
		c.Next()
	}
}
