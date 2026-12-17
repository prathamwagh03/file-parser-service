package routes

import (
	"file-parser-service/api/middleware"
	fileRoutes "file-parser-service/api/routes/files"
	healthCheck "file-parser-service/api/routes/health-check"
	"file-parser-service/internal/queue"

	"github.com/gin-gonic/gin"
)

func InitRoutes(repository fileRoutes.Repository, queueClient queue.Queue, uploadDir string) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery(), middleware.RateLimit())

	api := router.Group("/api")
	healthCheck.RegisterHealthCheck(api)

	filesRouterGroup := api.Group("/files")
	fileHandler := fileRoutes.NewHandler(repository, queueClient, uploadDir)
	fileHandler.RegisterFilesRoute(filesRouterGroup)

	return router
}
