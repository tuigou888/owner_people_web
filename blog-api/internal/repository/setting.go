package repository

import (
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
