package service

import (
	"context"
	"time"

	"blog-api/internal/model"
)

type TrendPoint struct {
	Day string `json:"day"`
	Pv  int64  `json:"pv"`
}

type TopPost struct {
	ID    uint64 `json:"id"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
	Views int64  `json:"views"`
}

type StatsOverview struct {
	Posts struct {
		Total     int64 `json:"total"`
		Published int64 `json:"published"`
		Draft     int64 `json:"draft"`
		Trash     int64 `json:"trash"`
	} `json:"posts"`
	Comments struct {
		Total    int64 `json:"total"`
		Pending  int64 `json:"pending"`
		Rejected int64 `json:"rejected"`
	} `json:"comments"`
	Views struct {
		Total int64 `json:"total"`
		Today int64 `json:"today"`
	} `json:"views"`
	Trend    []TrendPoint `json:"trend"`
	TopPosts []TopPost    `json:"top_posts"`
}

// Overview 聚合统计看板数据：文章/评论计数、总阅读、今日 PV、近 7 天趋势、Top 10
func (s *StatsService) Overview(ctx context.Context) (*StatsOverview, error) {
	o := &StatsOverview{}

	if err := s.DB.Model(&model.Post{}).Count(&o.Posts.Total).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Model(&model.Post{}).Where("status = ?", model.PostStatusPublished).
		Count(&o.Posts.Published).Error; err != nil {
		return nil, err
	}
	o.Posts.Draft = o.Posts.Total - o.Posts.Published

	if err := s.DB.Unscoped().Model(&model.Post{}).Where("deleted_at IS NOT NULL").
		Count(&o.Posts.Trash).Error; err != nil {
		return nil, err
	}

	if err := s.DB.Model(&model.Comment{}).Count(&o.Comments.Total).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Model(&model.Comment{}).Where("status = ?", model.CommentStatusPending).
		Count(&o.Comments.Pending).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Model(&model.Comment{}).Where("status = ?", model.CommentStatusRejected).
		Count(&o.Comments.Rejected).Error; err != nil {
		return nil, err
	}

	if err := s.DB.Model(&model.Post{}).
		Select("COALESCE(SUM(views), 0)").Scan(&o.Views.Total).Error; err != nil {
		return nil, err
	}

	day := time.Now().Format("2006-01-02")
	// 今日 PV 取 Redis 实时值与已落库明细的较大者：Redis 重启后仍能读到当日已刷量
	var dbToday int64
	if err := s.DB.Model(&model.ViewDaily{}).Where("day = ?", day).
		Select("COALESCE(SUM(count), 0)").Scan(&dbToday).Error; err != nil {
		return nil, err
	}
	o.Views.Today = dbToday
	if s.RDB != nil {
		if v, err := s.RDB.Get(ctx, pvPrefix+day).Int64(); err == nil && v > dbToday {
			o.Views.Today = v
		}
	}

	// 近 7 天趋势（含今天，缺失日期补 0）
	var rows []struct {
		Day string
		Pv  int64
	}
	if err := s.DB.Model(&model.ViewDaily{}).
		Select("day, COALESCE(SUM(count), 0) AS pv").
		Where("day >= ?", time.Now().AddDate(0, 0, -6).Format("2006-01-02")).
		Group("day").Order("day").Scan(&rows).Error; err != nil {
		return nil, err
	}
	byDay := make(map[string]int64, len(rows))
	for _, r := range rows {
		byDay[r.Day] = r.Pv
	}
	for i := 6; i >= 0; i-- {
		d := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		o.Trend = append(o.Trend, TrendPoint{Day: d, Pv: byDay[d]})
	}

	// Top 10 热门文章
	if err := s.DB.Model(&model.Post{}).
		Select("id, title, slug, views").
		Where("status = ?", model.PostStatusPublished).
		Order("views DESC, id ASC").Limit(10).Scan(&o.TopPosts).Error; err != nil {
		return nil, err
	}

	return o, nil
}
