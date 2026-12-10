package healthcheck

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterHealthCheck(router *gin.RouterGroup) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}
