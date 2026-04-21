package handlers

import (
	"log"
	"net/http"

	"ratelimiter/controllers"
	"ratelimiter/models"

	"github.com/gin-gonic/gin"
)

func HandleRequest(c *gin.Context) {
	req, exists := c.Get("request")
	if !exists {
		log.Println("Request not found in context")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	request := req.(models.Request)

	// Increment total
	if err := controllers.IncrementTotal(request.UserID); err != nil {
		log.Printf("Failed to increment total for user %s: %v", request.UserID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Redis error"})
		return
	}

	log.Printf("Request processed for user %s", request.UserID)
	c.JSON(http.StatusOK, gin.H{"message": "Request processed", "payload": request.Payload})
}
