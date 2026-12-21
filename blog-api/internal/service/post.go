package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"gorm.io/gorm"

	"blog-api/internal/cache"
	"blog-api/internal/model"
	"blog-api/internal/repository"
	"blog-api/internal/search"
)

type PostService struct {
	Repo    *repository.PostRepository
	TagRepo *repository.TagRepository
	Search  *search.Client
	Cache   *cache.Cache
	Stats   *StatsService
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

// UpdatePostInput 更新文章输入：指针字段区分「未提交」与「提交空值」。
// 未提交（nil）的字段保持原值，提交的字段才更新；这样部分更新不会误清空正文/标签/状态。
type UpdatePostInput struct {
	Title       *string   `json:"title"`
	Slug        *string   `json:"slug"`
	Summary     *string   `json:"summary"`
	ContentMD   *string   `json:"content_md"`
	ContentHTML *string   `json:"content_html"`
	CoverURL    *string   `json:"cover_url"`
	TagNames    *[]string `json:"tags"`
	Publish     *bool     `json:"publish"`
}

// validateSlug 校验 slug 合法性：允许中文等常见字符，拒绝路径分隔/穿越与控制字符
func validateSlug(slug string) error {
	if slug == "" {
		return bizErr("标题和 slug 不能为空")
	}
	if len([]rune(slug)) > 128 {
		return bizErr("slug 不能超过 128 个字符")
	}
	if strings.Contains(slug, "..") {
		return bizErr("slug 不能包含 ..")
	}
	for _, r := range slug {
		if r == '/' || r == '\\' || r == '?' || r == '#' || r == '%' || r <= 0x20 || r == 0x7f {
			return bizErr("slug 不能包含空格、斜杠或特殊字符")
		}
	}
	return nil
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
	title := strings.TrimSpace(in.Title)
	slug := strings.TrimSpace(in.Slug)
	if title == "" || slug == "" {
		return nil, bizErr("标题和 slug 不能为空")
	}
	if err := validateSlug(slug); err != nil {
		return nil, err
	}
	p := &model.Post{
		Title:       title,
		Slug:        slug,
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

func (s *PostService) AdminList(page, pageSize int, q string, status int16, tag string) ([]model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}
	return s.Repo.ListAll(page, pageSize, q, status, tag)
}

// SetStatus 管理端快捷发布/下架：只改状态，不动正文（首次发布时补记发布时间）
func (s *PostService) SetStatus(id uint64, publish bool) (*model.Post, error) {
	p, err := s.Repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if publish {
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
	s.syncSearch(p, publish)
	s.invalidate(p.Slug)
	return p, nil
}

// AdminTags 标签列表（含引用文章数）
func (s *PostService) AdminTags() ([]repository.TagWithCount, error) {
	return s.TagRepo.ListWithCounts()
}

// CreateTag 管理端新建标签：名称去首尾空白，空名/超长拒绝，重名返回 ErrTagExists
func (s *PostService) CreateTag(name string) (*model.Tag, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, bizErr("标签名称不能为空")
	}
	if len([]rune(name)) > 64 {
		return nil, bizErr("标签名称不能超过 64 个字符")
	}
	return s.TagRepo.Create(name)
}

// DeleteTag 删除标签：先记录受影响文章的 slug 用于缓存失效，再清理关联并删除
func (s *PostService) DeleteTag(id uint64) error {
	slugs, err := s.TagRepo.SlugsByTag(id)
	if err != nil {
		return err
	}
	if err := s.TagRepo.Delete(id); err != nil {
		return err
	}
	if s.Cache != nil {
		ctx := context.Background()
		for _, slug := range slugs {
			s.Cache.Del(ctx, postCacheKeyPrefix+slug)
		}
		s.Cache.BumpListVersion(ctx)
	}
	return nil
}

func (s *PostService) AdminGet(id uint64) (*model.Post, error) {
	return s.Repo.GetByID(id)
}

func (s *PostService) Update(id uint64, in UpdatePostInput) (*model.Post, error) {
	// 先校验显式提交的字段，再读取文章，避免无效请求产生副作用
	if in.Title != nil {
		if strings.TrimSpace(*in.Title) == "" {
			return nil, bizErr("标题不能为空")
		}
	}
	if in.Slug != nil {
		if err := validateSlug(strings.TrimSpace(*in.Slug)); err != nil {
			return nil, err
		}
	}
	p, err := s.Repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	oldSlug := p.Slug
	if in.Title != nil {
		p.Title = strings.TrimSpace(*in.Title)
	}
	if in.Slug != nil {
		p.Slug = strings.TrimSpace(*in.Slug)
	}
	if in.Summary != nil {
		p.Summary = *in.Summary
	}
	if in.ContentMD != nil {
		p.ContentMD = *in.ContentMD
	}
	if in.ContentHTML != nil {
		p.ContentHTML = sanitizer.Sanitize(*in.ContentHTML)
	}
	if in.CoverURL != nil {
		p.CoverURL = *in.CoverURL
	}
	if in.Publish != nil {
		if *in.Publish {
			p.Status = model.PostStatusPublished
			if p.PublishedAt == nil {
				now := time.Now()
				p.PublishedAt = &now
			}
		} else {
			p.Status = model.PostStatusDraft
		}
	}
	if err := s.Repo.UpdatePost(p); err != nil {
		return nil, err
	}
	// 只有显式提交了 tags 才替换标签，未提交时保留原有标签
	if in.TagNames != nil {
		tags := make([]model.Tag, 0, len(*in.TagNames))
		for _, name := range *in.TagNames {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			t, err := s.Repo.FindOrCreateTag(name)
			if err != nil {
				return nil, err
			}
			tags = append(tags, t)
		}
		if err := s.Repo.ReplaceTags(p, tags); err != nil {
			return nil, err
		}
		p.Tags = tags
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

// TrashList 回收站列表
func (s *PostService) TrashList(page, pageSize int, q string) ([]model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}
	return s.Repo.ListTrash(page, pageSize, q)
}

// Restore 从回收站恢复文章；恢复后若仍为已发布状态，重新写入搜索索引
func (s *PostService) Restore(id uint64) (*model.Post, error) {
	p, err := s.Repo.GetIncludingDeleted(id)
	if err != nil {
		return nil, err
	}
	if !p.DeletedAt.Valid {
		return p, nil // 不在回收站，幂等返回
	}
	if err := s.Repo.Restore(id); err != nil {
		return nil, err
	}
	p.DeletedAt = gorm.DeletedAt{}
	s.syncSearch(p, p.Status == model.PostStatusPublished)
	s.invalidate(p.Slug)
	return p, nil
}

// Purge 永久删除回收站中的文章：清理关联后从数据库彻底删除，并失效缓存和搜索索引
func (s *PostService) Purge(id uint64) error {
	p, err := s.Repo.GetIncludingDeleted(id)
	if err != nil {
		return err
	}
	if s.Search != nil {
		s.Search.DeletePost(id)
	}
	if err := s.Repo.Purge(id); err != nil {
		return err
	}
	s.invalidate(p.Slug)
	return nil
}

// PurgeAllTrash 清空回收站：逐篇永久删除并失效缓存，返回删除数量
func (s *PostService) PurgeAllTrash() (int, error) {
	posts, _, err := s.Repo.ListTrash(1, 1000, "")
	if err != nil {
		return 0, err
	}
	count := 0
	for i := range posts {
		if err := s.Repo.Purge(posts[i].ID); err != nil {
			return count, err
		}
		if s.Search != nil {
			s.Search.DeletePost(posts[i].ID)
		}
		s.invalidate(posts[i].Slug)
		count++
	}
	return count, nil
}
