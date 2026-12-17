package repository

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"blog-api/internal/model"
)

type SettingRepository struct{ DB *gorm.DB }

// All 返回全部站点设置（key → value）
func (r *SettingRepository) All() (map[string]string, error) {
	var rows []model.SiteSetting
	if err := r.DB.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.Key] = row.Value
	}
	return out, nil
}

// Has 判断某个设置键是否已存在于数据库（区分「未初始化」和「显式清空」）
func (r *SettingRepository) Has(key string) (bool, error) {
	var n int64
	err := r.DB.Model(&model.SiteSetting{}).Where("key = ?", key).Count(&n).Error
	return n > 0, err
}

// EarliestActivityTime 库中最早的业务时间（用于老站点推算首次运行时间）
func (r *SettingRepository) EarliestActivityTime() (time.Time, bool, error) {
	var row struct {
		TS *time.Time
	}
	err := r.DB.Raw(`
		SELECT MIN(ts) AS ts FROM (
			SELECT MIN(created_at) AS ts FROM users
			UNION ALL SELECT MIN(created_at) FROM posts
			UNION ALL SELECT MIN(created_at) FROM tags
			UNION ALL SELECT MIN(created_at) FROM comments
		) s`).Scan(&row).Error
	if err != nil || row.TS == nil {
		return time.Time{}, false, err
	}
	return *row.TS, true, nil
}

// UpsertMany 批量写入站点设置（存在则更新，不存在则插入）
func (r *SettingRepository) UpsertMany(values map[string]string) error {
	if len(values) == 0 {
		return nil
	}
	rows := make([]model.SiteSetting, 0, len(values))
	for k, v := range values {
		rows = append(rows, model.SiteSetting{Key: k, Value: v})
	}
	return r.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&rows).Error
}
