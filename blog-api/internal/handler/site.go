package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"blog-api/internal/service"
)

type SiteHandler struct{ Svc *service.SiteService }

// Overview 公开接口：主页所需的真实统计数据与最新文章
func (h *SiteHandler) Overview(c *gin.Context) {
	o, err := h.Svc.Overview(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": o})
}
