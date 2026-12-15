package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"blog-api/internal/storage"
)

type UploadHandler struct{ Store *storage.Client }

type presignReq struct {
	Filename    string `json:"filename" binding:"required"`
	ContentType string `json:"content_type"`
}

// Presign 返回预签名直传 URL：浏览器先拿 URL，再 PUT 直传 MinIO，不占用 API 带宽
func (h *UploadHandler) Presign(c *gin.Context) {
	if h.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "对象存储未启用"})
		return
	}
	var req presignReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	key, uploadURL, publicURL, err := h.Store.PresignPut(c.Request.Context(), req.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"key": key, "upload_url": uploadURL, "public_url": publicURL})
}
