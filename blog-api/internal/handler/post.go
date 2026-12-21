package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"blog-api/internal/model"
	"blog-api/internal/service"
)

type PostHandler struct{ Svc *service.PostService }

// publicPostCard 公开列表用的精简文章结构：不含正文与会话内部字段
type publicPostCard struct {
	ID          uint64      `json:"id"`
	Title       string      `json:"title"`
	Slug        string      `json:"slug"`
	Summary     string      `json:"summary"`
	CoverURL    string      `json:"cover_url"`
	Views       int64       `json:"views"`
	PublishedAt *time.Time  `json:"published_at"`
	Tags        []model.Tag `json:"tags"`
}

// publicPostDetail 公开详情结构：只暴露渲染所需字段，隐藏 content_md（仅 html 为空时兜底）、
// status、deleted_at、updated_at 等内部字段
type publicPostDetail struct {
	ID          uint64      `json:"id"`
	Title       string      `json:"title"`
	Slug        string      `json:"slug"`
	Summary     string      `json:"summary"`
	ContentHTML string      `json:"content_html"`
	ContentMD   string      `json:"content_md,omitempty"`
	CoverURL    string      `json:"cover_url"`
	Views       int64       `json:"views"`
	PublishedAt *time.Time  `json:"published_at"`
	Tags        []model.Tag `json:"tags"`
	CreatedAt   time.Time   `json:"created_at"`
}

func toPublicCards(posts []model.Post) []publicPostCard {
	out := make([]publicPostCard, 0, len(posts))
	for _, p := range posts {
		out = append(out, publicPostCard{
			ID:          p.ID,
			Title:       p.Title,
			Slug:        p.Slug,
			Summary:     p.Summary,
			CoverURL:    p.CoverURL,
			Views:       p.Views,
			PublishedAt: p.PublishedAt,
			Tags:        p.Tags,
		})
	}
	return out
}

func toPublicDetail(p *model.Post) publicPostDetail {
	d := publicPostDetail{
		ID:          p.ID,
		Title:       p.Title,
		Slug:        p.Slug,
		Summary:     p.Summary,
		ContentHTML: p.ContentHTML,
		CoverURL:    p.CoverURL,
		Views:       p.Views,
		PublishedAt: p.PublishedAt,
		Tags:        p.Tags,
		CreatedAt:   p.CreatedAt,
	}
	// 正文 HTML 为空时才回退返回 Markdown，避免把原始 Markdown 暴露给所有请求
	if p.ContentHTML == "" {
		d.ContentMD = p.ContentMD
	}
	return d
}

func (h *PostHandler) List(c *gin.Context) {
	page, size := parsePagination(c)
	posts, total, err := h.Svc.List(page, size)
	if err != nil {
		respondServiceError(c, err, "", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toPublicCards(posts), "total": total, "page": page, "page_size": size})
}

func (h *PostHandler) GetBySlug(c *gin.Context) {
	p, err := h.Svc.GetBySlug(c.Param("slug"))
	if err != nil {
		respondServiceError(c, err, "文章不存在", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toPublicDetail(p)})
}

func (h *PostHandler) Create(c *gin.Context) {
	var in service.CreatePostInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数格式不正确"})
		return
	}
	p, err := h.Svc.Create(in)
	if err != nil {
		respondServiceError(c, err, "", "slug 已存在，请更换")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": p})
}

// ---- 管理端 ----

func (h *PostHandler) AdminList(c *gin.Context) {
	page, size := parsePagination(c)
	// status 缺省或非法值一律视为 -1（全部）
	status, _ := strconv.Atoi(c.DefaultQuery("status", "-1"))
	if status != 0 && status != 1 {
		status = -1
	}
	posts, total, err := h.Svc.AdminList(page, size, c.Query("q"), int16(status), c.Query("tag"))
	if err != nil {
		respondServiceError(c, err, "", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": posts, "total": total, "page": page, "page_size": size})
}

func (h *PostHandler) AdminGet(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法 ID"})
		return
	}
	p, err := h.Svc.AdminGet(id)
	if err != nil {
		respondServiceError(c, err, "文章不存在", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

func (h *PostHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法 ID"})
		return
	}
	var in service.UpdatePostInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数格式不正确"})
		return
	}
	p, err := h.Svc.Update(id, in)
	if err != nil {
		respondServiceError(c, err, "文章不存在", "slug 已存在，请更换")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

type setStatusReq struct {
	Publish *bool `json:"publish"`
}

// SetStatus 管理端快捷发布/下架：只改状态，不需要提交全文
func (h *PostHandler) SetStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法 ID"})
		return
	}
	var req setStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数格式不正确，需要 {\"publish\": true|false}"})
		return
	}
	if req.Publish == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 publish 参数（true 发布 / false 下架）"})
		return
	}
	p, err := h.Svc.SetStatus(id, *req.Publish)
	if err != nil {
		respondServiceError(c, err, "文章不存在", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

func (h *PostHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法 ID"})
		return
	}
	if err := h.Svc.Delete(id); err != nil {
		respondServiceError(c, err, "文章不存在", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ---- 回收站 ----

// TrashList 回收站列表（仅已软删除文章）
func (h *PostHandler) TrashList(c *gin.Context) {
	page, size := parsePagination(c)
	posts, total, err := h.Svc.TrashList(page, size, c.Query("q"))
	if err != nil {
		respondServiceError(c, err, "", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": posts, "total": total, "page": page, "page_size": size})
}

// Restore 从回收站恢复
func (h *PostHandler) Restore(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法 ID"})
		return
	}
	p, err := h.Svc.Restore(id)
	if err != nil {
		respondServiceError(c, err, "文章不存在", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

// Purge 永久删除回收站中的文章
func (h *PostHandler) Purge(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法 ID"})
		return
	}
	if err := h.Svc.Purge(id); err != nil {
		respondServiceError(c, err, "文章不存在", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// PurgeAll 清空回收站
func (h *PostHandler) PurgeAll(c *gin.Context) {
	n, err := h.Svc.PurgeAllTrash()
	if err != nil {
		respondServiceError(c, err, "", "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "deleted": n})
}
