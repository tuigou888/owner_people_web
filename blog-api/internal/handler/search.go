package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"blog-api/internal/search"
)

type SearchHandler struct{ Client *search.Client }

func (h *SearchHandler) Search(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少关键词 q"})
		return
	}
	if h.Client == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "搜索服务未启用"})
		return
	}
	hits, total, err := h.Client.SearchPosts(q, 20)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"q": q, "total": total, "data": hits})
}
