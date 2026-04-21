package handlers

import (
	"log"
	"net/http"

	"ratelimiter/services"

	"github.com/gin-gonic/gin"
)

func HandleHealth(c *gin.Context) {
	err := services.CheckHealth()
	if err != nil {
		log.Printf("Health check failed: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
		return
	}
	log.Println("Health check passed")
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}
