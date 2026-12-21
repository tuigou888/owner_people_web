package repository

import (
	"errors"

	"gorm.io/gorm"

	"blog-api/internal/model"
)

type TagRepository struct{ DB *gorm.DB }

// ErrTagExists 同名标签已存在（管理端新建时的业务错误）
var ErrTagExists = errors.New("标签已存在")

// ErrTagNotFound 标签不存在（管理端删除时）
var ErrTagNotFound = errors.New("标签不存在")

// TagWithCount 标签 + 引用它的文章数（管理端标签管理页展示用）
type TagWithCount struct {
	model.Tag
	PostCount int64 `json:"post_count" gorm:"column:post_count"`
}

// ListWithCounts 全部标签，按引用数降序；未被引用的标签也在列（计数 0）
func (r *TagRepository) ListWithCounts() ([]TagWithCount, error) {
	var tags []TagWithCount
	err := r.DB.Model(&model.Tag{}).
		Select("tags.*, (SELECT COUNT(*) FROM post_tags pt WHERE pt.tag_id = tags.id) AS post_count").
		Order("post_count DESC, tags.id ASC").
		Find(&tags).Error
	return tags, err
}

// Create 新建标签：slug 直接取名称（与文章编辑器 FindOrCreateTag 的约定一致）
func (r *TagRepository) Create(name string) (*model.Tag, error) {
	var existing model.Tag
	err := r.DB.Where("name = ?", name).First(&existing).Error
	if err == nil {
		return nil, ErrTagExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	t := &model.Tag{Name: name, Slug: name}
	if err := r.DB.Create(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

// Delete 删除标签并清理它与文章的关联行；标签不存在返回 ErrTagNotFound
func (r *TagRepository) Delete(id uint64) error {
	var t model.Tag
	if err := r.DB.First(&t, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTagNotFound
		}
		return err
	}
	if err := r.DB.Exec("DELETE FROM post_tags WHERE tag_id = ?", id).Error; err != nil {
		return err
	}
	return r.DB.Delete(&model.Tag{}, id).Error
}

// SlugsByTag 找出引用了某标签的文章 slug（删除标签前做缓存失效用）
func (r *TagRepository) SlugsByTag(id uint64) ([]string, error) {
	var slugs []string
	err := r.DB.Model(&model.Post{}).
		Select("posts.slug").
		Joins("JOIN post_tags pt ON pt.post_id = posts.id").
		Where("pt.tag_id = ?", id).
		Scan(&slugs).Error
	return slugs, err
}
