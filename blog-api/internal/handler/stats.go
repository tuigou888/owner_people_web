package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"blog-api/internal/service"
)

type StatsHandler struct{ Svc *service.StatsService }

// Overview 管理端统计看板
func (h *StatsHandler) Overview(c *gin.Context) {
	o, err := h.Svc.Overview(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": o})
}
