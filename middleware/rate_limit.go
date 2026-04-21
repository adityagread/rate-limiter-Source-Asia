package middleware

import (
	"log"
	"net/http"

	"ratelimiter/controllers"
	"ratelimiter/models"

	"github.com/gin-gonic/gin"
)

func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip rate limiting for health check
		if c.Request.URL.Path == "/health" {
			c.Next()
			return
		}

		var identifier string
		if c.Request.URL.Path == "/request" && c.Request.Method == "POST" {
			var req models.Request
			if err := c.ShouldBindJSON(&req); err != nil {
				log.Printf("Invalid JSON in middleware: %v", err)
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
				c.Abort()
				return
			}
			identifier = req.UserID
			c.Set("request", req)
		} else {
			identifier = c.ClientIP()
		}

		allowed, err := controllers.IsAllowed(identifier)
		if err != nil {
			log.Printf("Rate limit check error for %s: %v", identifier, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Redis error"})
			c.Abort()
			return
		}

		if !allowed {
			log.Printf("Rate limit exceeded for %s", identifier)
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
			c.Abort()
			return
		}

		c.Next()
	}
}
