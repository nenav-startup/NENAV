package middleware

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

type rateBucket struct {
	count     int
	resetTime time.Time
}

// RateLimiter provides thread-safe sliding-window per-IP rate limiting.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*rateBucket
	limit   int
	window  time.Duration
}

// NewRateLimiter creates a RateLimiter allowing `limit` requests per `window`.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		buckets: make(map[string]*rateBucket),
		limit:   limit,
		window:  window,
	}
	return rl
}

func clientIPKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

// Middleware enforces the configured rate limit per client IP and route scope.
func (rl *RateLimiter) Middleware(scope string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := scope + ":" + clientIPKey(r)
			now := time.Now()

			rl.mu.Lock()
			b, ok := rl.buckets[key]
			if !ok || now.After(b.resetTime) {
				b = &rateBucket{
					count:     0,
					resetTime: now.Add(rl.window),
				}
				rl.buckets[key] = b
			}
			b.count++
			remaining := rl.limit - b.count
			resetUnix := b.resetTime.Unix()
			exceeded := b.count > rl.limit

			// Opportunistic prune when map grows
			if len(rl.buckets) > 4096 {
				for k, v := range rl.buckets {
					if now.After(v.resetTime) {
						delete(rl.buckets, k)
					}
				}
			}
			rl.mu.Unlock()

			if remaining < 0 {
				remaining = 0
			}
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rl.limit))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
			w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", resetUnix))

			if exceeded {
				retryAfter := int(time.Until(time.Unix(resetUnix, 0)).Seconds())
				if retryAfter < 1 {
					retryAfter = 1
				}
				w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":{"code":"RATE_LIMITED","message":"too many requests, please retry shortly"}}`))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
