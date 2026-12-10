package routes

import (
	healthCheck "file-parser-service/api/routes/health-check"

	"github.com/gin-gonic/gin"
)

func New() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	api := router.Group("/api")
	healthCheck.RegisterHealthCheck(api)

	return router
}
