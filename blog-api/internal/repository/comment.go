package repository

import (
	"gorm.io/gorm"

	"blog-api/internal/model"
)

type CommentRepository struct{ DB *gorm.DB }

func (r *CommentRepository) Create(c *model.Comment) error {
	return r.DB.Create(c).Error
}

func (r *CommentRepository) ListApproved(postID uint64) ([]model.Comment, error) {
	var cs []model.Comment
	err := r.DB.Where("post_id = ? AND status = ?", postID, model.CommentStatusApproved).
		Order("id ASC").Find(&cs).Error
	return cs, err
}

// AdminComment 评论行 + 所属文章信息（LEFT JOIN，文章可能已被删除）
type AdminComment struct {
	model.Comment
	PostTitle string `json:"post_title"`
	PostSlug  string `json:"post_slug"`
}

// ListAll 管理端全量列表（带所属文章标题/slug）；status < 0 表示不过滤状态；q 按作者/邮箱/内容模糊搜索
func (r *CommentRepository) ListAll(page, pageSize int, status int16, q string) ([]AdminComment, int64, error) {
	var (
		total int64
		cs    []AdminComment
	)
	tx := r.DB.Table("comments").
		Select("comments.*, posts.title AS post_title, posts.slug AS post_slug").
		Joins("LEFT JOIN posts ON posts.id = comments.post_id")
	if status >= 0 {
		tx = tx.Where("comments.status = ?", status)
	}
	if q != "" {
		like := "%" + q + "%"
		tx = tx.Where(
			"comments.author_name ILIKE ? OR comments.author_email ILIKE ? OR comments.content ILIKE ?",
			like, like, like,
		)
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := tx.Order("comments.id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Scan(&cs).Error
	return cs, total, err
}

// CountByStatus 按状态统计评论数量（看板与筛选页签角标用）
func (r *CommentRepository) CountByStatus() (map[int16]int64, error) {
	var rows []struct {
		Status int16
		Count  int64
	}
	err := r.DB.Model(&model.Comment{}).
		Select("status, COUNT(*) AS count").
		Group("status").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := map[int16]int64{}
	for _, row := range rows {
		out[row.Status] = row.Count
	}
	return out, nil
}

func (r *CommentRepository) UpdateStatus(id uint64, status int16) error {
	return r.DB.Model(&model.Comment{}).Where("id = ?", id).
		Update("status", status).Error
}

// UpdateStatusMany 批量审核（在事务内逐条更新）
func (r *CommentRepository) UpdateStatusMany(ids []uint64, status int16) (int64, error) {
	res := r.DB.Model(&model.Comment{}).Where("id IN ?", ids).Update("status", status)
	return res.RowsAffected, res.Error
}

func (r *CommentRepository) Delete(id uint64) error {
	return r.DB.Delete(&model.Comment{}, id).Error
}

// DeleteMany 批量删除评论
func (r *CommentRepository) DeleteMany(ids []uint64) (int64, error) {
	res := r.DB.Delete(&model.Comment{}, ids)
	return res.RowsAffected, res.Error
}
