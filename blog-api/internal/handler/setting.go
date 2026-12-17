package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"blog-api/internal/service"
)

type SettingsHandler struct{ Svc *service.SettingsService }

// Public 读者端读取公开站点设置（站点标题、副标题、页脚、评论开关等）
func (h *SettingsHandler) Public(c *gin.Context) {
	all, err := h.Svc.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": all})
}

// AdminGet 管理端读取全部站点设置
func (h *SettingsHandler) AdminGet(c *gin.Context) {
	all, err := h.Svc.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": all})
}

// AdminUpdate 管理端保存站点设置（部分更新，只提交需要改的键）
func (h *SettingsHandler) AdminUpdate(c *gin.Context) {
	var in map[string]string
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体必须是键值对"})
		return
	}
	all, err := h.Svc.Update(in)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": all})
}
