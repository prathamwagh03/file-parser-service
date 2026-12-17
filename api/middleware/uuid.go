package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ValidateUUIDv4(param string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param(param))
		if err != nil || id.Version() != 4 {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": param + " must be a UUIDv4"})
			return
		}
		c.Next()
	}
}
