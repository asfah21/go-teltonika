package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status":  "OK",
		"service": "Teltonika AVL Server",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}
