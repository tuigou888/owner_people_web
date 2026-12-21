package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"blog-api/internal/service"
)

type SiteHandler struct{ Svc *service.SiteService }

// sitePostSummary 主页最新文章的精简结构：不含正文等大字段
type sitePostSummary struct {
	ID          uint64     `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Summary     string     `json:"summary"`
	Views       int64      `json:"views"`
	PublishedAt *time.Time `json:"published_at"`
}

type siteOverviewDTO struct {
	PostsTotal int64             `json:"posts_total"`
	ViewsTotal int64             `json:"views_total"`
	TagsTotal  int64             `json:"tags_total"`
	Latest     []sitePostSummary `json:"latest"`
}

// Overview 公开接口：主页所需的真实统计数据与最新文章
func (h *SiteHandler) Overview(c *gin.Context) {
	o, err := h.Svc.Overview(c.Request.Context())
	if err != nil {
		respondServiceError(c, err, "", "")
		return
	}
	dto := siteOverviewDTO{
		PostsTotal: o.PostsTotal,
		ViewsTotal: o.ViewsTotal,
		TagsTotal:  o.TagsTotal,
		Latest:     make([]sitePostSummary, 0, len(o.Latest)),
	}
	for _, p := range o.Latest {
		dto.Latest = append(dto.Latest, sitePostSummary{
			ID:          p.ID,
			Title:       p.Title,
			Slug:        p.Slug,
			Summary:     p.Summary,
			Views:       p.Views,
			PublishedAt: p.PublishedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"data": dto})
}
