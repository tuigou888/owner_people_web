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

// 管理端：全量列表（含草稿），可按标题模糊搜索；status < 0 表示不过滤状态
func (r *PostRepository) ListAll(page, pageSize int, q string, status int16) ([]model.Post, int64, error) {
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

func (r *PostRepository) Delete(id uint64) error {
	// 先清理多对多关联行，避免删除文章时触发 post_tags 外键约束（fk_post_tags_post）
	if err := r.DB.Exec("DELETE FROM post_tags WHERE post_id = ?", id).Error; err != nil {
		return err
	}
	return r.DB.Delete(&model.Post{}, id).Error
}
