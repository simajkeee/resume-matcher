package middleware

import (
	"sync"
	"time"
)

const (
	maxLoginAttempts = 5               // Lock after 5 failed attempts
	lockoutDuration  = 15 * time.Minute // Lock for 15 minutes
)

// LoginAttempt tracks failed login attempts
type LoginAttempt struct {
	Attempts  int
	LockedAt  time.Time
	LastAttempt time.Time
}

// LoginLockout tracks failed login attempts and implements account lockout
type LoginLockout struct {
	attempts map[string]*LoginAttempt // key: email or IP
	mu       sync.RWMutex
}

// NewLoginLockout creates a new login lockout tracker
func NewLoginLockout() *LoginLockout {
	l := &LoginLockout{
		attempts: make(map[string]*LoginAttempt),
	}
	go l.cleanup()
	return l
}

// IsLocked checks if a key (email or IP) is currently locked out
func (l *LoginLockout) IsLocked(key string) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()

	attempt, exists := l.attempts[key]
	if !exists {
		return false
	}

	// Check if lockout has expired
	if attempt.Attempts >= maxLoginAttempts {
		if time.Since(attempt.LockedAt) < lockoutDuration {
			return true
		}
	}

	return false
}

// RecordFailure records a failed login attempt
// Returns true if the account is now locked
func (l *LoginLockout) RecordFailure(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	attempt, exists := l.attempts[key]
	if !exists {
		attempt = &LoginAttempt{}
		l.attempts[key] = attempt
	}

	// Reset if lockout has expired
	if attempt.Attempts >= maxLoginAttempts && time.Since(attempt.LockedAt) >= lockoutDuration {
		attempt.Attempts = 0
	}

	attempt.Attempts++
	attempt.LastAttempt = time.Now()

	if attempt.Attempts >= maxLoginAttempts {
		attempt.LockedAt = time.Now()
		return true
	}

	return false
}

// RecordSuccess clears failed attempts for a key
func (l *LoginLockout) RecordSuccess(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

// GetRemainingAttempts returns remaining attempts before lockout
func (l *LoginLockout) GetRemainingAttempts(key string) int {
	l.mu.RLock()
	defer l.mu.RUnlock()

	attempt, exists := l.attempts[key]
	if !exists {
		return maxLoginAttempts
	}

	// Reset if lockout has expired
	if attempt.Attempts >= maxLoginAttempts && time.Since(attempt.LockedAt) >= lockoutDuration {
		return maxLoginAttempts
	}

	remaining := maxLoginAttempts - attempt.Attempts
	if remaining < 0 {
		return 0
	}
	return remaining
}

// cleanup removes old entries to prevent memory leaks
func (l *LoginLockout) cleanup() {
	for {
		time.Sleep(1 * time.Hour)
		l.mu.Lock()
		now := time.Now()
		for key, attempt := range l.attempts {
			// Remove entries older than 24 hours
			if now.Sub(attempt.LastAttempt) > 24*time.Hour {
				delete(l.attempts, key)
			}
		}
		l.mu.Unlock()
	}
}
