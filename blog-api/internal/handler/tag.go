package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"blog-api/internal/repository"
	"blog-api/internal/service"
)

type TagHandler struct{ Svc *service.PostService }

// AdminList 管理端：标签列表（含引用文章数，按引用数降序）
func (h *TagHandler) AdminList(c *gin.Context) {
	tags, err := h.Svc.AdminTags()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tags})
}

type createTagReq struct {
	Name string `json:"name" binding:"required"`
}

// Create 管理端：新建标签
func (h *TagHandler) Create(c *gin.Context) {
	var req createTagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "标签名称不能为空"})
		return
	}
	tag, err := h.Svc.CreateTag(req.Name)
	if err != nil {
		if errors.Is(err, repository.ErrTagExists) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": tag})
}

// Delete 管理端：删除标签（同时从所有文章上摘除）
func (h *TagHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法 ID"})
		return
	}
	if err := h.Svc.DeleteTag(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
