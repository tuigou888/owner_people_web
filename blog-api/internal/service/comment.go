package service

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"

	"blog-api/internal/model"
	"blog-api/internal/repository"
)

type CommentService struct {
	Repo     *repository.CommentRepository
	PostRepo *repository.PostRepository
	Settings *SettingsService
}

// 评论是纯文本：用最严格策略剥掉全部 HTML 标签，杜绝存储型 XSS
var commentSanitizer = bluemonday.StrictPolicy()

// ErrCommentHoneypot 蜜罐命中：handler 据此静默丢弃（返回与成功一致的响应，不做落库）
var ErrCommentHoneypot = errors.New("评论已拦截")

var emailRe = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)

type SubmitCommentInput struct {
	ParentID    uint64 `json:"parent_id"`
	AuthorName  string `json:"author_name"`
	AuthorEmail string `json:"author_email"`
	Website     string `json:"website"` // 蜜罐字段：正常表单不可见，机器人填了就静默丢弃
	Content     string `json:"content"`
}

// Submit 提交评论：validate → 可选限流消费 → 落库。
// consumeLimit 仅在全部校验通过后调用，避免输入错误的正常用户被白白限流。
func (s *CommentService) Submit(slug string, in SubmitCommentInput, consumeLimit func() bool) (*model.Comment, error) {
	// 站点设置关闭评论后，直接拒绝提交（保留已存在的评论展示）
	if s.Settings != nil && !s.Settings.CommentEnabled() {
		return nil, bizErr("站点已关闭评论")
	}
	// 蜜罐命中：静默丢弃（由 handler 返回格式化的成功响应）
	if strings.TrimSpace(in.Website) != "" {
		return nil, ErrCommentHoneypot
	}
	// 昵称净化：剥掉全部 HTML 标签后再校验，避免存储型 XSS / 脏数据
	name := strings.TrimSpace(commentSanitizer.Sanitize(strings.TrimSpace(in.AuthorName)))
	if name == "" || utf8.RuneCountInString(name) > 32 {
		return nil, bizErr("昵称必填且不超过 32 字")
	}
	email := strings.TrimSpace(in.AuthorEmail)
	if email != "" {
		if len([]rune(email)) > 128 || !emailRe.MatchString(email) {
			return nil, bizErr("邮箱格式不正确")
		}
	}
	content := strings.TrimSpace(in.Content)
	if content == "" || utf8.RuneCountInString(content) > 1000 {
		return nil, bizErr("评论内容必填且不超过 1000 字")
	}
	p, err := s.PostRepo.GetPublishedBySlug(slug)
	if err != nil {
		return nil, bizStatusErr(404, "文章不存在")
	}
	if in.ParentID != 0 {
		parent, err := s.Repo.GetByID(in.ParentID)
		if err != nil || parent.PostID != p.ID {
			return nil, bizErr("回复的评论不存在")
		}
	}
	if consumeLimit != nil && !consumeLimit() {
		return nil, bizStatusErr(429, "操作太频繁，请稍后再试")
	}
	c := &model.Comment{
		PostID:      p.ID,
		ParentID:    in.ParentID,
		AuthorName:  name,
		AuthorEmail: email,
		Content:     commentSanitizer.Sanitize(content),
		Status:      model.CommentStatusPending,
	}
	if err := s.Repo.Create(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *CommentService) ListApproved(slug string) ([]model.Comment, error) {
	p, err := s.PostRepo.GetPublishedBySlug(slug)
	if err != nil {
		return nil, bizStatusErr(404, "文章不存在")
	}
	return s.Repo.ListApproved(p.ID)
}

func (s *CommentService) AdminList(page, pageSize int, status int16, q string) ([]repository.AdminComment, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}
	return s.Repo.ListAll(page, pageSize, status, q)
}

// AdminCounts 各状态评论数量（待审核/已通过/已拒绝/全部）
func (s *CommentService) AdminCounts() (map[int16]int64, error) {
	return s.Repo.CountByStatus()
}

func (s *CommentService) Review(id uint64, status int16) error {
	if status != model.CommentStatusApproved && status != model.CommentStatusRejected {
		return bizErr("状态只能为 1（通过）或 2（拒绝）")
	}
	return s.Repo.UpdateStatus(id, status)
}

// ReviewMany 批量审核
func (s *CommentService) ReviewMany(ids []uint64, status int16) (int64, error) {
	if status != model.CommentStatusApproved && status != model.CommentStatusRejected {
		return 0, bizErr("状态只能为 1（通过）或 2（拒绝）")
	}
	if len(ids) == 0 {
		return 0, bizErr("请选择要处理的评论")
	}
	return s.Repo.UpdateStatusMany(ids, status)
}

func (s *CommentService) Delete(id uint64) error {
	return s.Repo.Delete(id)
}

// DeleteMany 批量删除
func (s *CommentService) DeleteMany(ids []uint64) (int64, error) {
	if len(ids) == 0 {
		return 0, bizErr("请选择要删除的评论")
	}
	return s.Repo.DeleteMany(ids)
}
