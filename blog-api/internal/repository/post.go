package repository

import (
	"gorm.io/gorm"

	"blog-api/internal/model"
)

type PostRepository struct{ DB *gorm.DB }

func (r *PostRepository) ListPublished(page, pageSize int) ([]model.Post, int64, error) {
	var (
		total int64
		posts []model.Post
	)
	q := r.DB.Model(&model.Post{}).Where("status = ?", model.PostStatusPublished)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Preload("Tags").
		Order("published_at DESC, id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&posts).Error
	return posts, total, err
}

func (r *PostRepository) GetPublishedBySlug(slug string) (*model.Post, error) {
	var p model.Post
	err := r.DB.Preload("Tags").
		Where("slug = ? AND status = ?", slug, model.PostStatusPublished).
		First(&p).Error
	return &p, err
}

// ListPublishedAll 全部已发布文章（搜索索引存量回填用）
func (r *PostRepository) ListPublishedAll() ([]model.Post, error) {
	var posts []model.Post
	err := r.DB.Where("status = ?", model.PostStatusPublished).Find(&posts).Error
	return posts, err
}

func (r *PostRepository) Create(p *model.Post) error {
	return r.DB.Create(p).Error
}

func (r *PostRepository) IncrViews(id uint64) error {
	return r.DB.Model(&model.Post{}).Where("id = ?", id).
		UpdateColumn("views", gorm.Expr("views + 1")).Error
}

func (r *PostRepository) FindOrCreateTag(name string) (model.Tag, error) {
	var t model.Tag
	err := r.DB.Where("name = ?", name).
		FirstOrCreate(&t, model.Tag{Name: name, Slug: name}).Error
	return t, err
}

// 管理端：全量列表（含草稿），可按标题模糊搜索、标签名筛选；status < 0 表示不过滤状态
func (r *PostRepository) ListAll(page, pageSize int, q string, status int16, tag string) ([]model.Post, int64, error) {
	var (
		total int64
		posts []model.Post
	)
	tx := r.DB.Model(&model.Post{})
	if q != "" {
		tx = tx.Where("title ILIKE ?", "%"+q+"%")
	}
	if status >= 0 {
		tx = tx.Where("status = ?", status)
	}
	if tag != "" {
		tx = tx.Where(
			"id IN (SELECT pt.post_id FROM post_tags pt JOIN tags t ON t.id = pt.tag_id WHERE t.name = ?)",
			tag,
		)
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := tx.Preload("Tags").Order("id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&posts).Error
	return posts, total, err
}

func (r *PostRepository) GetByID(id uint64) (*model.Post, error) {
	var p model.Post
	err := r.DB.Preload("Tags").First(&p, id).Error
	return &p, err
}

func (r *PostRepository) UpdatePost(p *model.Post) error {
	return r.DB.Omit("Tags").Save(p).Error
}

func (r *PostRepository) ReplaceTags(p *model.Post, tags []model.Tag) error {
	return r.DB.Model(p).Association("Tags").Replace(tags)
}

// Delete 移入回收站（软删除）：只打 deleted_at 标记，可恢复
func (r *PostRepository) Delete(id uint64) error {
	return r.DB.Delete(&model.Post{}, id).Error
}

// Restore 从回收站恢复文章（清空 deleted_at）
func (r *PostRepository) Restore(id uint64) error {
	var p model.Post
	if err := r.DB.Unscoped().First(&p, id).Error; err != nil {
		return err
	}
	return r.DB.Unscoped().Model(&p).Update("deleted_at", nil).Error
}

// Purge 永久删除（回收站内的文章），同时清理多对多关联与评论
func (r *PostRepository) Purge(id uint64) error {
	if err := r.DB.Exec("DELETE FROM post_tags WHERE post_id = ?", id).Error; err != nil {
		return err
	}
	if err := r.DB.Exec("DELETE FROM comments WHERE post_id = ?", id).Error; err != nil {
		return err
	}
	return r.DB.Unscoped().Delete(&model.Post{}, id).Error
}

// ListTrash 回收站列表（仅已软删除文章），按删除时间倒序
func (r *PostRepository) ListTrash(page, pageSize int, q string) ([]model.Post, int64, error) {
	var (
		total int64
		posts []model.Post
	)
	tx := r.DB.Unscoped().Model(&model.Post{}).Where("deleted_at IS NOT NULL")
	if q != "" {
		tx = tx.Where("title ILIKE ?", "%"+q+"%")
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := tx.Preload("Tags").Order("deleted_at DESC, id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&posts).Error
	return posts, total, err
}

// CountTrash 回收站文章数量（看板展示用）
func (r *PostRepository) CountTrash() (int64, error) {
	var n int64
	err := r.DB.Unscoped().Model(&model.Post{}).Where("deleted_at IS NOT NULL").Count(&n).Error
	return n, err
}

// GetIncludingDeleted 按 ID 查询含回收站的文章，用于恢复/彻底删除前的校验
func (r *PostRepository) GetIncludingDeleted(id uint64) (*model.Post, error) {
	var p model.Post
	err := r.DB.Unscoped().Preload("Tags").First(&p, id).Error
	return &p, err
}
