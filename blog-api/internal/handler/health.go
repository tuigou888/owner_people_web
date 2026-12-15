package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type HealthHandler struct {
	DB  *gorm.DB
	RDB *redis.Client
}

func (h *HealthHandler) Check(c *gin.Context) {
	status := http.StatusOK
	detail := gin.H{}
	if err := h.DB.Exec("SELECT 1").Error; err != nil {
		detail["postgres"] = err.Error()
		status = http.StatusServiceUnavailable
	} else {
		detail["postgres"] = "ok"
	}
	if err := h.RDB.Ping(c.Request.Context()).Err(); err != nil {
		detail["redis"] = err.Error()
		status = http.StatusServiceUnavailable
	} else {
		detail["redis"] = "ok"
	}
	c.JSON(status, gin.H{"status": detail})
}
