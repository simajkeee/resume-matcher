package middleware

import (
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// IPRateLimiter is a rate limiter that limits requests based on IP address
type IPRateLimiter struct {
	ips map[string]*rate.Limiter
	mu  *sync.RWMutex
	r   rate.Limit
	b   int
}

// NewIPRateLimiter creates a new IPRateLimiter
func NewIPRateLimiter(r rate.Limit, b int) *IPRateLimiter {
	i := &IPRateLimiter{
		ips: make(map[string]*rate.Limiter),
		mu:  &sync.RWMutex{},
		r:   r,
		b:   b,
	}

	// Clean up old entries periodically
	go i.cleanup()

	return i
}

// AddIP adds an IP to the map
func (i *IPRateLimiter) AddIP(ip string) *rate.Limiter {
	i.mu.Lock()
	defer i.mu.Unlock()

	limiter := rate.NewLimiter(i.r, i.b)
	i.ips[ip] = limiter

	return limiter
}

// GetLimiter returns the rate limiter for the given IP address if it exists
func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	i.mu.RLock()
	limiter, exists := i.ips[ip]
	i.mu.RUnlock()

	if !exists {
		return i.AddIP(ip)
	}

	return limiter
}

// cleanup removes old entries from the map
// In this basic version, we just clear the map every hour to save memory
// A more robust solution would track last access time for each IP
func (i *IPRateLimiter) cleanup() {
	for {
		time.Sleep(1 * time.Hour)
		i.mu.Lock()
		i.ips = make(map[string]*rate.Limiter)
		i.mu.Unlock()
	}
}

// getClientIP extracts the client IP address from the request.
// Only trusts X-Forwarded-For header when TRUST_PROXY env var is set to "true".
func getClientIP(r *http.Request) string {
	if os.Getenv("TRUST_PROXY") == "true" {
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			ip := strings.TrimSpace(strings.Split(forwarded, ",")[0])
			if net.ParseIP(ip) != nil {
				return ip
			}
		}
		if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
			ip := strings.TrimSpace(realIP)
			if net.ParseIP(ip) != nil {
				return ip
			}
		}
	}

	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// RateLimitMiddleware is the middleware function to apply rate limiting
func RateLimitMiddleware(limiter *IPRateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := getClientIP(r)

			l := limiter.GetLimiter(ip)
			if !l.Allow() {
				slog.WarnContext(r.Context(), "rate_limit_exceeded",
					slog.String("client_ip", ip),
					slog.String("path", r.URL.Path),
					slog.String("method", r.Method),
				)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"code":    http.StatusTooManyRequests,
					"message": "Too Many Requests",
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
