package handlers

import (
	"log"
	"net/http"

	"ratelimiter/controllers"

	"github.com/gin-gonic/gin"
)

func HandleStats(c *gin.Context) {
	stats, err := controllers.GetStats()
	if err != nil {
		log.Printf("Failed to get stats: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Redis error"})
		return
	}

	log.Println("Stats retrieved")
	c.JSON(http.StatusOK, stats)
}
