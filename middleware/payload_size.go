package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func PayloadSizeMiddleware(maxSize int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxSize {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Payload too large"})
			c.Abort()
			return
		}
		c.Next()
	}
}
