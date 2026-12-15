package service

import (
	"errors"
	"strings"

	"github.com/microcosm-cc/bluemonday"

	"blog-api/internal/model"
	"blog-api/internal/repository"
)

type CommentService struct {
	Repo     *repository.CommentRepository
	PostRepo *repository.PostRepository
}

// 评论是纯文本：用最严格策略剥掉全部 HTML 标签，杜绝存储型 XSS
var commentSanitizer = bluemonday.StrictPolicy()

type SubmitCommentInput struct {
	ParentID    uint64 `json:"parent_id"`
	AuthorName  string `json:"author_name"`
	AuthorEmail string `json:"author_email"`
	Website     string `json:"website"` // 蜜罐字段：正常表单不可见，机器人填了就丢弃
	Content     string `json:"content"`
}

func (s *CommentService) Submit(slug string, in SubmitCommentInput) (*model.Comment, error) {
	// 蜜罐命中：静默丢弃
	if strings.TrimSpace(in.Website) != "" {
		return nil, errors.New("评论已拦截")
	}
	name := strings.TrimSpace(in.AuthorName)
	if name == "" || len(name) > 32 {
		return nil, errors.New("昵称必填且不超过 32 字")
	}
	content := strings.TrimSpace(in.Content)
	if content == "" || len(content) > 1000 {
		return nil, errors.New("评论内容必填且不超过 1000 字")
	}
	p, err := s.PostRepo.GetPublishedBySlug(slug)
	if err != nil {
		return nil, errors.New("文章不存在")
	}
	c := &model.Comment{
		PostID:      p.ID,
		ParentID:    in.ParentID,
		AuthorName:  name,
		AuthorEmail: strings.TrimSpace(in.AuthorEmail),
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
		return nil, errors.New("文章不存在")
	}
	return s.Repo.ListApproved(p.ID)
}

func (s *CommentService) AdminList(page, pageSize int, status int16) ([]model.Comment, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}
	return s.Repo.ListAll(page, pageSize, status)
}

func (s *CommentService) Review(id uint64, status int16) error {
	if status != model.CommentStatusApproved && status != model.CommentStatusRejected {
		return errors.New("状态只能为 1（通过）或 2（拒绝）")
	}
	return s.Repo.UpdateStatus(id, status)
}

func (s *CommentService) Delete(id uint64) error {
	return s.Repo.Delete(id)
}
