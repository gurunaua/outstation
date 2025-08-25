package middleware

import (
	"time"

	"github.com/JGLTechnologies/gin-rate-limit"
	"github.com/gin-gonic/gin"
)

// KeyFunc returns the client IP as the key for rate limiting
func KeyFunc(c *gin.Context) string {
	return c.ClientIP()
}

// ErrorHandler handles rate limit exceeded errors
func ErrorHandler(c *gin.Context, info ratelimit.Info) {
	c.JSON(429, gin.H{
		"error":   "Too many requests",
		"message": "Rate limit exceeded. Try again in " + time.Until(info.ResetTime).String(),
		"retry_after": time.Until(info.ResetTime).Seconds(),
	})
}

// RateLimiter creates a standard rate limiting middleware (60 requests per minute)
func RateLimiter() gin.HandlerFunc {
	store := ratelimit.InMemoryStore(&ratelimit.InMemoryOptions{
		Rate:  time.Minute, // Per minute
		Limit: 60,          // 60 requests
	})

	return ratelimit.RateLimiter(store, &ratelimit.Options{
		ErrorHandler: ErrorHandler,
		KeyFunc:      KeyFunc,
	})
}

// StrictRateLimiter creates a stricter rate limiting for sensitive endpoints (10 requests per minute)
func StrictRateLimiter() gin.HandlerFunc {
	store := ratelimit.InMemoryStore(&ratelimit.InMemoryOptions{
		Rate:  time.Minute, // Per minute
		Limit: 10,          // 10 requests
	})

	return ratelimit.RateLimiter(store, &ratelimit.Options{
		ErrorHandler: ErrorHandler,
		KeyFunc:      KeyFunc,
	})
}

// CustomRateLimiter allows custom rate limiting configuration
func CustomRateLimiter(requestsPerMinute uint) gin.HandlerFunc {
	store := ratelimit.InMemoryStore(&ratelimit.InMemoryOptions{
		Rate:  time.Minute,
		Limit: requestsPerMinute,
	})

	return ratelimit.RateLimiter(store, &ratelimit.Options{
		ErrorHandler: ErrorHandler,
		KeyFunc:      KeyFunc,
	})
}