package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/microcosm-cc/bluemonday"

	"blog-api/internal/cache"
	"blog-api/internal/model"
	"blog-api/internal/repository"
	"blog-api/internal/search"
)

type PostService struct {
	Repo   *repository.PostRepository
	Search *search.Client
	Cache  *cache.Cache
	Stats  *StatsService
}

const postCacheKeyPrefix = "blog:post:"

// invalidate 写操作后失效相关缓存：文章详情按 slug 精确删除，列表用版本号整体换代
func (s *PostService) invalidate(slugs ...string) {
	if s.Cache == nil {
		return
	}
	ctx := context.Background()
	for _, slug := range slugs {
		if slug != "" {
			s.Cache.Del(ctx, postCacheKeyPrefix+slug)
		}
	}
	s.Cache.BumpListVersion(ctx)
}

// syncSearch 同步搜索索引：已发布进索引，草稿/下架出索引；失败仅记日志
func (s *PostService) syncSearch(p *model.Post, published bool) {
	if s.Search == nil {
		return
	}
	if published {
		s.Search.IndexPost(p)
	} else {
		s.Search.DeletePost(p.ID)
	}
}

// 白名单净化：管理端提交的 content_html 先过滤再落库
// 在 UGC 白名单基础上额外放行 class，以保留富内容标记（如管理端 Mermaid 占位 div.mermaid）。
// 类名不含可执行脚本，风险低；如需更严格可移除 OnElements 行恢复纯 UGC 白名单。
var sanitizer = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowAttrs("class").OnElements(
		"div", "span", "p", "pre", "code", "a", "img",
		"table", "thead", "tbody", "tr", "td", "th",
		"ul", "ol", "li", "blockquote", "h1", "h2", "h3", "h4", "h5", "h6",
	)
	return p
}()

type CreatePostInput struct {
	Title       string   `json:"title"`
	Slug        string   `json:"slug"`
	Summary     string   `json:"summary"`
	ContentMD   string   `json:"content_md"`
	ContentHTML string   `json:"content_html"`
	CoverURL    string   `json:"cover_url"`
	TagNames    []string `json:"tags"`
	Publish     bool     `json:"publish"`
}

func (s *PostService) List(page, pageSize int) ([]model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}
	ctx := context.Background()
	key := fmt.Sprintf("blog:list:v%d:%d:%d", s.Cache.ListVersion(ctx), page, pageSize)
	var hit listCachePayload
	if s.Cache.Get(ctx, key, &hit) {
		return hit.Posts, hit.Total, nil
	}
	posts, total, err := s.Repo.ListPublished(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	s.Cache.Set(ctx, key, listCachePayload{Posts: posts, Total: total})
	return posts, total, nil
}

type listCachePayload struct {
	Posts []model.Post `json:"posts"`
	Total int64        `json:"total"`
}

func (s *PostService) GetBySlug(slug string) (*model.Post, error) {
	ctx := context.Background()
	key := postCacheKeyPrefix + slug

	var p model.Post
	if s.Cache.Get(ctx, key, &p) {
		// 命中缓存：正文走缓存，阅读数取 Redis 实时计数
		p.Views = s.Stats.TrackView(ctx, p.ID, p.Views)
		return &p, nil
	}

	dbPost, err := s.Repo.GetPublishedBySlug(slug)
	if err != nil {
		return nil, err
	}
	dbPost.Views = s.Stats.TrackView(ctx, dbPost.ID, dbPost.Views)
	s.Cache.Set(ctx, key, dbPost)
	return dbPost, nil
}

func (s *PostService) Create(in CreatePostInput) (*model.Post, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Slug) == "" {
		return nil, errors.New("标题和 slug 不能为空")
	}
	p := &model.Post{
		Title:       in.Title,
		Slug:        in.Slug,
		Summary:     in.Summary,
		ContentMD:   in.ContentMD,
		ContentHTML: sanitizer.Sanitize(in.ContentHTML),
		CoverURL:    in.CoverURL,
	}
	if in.Publish {
		p.Status = model.PostStatusPublished
		now := time.Now()
		p.PublishedAt = &now
	}
	for _, name := range in.TagNames {
		t, err := s.Repo.FindOrCreateTag(strings.TrimSpace(name))
		if err != nil {
			return nil, err
		}
		p.Tags = append(p.Tags, t)
	}
	if err := s.Repo.Create(p); err != nil {
		return nil, err
	}
	s.syncSearch(p, in.Publish)
	s.invalidate(p.Slug)
	return p, nil
}

func (s *PostService) AdminList(page, pageSize int, q string, status int16) ([]model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}
	return s.Repo.ListAll(page, pageSize, q, status)
}

func (s *PostService) AdminGet(id uint64) (*model.Post, error) {
	return s.Repo.GetByID(id)
}

func (s *PostService) Update(id uint64, in CreatePostInput) (*model.Post, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Slug) == "" {
		return nil, errors.New("标题和 slug 不能为空")
	}
	p, err := s.Repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	oldSlug := p.Slug
	p.Title = in.Title
	p.Slug = in.Slug
	p.Summary = in.Summary
	p.ContentMD = in.ContentMD
	p.ContentHTML = sanitizer.Sanitize(in.ContentHTML)
	p.CoverURL = in.CoverURL
	if in.Publish {
		p.Status = model.PostStatusPublished
		if p.PublishedAt == nil {
			now := time.Now()
			p.PublishedAt = &now
		}
	} else {
		p.Status = model.PostStatusDraft
	}
	if err := s.Repo.UpdatePost(p); err != nil {
		return nil, err
	}
	tags := make([]model.Tag, 0, len(in.TagNames))
	for _, name := range in.TagNames {
		t, err := s.Repo.FindOrCreateTag(strings.TrimSpace(name))
		if err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	if err := s.Repo.ReplaceTags(p, tags); err != nil {
		return nil, err
	}
	s.syncSearch(p, p.Status == model.PostStatusPublished)
	s.invalidate(oldSlug, p.Slug)
	return p, nil
}

func (s *PostService) Delete(id uint64) error {
	p, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}
	if s.Search != nil {
		s.Search.DeletePost(id)
	}
	if err := s.Repo.Delete(id); err != nil {
		return err
	}
	s.invalidate(p.Slug)
	return nil
}
