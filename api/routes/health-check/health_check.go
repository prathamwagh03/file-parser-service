package healthcheck

import (
	"github.com/gin-gonic/gin"

	healthcheck_handler "file-parser-service/api/routes/health-check/handlers"
)

func RegisterHealthCheck(router *gin.RouterGroup) {
	router.GET("/health", healthcheck_handler.HealthCheckHandler)
}
