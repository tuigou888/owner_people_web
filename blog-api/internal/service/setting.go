package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"blog-api/internal/repository"
)

// Capability 首页「能力线」板块条目
type Capability struct {
	Title string   `json:"title"`
	Desc  string   `json:"desc"`
	Tags  []string `json:"tags"`
}

// Project 首页「在做的系统」板块条目
type Project struct {
	Name   string   `json:"name"`
	Kicker string   `json:"kicker"`
	Desc   string   `json:"desc"`
	Tags   []string `json:"tags"`
	Span   string   `json:"span"`   // wide 宽卡片 / narrow 窄卡片
	Github string   `json:"github"` // GitHub 仓库链接，空表示不显示入口
}

// HeaderNavItem 站点头部导航条目
type HeaderNavItem struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

var defaultCapabilities = []Capability{
	{
		Title: "AI 工程",
		Desc:  "大模型应用落地：提示工程、检索增强、数据流水线，把模型能力封装成稳定服务。",
		Tags:  []string{"LLM 应用", "RAG", "数据流水线", "Python / Go"},
	},
	{
		Title: "网络安全",
		Desc:  "Web 攻防与比赛实战：漏洞复现、加固脚本、流量回放，习惯从攻击者视角反推防御。",
		Tags:  []string{"CTF / AWD", "Web 安全", "流量分析", "加固脚本"},
	},
	{
		Title: "算法研究",
		Desc:  "量化策略与启发式优化：形态识别、回测框架、群智能算法改进与实验验证。",
		Tags:  []string{"量化回测", "形态识别", "BWO 优化", "论文复现"},
	},
	{
		Title: "全栈交付",
		Desc:  "从数据到界面完整交付：接口设计、缓存与搜索、容器编排与长期运维。",
		Tags:  []string{"Go / Gin", "Vue / Nuxt", "PostgreSQL", "Docker"},
	},
}

var defaultProjects = []Project{
	{
		Name:   "公考 AI 分析平台",
		Kicker: "Go · 数据采集 · 岗位匹配 · LLM 解读",
		Desc:   "抓取并结构化历年职位与报考数据，做岗位竞争度分析，再由大模型生成可读的选岗建议。",
		Tags:   []string{"Go", "数据清洗", "LLM 应用"},
		Span:   "wide",
	},
	{
		Name:   "缠论量化引擎",
		Kicker: "Python · 笔段划分 · 回测 · 选股",
		Desc:   "把缠论的笔、线段、中枢规则代码化，输出可回测的信号序列。",
		Tags:   []string{"量化", "形态识别"},
		Span:   "narrow",
	},
	{
		Name:   "bittrend 行情面板",
		Kicker: "Vue · 实时行情 · 趋势可视化",
		Desc:   "前后端分离的行情趋势面板，聚合多周期数据做趋势对照。",
		Tags:   []string{"Vue", "可视化"},
		Span:   "narrow",
	},
	{
		Name:   "仓储管理系统",
		Kicker: "全栈 · 入库出库 · 库存盘点",
		Desc:   "覆盖入库、出库、盘点与库存预警的完整业务闭环，权限与操作留痕齐全。",
		Tags:   []string{"业务系统", "权限"},
		Span:   "wide",
	},
}

func mustJSON(v any) string {
	s, err := marshalNoEscape(v)
	if err != nil {
		return "[]"
	}
	return s
}

func marshalNoEscape(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSpace(buf.String()), nil
}

// 站点设置支持的键（管理端只能修改这些，未知键拒绝，避免脏数据）
var allowedSettingKeys = map[string]bool{
	"site_title":         true, // 站点标题
	"site_tagline":       true, // 站点副标题 / 一句话简介
	"site_description":   true, // SEO 描述
	"site_footer":        true, // 页脚版权文案
	"site_footer_prefix": true, // 页脚版权前缀（支持 {year} 占位符）
	"site_footer_quote":  true, // 页脚第二行箴言
	"comments_enabled":   true, // 是否开放评论："1" 开启 / "0" 关闭
	"icp":                true, // 备案号（页脚展示）
	"site_started_at":    true, // 建站日期 YYYY-MM-DD（页脚计算运行时间）

	// 首页「能力线」「在做的系统」板块配置（JSON 字符串）
	"skills_title":   true,
	"skills_desc":    true,
	"capabilities":   true,
	"projects_title": true,
	"projects_desc":  true,
	"projects":       true,
	"header_nav":     true, // 头部导航条目（JSON 字符串）
}

// 未配置时的默认值（与读者端原有文案保持一致）
const legacySiteFooter = "Nuxt 3 + Gin + PostgreSQL"

var defaultSettings = map[string]string{
	"site_title":         "贾晓宸的技术博客",
	"site_tagline":       "AI 工程与安全研究",
	"site_description":   "贾晓宸的个人技术博客，记录 AI 工程、安全研究与量化策略。",
	"site_footer":        "用 ♥ 和过量的咖啡因构建于夜之城",
	"site_footer_prefix": "© {year} 贾晓宸:// —",
	"site_footer_quote":  "未来已来，只是分布不均。",
	"comments_enabled":   "1",
	"icp":                "",
	"site_started_at":    "",

	"skills_title":   "四条能力线",
	"skills_desc":    "不是罗列技能点，而是我正在持续投入、并能交付产出的方向。",
	"capabilities":   mustJSON(defaultCapabilities),
	"projects_title": "在做的系统",
	"projects_desc":  "挑四个有代表性的：一个用模型做决策，一个用规则抓形态，一个解决数据呈现，一个跑通业务闭环。",
	"projects":       mustJSON(defaultProjects),
	"header_nav": mustJSON([]HeaderNavItem{
		{Label: "文章", Href: "/posts"},
		{Label: "归档", Href: "/posts"},
		{Label: "关于", Href: "/#about"},
		{Label: "联系", Href: "/#contact"},
	}),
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
	// 旧版默认页脚文案自动升级为新版默认值（管理员自定义过的文案不受影响）
	if out["site_footer"] == legacySiteFooter {
		out["site_footer"] = defaultSettings["site_footer"]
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

// Update 批量更新站点设置：只接受白名单键，长度与结构化内容做校验
func (s *SettingsService) Update(in map[string]string) (map[string]string, error) {
	clean := make(map[string]string, len(in))
	for k, v := range in {
		if !allowedSettingKeys[k] {
			return nil, bizErr("不支持的设置项: " + k)
		}
		v = strings.TrimSpace(v)
		if len([]rune(v)) > 50000 {
			return nil, bizErr("设置项内容过长: " + k)
		}
		switch k {
		case "comments_enabled":
			if v != "0" && v != "1" {
				return nil, bizErr("comments_enabled 只能为 0 或 1")
			}
		case "site_started_at":
			if v != "" {
				if _, err := time.Parse("2006-01-02", v); err != nil {
					return nil, bizErr("site_started_at 必须为 YYYY-MM-DD 格式")
				}
			}
		case "icp":
			if len([]rune(v)) > 64 {
				return nil, bizErr("备案号过长")
			}
		case "site_footer":
			if len([]rune(v)) > 120 {
				return nil, bizErr("页脚文案不能超过 120 个字符")
			}
		case "site_footer_prefix":
			if len([]rune(v)) > 120 {
				return nil, bizErr("页脚版权前缀不能超过 120 个字符")
			}
		case "site_footer_quote":
			if len([]rune(v)) > 160 {
				return nil, bizErr("页脚箴言不能超过 160 个字符")
			}
		case "capabilities":
			nv, err := normalizeCapabilities(v)
			if err != nil {
				return nil, err
			}
			v = nv
		case "projects":
			nv, err := normalizeProjects(v)
			if err != nil {
				return nil, err
			}
			v = nv
		case "header_nav":
			nv, err := normalizeHeaderNav(v)
			if err != nil {
				return nil, err
			}
			v = nv
		case "skills_title", "projects_title":
			if len([]rune(v)) > 80 {
				return nil, bizErr("板块标题不能超过 80 个字符")
			}
		case "skills_desc", "projects_desc":
			if len([]rune(v)) > 500 {
				return nil, bizErr("板块描述不能超过 500 个字符")
			}
		}
		clean[k] = v
	}
	if err := s.Repo.UpsertMany(clean); err != nil {
		return nil, err
	}
	return s.Get()
}

// normalizeCapabilities 校验并规范化能力线 JSON
func normalizeCapabilities(raw string) (string, error) {
	var items []Capability
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return "", bizErr("能力线配置必须是 JSON 数组")
	}
	if len(items) > 12 {
		return "", bizErr("能力线最多 12 条")
	}
	out := make([]Capability, 0, len(items))
	for i, it := range items {
		it.Title = strings.TrimSpace(it.Title)
		it.Desc = strings.TrimSpace(it.Desc)
		if it.Title == "" {
			return "", bizErr(fmt.Sprintf("第 %d 条能力线标题不能为空", i+1))
		}
		if len([]rune(it.Title)) > 60 {
			return "", bizErr(fmt.Sprintf("第 %d 条能力线标题过长", i+1))
		}
		if len([]rune(it.Desc)) > 600 {
			return "", bizErr(fmt.Sprintf("第 %d 条能力线描述过长", i+1))
		}
		tags, err := normalizeTags(it.Tags)
		if err != nil {
			return "", bizErr(fmt.Sprintf("第 %d 条能力线: %v", i+1, err))
		}
		it.Tags = tags
		out = append(out, it)
	}
	return marshalNoEscape(out)
}

// normalizeProjects 校验并规范化「在做的系统」JSON
func normalizeProjects(raw string) (string, error) {
	var items []Project
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return "", bizErr("系统配置必须是 JSON 数组")
	}
	if len(items) > 20 {
		return "", bizErr("在做的系统最多 20 条")
	}
	out := make([]Project, 0, len(items))
	for i, it := range items {
		it.Name = strings.TrimSpace(it.Name)
		it.Kicker = strings.TrimSpace(it.Kicker)
		it.Desc = strings.TrimSpace(it.Desc)
		if it.Name == "" {
			return "", bizErr(fmt.Sprintf("第 %d 个系统名称不能为空", i+1))
		}
		if len([]rune(it.Name)) > 100 {
			return "", bizErr(fmt.Sprintf("第 %d 个系统名称过长", i+1))
		}
		if len([]rune(it.Kicker)) > 160 {
			return "", bizErr(fmt.Sprintf("第 %d 个系统副标题过长", i+1))
		}
		if len([]rune(it.Desc)) > 600 {
			return "", bizErr(fmt.Sprintf("第 %d 个系统描述过长", i+1))
		}
		if it.Span == "" {
			it.Span = "narrow"
		}
		if it.Span != "wide" && it.Span != "narrow" {
			return "", bizErr(fmt.Sprintf("第 %d 个系统布局只能是 wide 或 narrow", i+1))
		}
		it.Github = strings.TrimSpace(it.Github)
		if it.Github != "" {
			gh := it.Github
			if !strings.HasPrefix(gh, "http://") && !strings.HasPrefix(gh, "https://") {
				gh = "https://" + gh
			}
			if len([]rune(gh)) > 300 {
				return "", bizErr(fmt.Sprintf("第 %d 个系统 GitHub 链接过长", i+1))
			}
			u, err := url.Parse(gh)
			if err != nil || u.Host == "" || !strings.Contains(u.Host, ".") ||
				(u.Scheme != "http" && u.Scheme != "https") {
				return "", bizErr(fmt.Sprintf("第 %d 个系统 GitHub 链接格式不正确", i+1))
			}
			it.Github = gh
		}
		tags, err := normalizeTags(it.Tags)
		if err != nil {
			return "", bizErr(fmt.Sprintf("第 %d 个系统: %v", i+1, err))
		}
		it.Tags = tags
		out = append(out, it)
	}
	return marshalNoEscape(out)
}

// normalizeHeaderNav 校验并规范化头部导航 JSON
func normalizeHeaderNav(raw string) (string, error) {
	var items []HeaderNavItem
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return "", bizErr("头部导航必须是 JSON 数组")
	}
	if len(items) > 10 {
		return "", bizErr("头部导航最多 10 项")
	}
	out := make([]HeaderNavItem, 0, len(items))
	for i, item := range items {
		item.Label = strings.TrimSpace(item.Label)
		item.Href = strings.TrimSpace(item.Href)
		if item.Label == "" || len([]rune(item.Label)) > 32 {
			return "", bizErr(fmt.Sprintf("第 %d 个导航标签需为 1 至 32 个字符", i+1))
		}
		if item.Href == "" || len([]rune(item.Href)) > 300 || strings.Contains(item.Href, "\\") || strings.ContainsAny(item.Href, "\r\n\t ") {
			return "", bizErr(fmt.Sprintf("第 %d 个导航地址无效", i+1))
		}
		if strings.HasPrefix(item.Href, "/") {
			if strings.HasPrefix(item.Href, "//") {
				return "", bizErr(fmt.Sprintf("第 %d 个导航地址不能使用协议相对 URL", i+1))
			}
		} else {
			u, err := url.Parse(item.Href)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
				return "", bizErr(fmt.Sprintf("第 %d 个导航地址仅支持站内路径或 HTTP(S) 链接", i+1))
			}
		}
		out = append(out, item)
	}
	return marshalNoEscape(out)
}

// normalizeTags 校验并规范化标签
func normalizeTags(tags []string) ([]string, error) {
	if len(tags) > 12 {
		return nil, bizErr("标签最多 12 个")
	}
	out := make([]string, 0, len(tags))
	seen := make(map[string]bool, len(tags))
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" || seen[t] {
			continue
		}
		if len([]rune(t)) > 32 {
			return nil, bizErr("单个标签不能超过 32 个字符")
		}
		seen[t] = true
		out = append(out, t)
	}
	return out, nil
}
