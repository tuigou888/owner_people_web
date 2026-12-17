package model

import (
	"time"

	"gorm.io/gorm"
)

// 文章状态
const (
	PostStatusDraft     = 0
	PostStatusPublished = 1
)

// 评论状态
const (
	CommentStatusPending  = 0
	CommentStatusApproved = 1
	CommentStatusRejected = 2
)

type Post struct {
	ID          uint64     `gorm:"primaryKey" json:"id"`
	Title       string     `gorm:"size:255;not null" json:"title"`
	Slug        string     `gorm:"uniqueIndex;size:128;not null" json:"slug"`
	Summary     string     `gorm:"size:512" json:"summary"`
	ContentMD   string     `gorm:"type:text" json:"content_md"`
	ContentHTML string     `gorm:"type:text" json:"content_html"`
	CoverURL    string     `gorm:"size:512" json:"cover_url"`
	Status      int16      `gorm:"default:0;index" json:"status"`
	Views       int64      `gorm:"default:0" json:"views"`
	PublishedAt *time.Time `json:"published_at"`
	Tags        []Tag      `gorm:"many2many:post_tags" json:"tags"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	// 软删除：非空表示文章在回收站，默认查询自动过滤，回收站用 Unscoped 查询
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

type Tag struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"uniqueIndex;size:64;not null" json:"name"`
	Slug      string    `gorm:"uniqueIndex;size:64;not null" json:"slug"`
	CreatedAt time.Time `json:"created_at"`
}

type Comment struct {
	ID          uint64    `gorm:"primaryKey" json:"id"`
	PostID      uint64    `gorm:"index;not null" json:"post_id"`
	ParentID    uint64    `gorm:"default:0" json:"parent_id"`
	AuthorName  string    `gorm:"size:64" json:"author_name"`
	AuthorEmail string    `gorm:"size:128" json:"author_email"`
	Content     string    `gorm:"type:text" json:"content"`
	Status      int16     `gorm:"default:0;index" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type User struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"uniqueIndex;size:64;not null" json:"username"`
	PasswordHash string    `gorm:"size:128" json:"-"`
	Role         string    `gorm:"size:16;default:admin" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

type ViewLog struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	PostID    uint64    `gorm:"index" json:"post_id"`
	IPHash    string    `gorm:"size:64" json:"ip_hash"`
	UA        string    `gorm:"size:512" json:"ua"`
	CreatedAt time.Time `json:"created_at"`
}

// ViewDaily 每日阅读明细：由 Redis 计数器定时聚合落库，供统计看板出趋势图
type ViewDaily struct {
	ID     uint64 `gorm:"primaryKey" json:"id"`
	Day    string `gorm:"size:10;uniqueIndex:idx_view_day_post;not null" json:"day"`
	PostID uint64 `gorm:"uniqueIndex:idx_view_day_post;not null" json:"post_id"`
	Count  int64  `gorm:"default:0" json:"count"`
}

// SiteSetting 站点设置键值对（管理端「站点设置」页读写，读者端读取公开字段）
type SiteSetting struct {
	Key       string    `gorm:"primaryKey;size:64" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}
