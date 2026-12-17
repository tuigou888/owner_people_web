package service

import (
	"errors"
	"strings"
	"time"

	"blog-api/internal/repository"
)

// 站点设置支持的键（管理端只能修改这些，未知键拒绝，避免脏数据）
var allowedSettingKeys = map[string]bool{
	"site_title":       true, // 站点标题
	"site_tagline":     true, // 站点副标题 / 一句话简介
	"site_description": true, // SEO 描述
	"site_footer":      true, // 页脚版权文案
	"comments_enabled": true, // 是否开放评论："1" 开启 / "0" 关闭
	"icp":              true, // 备案号（页脚展示）
	"site_started_at":  true, // 建站日期 YYYY-MM-DD（页脚计算运行时间）
}

// 未配置时的默认值（与读者端原有文案保持一致）
var defaultSettings = map[string]string{
	"site_title":       "贾晓宸的技术博客",
	"site_tagline":     "AI 工程与安全研究",
	"site_description": "贾晓宸的个人技术博客，记录 AI 工程、安全研究与量化策略。",
	"site_footer":      "Nuxt 3 + Gin + PostgreSQL",
	"comments_enabled": "1",
	"icp":              "",
	"site_started_at":  "",
}

type SettingsService struct {
	Repo *repository.SettingRepository
}

func NewSettingsService(repo *repository.SettingRepository) *SettingsService {
	return &SettingsService{Repo: repo}
}

// 建站日期按东八区自然日记录
var cst = time.FixedZone("Asia/Shanghai", 8*3600)

// EnsureStartedAt 首次运行时初始化建站日期：
//   - 数据库已有 site_started_at 键（哪怕被管理员清空）时不覆盖；
//   - 老站点按库中最早业务记录时间推算首次运行日期；
//   - 全新站点取当前日期。
//
// 之后重启或升级都不会再改动这个值，管理员仍可在站点设置里手动修改。
func (s *SettingsService) EnsureStartedAt() error {
	has, err := s.Repo.Has("site_started_at")
	if err != nil {
		return err
	}
	if has {
		return nil
	}
	date := time.Now().In(cst).Format("2006-01-02")
	if earliest, ok, err := s.Repo.EarliestActivityTime(); err == nil && ok {
		date = earliest.In(cst).Format("2006-01-02")
	}
	return s.Repo.UpsertMany(map[string]string{"site_started_at": date})
}

// Get 读取全部设置（数据库值覆盖默认值）
func (s *SettingsService) Get() (map[string]string, error) {
	out := make(map[string]string, len(defaultSettings))
	for k, v := range defaultSettings {
		out[k] = v
	}
	stored, err := s.Repo.All()
	if err != nil {
		return nil, err
	}
	for k, v := range stored {
		if allowedSettingKeys[k] {
			out[k] = v
		}
	}
	return out, nil
}

// CommentEnabled 评论是否开放（供公开接口与评论提交校验使用）
func (s *SettingsService) CommentEnabled() bool {
	v, err := s.Repo.All()
	if err != nil {
		return true // 读取失败时保持原有可用性
	}
	if val, ok := v["comments_enabled"]; ok {
		return val != "0"
	}
	return true
}

// Update 批量更新站点设置：只接受白名单键，长度做上限校验
func (s *SettingsService) Update(in map[string]string) (map[string]string, error) {
	clean := make(map[string]string, len(in))
	for k, v := range in {
		if !allowedSettingKeys[k] {
			return nil, errors.New("不支持的设置项: " + k)
		}
		v = strings.TrimSpace(v)
		if len([]rune(v)) > 2000 {
			return nil, errors.New("设置项内容过长: " + k)
		}
		if k == "comments_enabled" && v != "0" && v != "1" {
			return nil, errors.New("comments_enabled 只能为 0 或 1")
		}
		if k == "site_started_at" && v != "" {
			if _, err := time.Parse("2006-01-02", v); err != nil {
				return nil, errors.New("site_started_at 必须为 YYYY-MM-DD 格式")
			}
		}
		if k == "icp" && len([]rune(v)) > 64 {
			return nil, errors.New("备案号过长")
		}
		clean[k] = v
	}
	if err := s.Repo.UpsertMany(clean); err != nil {
		return nil, err
	}
	return s.Get()
}
