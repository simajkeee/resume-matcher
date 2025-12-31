package handlers

import (
	"net"
	"net/http"
	"os"
	"strings"
)

// getIP extracts the client IP address from the request.
// Only trusts X-Forwarded-For header when TRUST_PROXY env var is set to "true".
// This prevents IP spoofing when not behind a trusted reverse proxy.
func getIP(r *http.Request) string {
	// Only trust proxy headers if explicitly configured
	if os.Getenv("TRUST_PROXY") == "true" {
		// Check X-Forwarded-For first (set by most proxies)
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			// Take the first IP (original client), trim whitespace
			ip := strings.TrimSpace(strings.Split(forwarded, ",")[0])
			if isValidIP(ip) {
				return ip
			}
		}
		// Check X-Real-IP (set by nginx)
		if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
			ip := strings.TrimSpace(realIP)
			if isValidIP(ip) {
				return ip
			}
		}
	}

	// Fall back to RemoteAddr, strip port if present
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr // Return as-is if no port
	}
	return ip
}

// isValidIP checks if a string is a valid IP address
func isValidIP(ip string) bool {
	return net.ParseIP(ip) != nil
}
