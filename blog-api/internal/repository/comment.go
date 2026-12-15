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

// ListAll 管理端全量列表；status < 0 表示不过滤状态
func (r *CommentRepository) ListAll(page, pageSize int, status int16) ([]model.Comment, int64, error) {
	var (
		total int64
		cs    []model.Comment
	)
	tx := r.DB.Model(&model.Comment{})
	if status >= 0 {
		tx = tx.Where("status = ?", status)
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := tx.Order("id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&cs).Error
	return cs, total, err
}

func (r *CommentRepository) UpdateStatus(id uint64, status int16) error {
	return r.DB.Model(&model.Comment{}).Where("id = ?", id).
		Update("status", status).Error
}

func (r *CommentRepository) Delete(id uint64) error {
	return r.DB.Delete(&model.Comment{}, id).Error
}
