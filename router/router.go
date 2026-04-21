package router

import (
	"ratelimiter/config"
	"ratelimiter/handlers"
	"ratelimiter/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.Use(middleware.RateLimitMiddleware())
	r.Use(middleware.PayloadSizeMiddleware(int64(config.MaxPayload)))

	r.GET("/health", handlers.HandleHealth)
	r.POST("/request", handlers.HandleRequest)
	r.GET("/stats", handlers.HandleStats)
}
