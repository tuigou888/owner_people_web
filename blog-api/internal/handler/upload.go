package handler

import (
	"log"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"blog-api/internal/storage"
)

type UploadHandler struct{ Store *storage.Client }

type presignReq struct {
	Filename    string `json:"filename" binding:"required"`
	ContentType string `json:"content_type"`
}

// 媒体库仅用于文章配图：只允许常见图片扩展名与 MIME 类型
var allowedImageExt = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".webp": true, ".bmp": true, ".avif": true,
}

var allowedImageMIME = map[string]bool{
	"image/png": true, "image/jpeg": true, "image/jpg": true, "image/gif": true,
	"image/webp": true, "image/bmp": true, "image/avif": true,
}

// Presign 返回预签名直传 URL：浏览器先拿 URL，再 PUT 直传 MinIO，不占用 API 带宽
func (h *UploadHandler) Presign(c *gin.Context) {
	if h.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "对象存储未启用"})
		return
	}
	var req presignReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 filename 参数"})
		return
	}
	filename := strings.TrimSpace(req.Filename)
	ext := strings.ToLower(path.Ext(filename))
	if ext == "" || !allowedImageExt[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持图片文件（png / jpg / jpeg / gif / webp / bmp / avif）"})
		return
	}
	ct := strings.ToLower(strings.TrimSpace(req.ContentType))
	if ct != "" && !allowedImageMIME[ct] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的图片类型，请上传 png / jpg / jpeg / gif / webp 图片"})
		return
	}
	key, uploadURL, publicURL, err := h.Store.PresignPut(c.Request.Context(), filename)
	if err != nil {
		log.Printf("[upload] presign failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成上传地址失败，请稍后重试"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"key": key, "upload_url": uploadURL, "public_url": publicURL})
}

// List 管理端媒体库：列举已上传对象（按上传时间倒序，最新在前）
func (h *UploadHandler) List(c *gin.Context) {
	if h.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "对象存储未启用"})
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "200"))
	objs, err := h.Store.ListObjects(c.Request.Context(), limit)
	if err != nil {
		respondServiceError(c, err, "", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": objs, "total": len(objs)})
}

// Delete 管理端媒体库：按 key 删除对象（仅限 posts/ 前缀）
func (h *UploadHandler) Delete(c *gin.Context) {
	if h.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "对象存储未启用"})
		return
	}
	key := c.Query("key")
	if key == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 key 参数"})
		return
	}
	if err := h.Store.RemoveObject(c.Request.Context(), key); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
