package service

import (
	"context"

	"gorm.io/gorm"

	"blog-api/internal/model"
)

// SiteOverview 主页展示用的站点概览：全部来自真实数据，不做任何估算
type SiteOverview struct {
	PostsTotal int64        `json:"posts_total"`
	ViewsTotal int64        `json:"views_total"`
	TagsTotal  int64        `json:"tags_total"`
	Latest     []model.Post `json:"latest"`
}

type SiteService struct{ DB *gorm.DB }

func NewSiteService(db *gorm.DB) *SiteService { return &SiteService{DB: db} }

func (s *SiteService) Overview(ctx context.Context) (*SiteOverview, error) {
	db := s.DB.WithContext(ctx)
	o := &SiteOverview{Latest: []model.Post{}}

	if err := db.Model(&model.Post{}).
		Where("status = ?", model.PostStatusPublished).
		Count(&o.PostsTotal).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.Post{}).
		Where("status = ?", model.PostStatusPublished).
		Select("COALESCE(SUM(views), 0)").Scan(&o.ViewsTotal).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.Tag{}).Count(&o.TagsTotal).Error; err != nil {
		return nil, err
	}
	// 只取主页需要的字段，避免把正文全文带进响应
	if err := db.Preload("Tags").
		Select("id, title, slug, summary, views, published_at").
		Where("status = ?", model.PostStatusPublished).
		Order("published_at DESC, id DESC").
		Limit(5).Find(&o.Latest).Error; err != nil {
		return nil, err
	}
	return o, nil
}
