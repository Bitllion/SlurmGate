package middleware

import (
	"sync"
	"time"

	"slurm-web/server/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

type TokenBucket struct {
	capacity int
	tokens   float64
	lastTime time.Time
	mu       sync.Mutex
}

func newTokenBucket(capacity int) *TokenBucket {
	return &TokenBucket{
		capacity: capacity,
		tokens:   float64(capacity),
		lastTime: time.Now(),
	}
}

func (tb *TokenBucket) allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(tb.lastTime).Seconds()
	tb.tokens += elapsed * float64(tb.capacity) / 60.0
	if tb.tokens > float64(tb.capacity) {
		tb.tokens = float64(tb.capacity)
	}
	tb.lastTime = now
	if tb.tokens >= 1 {
		tb.tokens--
		return true
	}
	return false
}

type RateLimiter struct {
	mu       sync.RWMutex
	buckets  map[string]*TokenBucket
	cleanup  *time.Ticker
	capacity int
}

func NewRateLimiter(capacity int) *RateLimiter {
	rl := &RateLimiter{
		buckets:  make(map[string]*TokenBucket),
		capacity: capacity,
	}
	// Clean up old buckets every 5 minutes
	rl.cleanup = time.NewTicker(5 * time.Minute)
	go func() {
		for range rl.cleanup.C {
			rl.mu.Lock()
			// Reset all expired buckets
			rl.buckets = make(map[string]*TokenBucket)
			rl.mu.Unlock()
		}
	}()
	return rl
}

func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	tb, ok := rl.buckets[key]
	if !ok {
		tb = newTokenBucket(rl.capacity)
		rl.buckets[key] = tb
	}
	rl.mu.Unlock()
	return tb.allow()
}

// LoginLimit returns a middleware that limits by IP for login
func LoginLimit(limiter *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "login:" + c.ClientIP()
		if !limiter.Allow(key) {
			response.Error(c, 429, 429, "too many login attempts, please try again later")
			c.Abort()
			return
		}
		c.Next()
	}
}

// NormalLimit returns middleware that limits by user ID
func NormalLimit(limiter *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("username")
		if userID == "" {
			userID = c.ClientIP()
		}
		key := "api:" + userID
		if !limiter.Allow(key) {
			response.Error(c, 429, 429, "too many requests, please slow down")
			c.Abort()
			return
		}
		c.Next()
	}
}
