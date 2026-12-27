package middlewares

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	redis  *redis.Client
	mu     sync.Mutex
	memory map[string]memBucket
}

type memBucket struct {
	count   int64
	resetAt time.Time
}

// NewRateLimiter creates a Redis-backed rate limiter with an in-memory fallback (for tests/dev).
func NewRateLimiter(rdb *redis.Client) *RateLimiter {
	return &RateLimiter{
		redis:  rdb,
		memory: make(map[string]memBucket),
	}
}

// Limit enforces maxRequests per window keyed by route prefix + client IP (Security #9).
func (rl *RateLimiter) Limit(prefix string, maxRequests int64, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := fmt.Sprintf("rl:%s:%s", prefix, c.ClientIP())
		allowed, err := rl.allow(c.Request.Context(), key, maxRequests, window)
		if err != nil {
			// Fail open on transient cache outage so legitimate users aren't locked out
			c.Next()
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "Terlalu banyak percobaan. Silakan tunggu satu menit lalu coba lagi.",
				},
			})
			return
		}
		c.Next()
	}
}

func (rl *RateLimiter) allow(ctx context.Context, key string, maxRequests int64, window time.Duration) (bool, error) {
	if rl.redis != nil {
		tctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		count, err := rl.redis.Incr(tctx, key).Result()
		if err != nil {
			return rl.allowMemory(key, maxRequests, window), nil
		}
		if count == 1 {
			_ = rl.redis.Expire(tctx, key, window).Err()
		}
		return count <= maxRequests, nil
	}
	return rl.allowMemory(key, maxRequests, window), nil
}

func (rl *RateLimiter) allowMemory(key string, maxRequests int64, window time.Duration) bool {
	now := time.Now()
	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, ok := rl.memory[key]
	if !ok || now.After(b.resetAt) {
		rl.memory[key] = memBucket{count: 1, resetAt: now.Add(window)}
		return true
	}
	b.count++
	rl.memory[key] = b
	return b.count <= maxRequests
}
