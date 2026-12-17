---
title: 项目概览
description: 系统定位、技术栈、运行架构、代码结构与数据模型，读完后能建立整体心智模型
order: 1
---

# 项目概览

这是一套**前后端分离的个人博客系统**：Go 负责数据与业务，Nuxt 3 负责 SEO 友好的读者端，
Vue 3 负责写作与审核后台，PostgreSQL / Redis / Meilisearch / MinIO 作为四类基础设施各司其职。
全部服务由 Docker Compose 编排，生产环境通过一个 Nginx 网关容器把四条路径收拢到同一个域名。

本文是文档中心的入口，适合第一次接触本仓库的人。想直接跑起来看
[本地开发与部署](#4-本地开发与生产部署)，想上线看《部署与运维手册》，想了解当初为什么这么选型看《搭建方案与落地复盘》。

---

## 1. 系统定位

| 维度 | 说明 |
|---|---|
| 形态 | 单人博客 + 管理后台，非多租户、非 SaaS |
| 读者端 | 服务端渲染（SSR），首屏直出 HTML，方便搜索引擎抓取与分享卡片预览 |
| 管理端 | 纯 SPA，登录后发文、传图、审评论、看看板，含标签/媒体库/回收站/站点设置 |
| 部署 | 单台 Linux + 宝塔面板 + Docker Compose，单域名单证书 |
| 数据 | 全部落 PostgreSQL，图片落 MinIO，搜索索引落 Meilisearch，缓存与计数落 Redis |

设计上的三个取舍：

1. **不做编辑器即前端**：正文以 Markdown 存储，同时保存一份服务端净化后的 HTML，
   读者端直接渲染 HTML，避免在浏览器里跑 Markdown 解析器。
2. **不做同步写入统计**：阅读数走 Redis 计数器，定时批量落库，页面访问不直接压数据库。
3. **不做多域名暴露**：所有服务只监听 `127.0.0.1`，公网只开放 80/443，由网关按路径分流。

---

## 2. 技术栈

| 层 | 选型 | 版本基线 | 承担的事 |
|---|---|---|---|
| 后端 | Go + Gin + GORM | Go 1.26 | REST API、JWT 鉴权、内容净化、限流、统计 |
| 数据库 | PostgreSQL | 16 | 文章、标签、评论、用户、阅读明细 |
| 缓存 | Redis | 7 | 页面缓存、阅读计数、评论限流 |
| 搜索 | Meilisearch | 1.12 | 中文全文搜索、关键词高亮 |
| 对象存储 | MinIO | 最新稳定 | 图片存储，预签名直传 |
| 读者端 | Nuxt 3 | 3.14 | SSR、主题切换、评论区、搜索页 |
| 管理端 | Vue 3 + Vite + Element Plus | 3.5 | 后台 CRUD、Markdown 编辑器、看板 |
| 编辑器 | md-editor-v3 | — | Markdown 编写与图片直传 |
| 网关 | Nginx | alpine 镜像 | 路径分流、请求体大小、真实 IP 透传 |

前端两端都**不引入 UI 框架到读者端**：读者端样式是手写 CSS 变量体系（深色默认，可切浅色），
管理端才用 Element Plus，避免公共页打包体积膨胀。

---

## 3. 运行架构

### 3.1 对外只有一条链路

```
浏览器
  │  https://blog.example.com
  ▼
宝塔 Nginx（443，TLS 终结，全局反代 / → 127.0.0.1:8088）
  │
  ▼
gateway 容器（nginx:alpine，按路径前缀分流）
  ├── /api/    ▶ api:8080      Go 后端
  ├── /admin/  ▶ admin:80      Vue 管理端（静态文件）
  ├── /blog/   ▶ minio:9000    图片读写（路径原样透传）
  └── /        ▶ web:3000      Nuxt SSR 读者端（兜底）
```

容器侧端口只绑定宿主机 `127.0.0.1`，公网无法直连：

| 容器 | 宿主机端口 | 说明 |
|---|---|---|
| gateway | `127.0.0.1:8088` | 唯一入口，宝塔只反代这一个端口 |
| web | `127.0.0.1:3080` | 读者端 |
| admin | `127.0.0.1:8090` | 管理端 |
| api | `127.0.0.1:8080` | 接口与健康检查 |
| minio | `127.0.0.1:9002` / `9001` | S3 端口 / 控制台 |
| postgres / redis / meilisearch | 不映射 | 仅容器内网可达 |

### 3.2 为什么要多一层网关

宝塔面板的站点配置只允许「一条全局反代」或「多条目录反代」二选一，不能混用。
早期方案在站点里手写四条 `location`，一旦在面板里保存站点又会覆盖掉。
把分流规则下沉到 `gateway/nginx.conf` 后，面板里永远只需要一条 `/* → 127.0.0.1:8088`，
后续加路径（例如本页所在的 `/docs`）也只改仓库里的配置，不动面板。

### 3.3 请求路径示例

| 场景 | 浏览器请求 | 实际落点 |
|---|---|---|
| 读文章 | `GET /posts/hello` | web:3000，SSR 时内部再请求 `http://api:8080/api/v1/posts/hello` |
| 接口 | `GET /api/v1/posts` | api:8080 |
| 后台 | `GET /admin/` | admin:80，构建期已带 `/admin/` 前缀 |
| 图片 | `GET /blog/posts/2026/12/x.jpg` | minio:9000，`/blog` 是桶名，路径不可改写 |
| 文档 | `GET /docs` | web:3000（Nuxt 路由） |

---

## 4. 本地开发与生产部署

### 4.1 本地开发（依赖容器 + 进程直跑）

```bash
cd blog-api
cp .env.example .env        # 逐项填密钥，openssl rand -hex 32 生成
make infra                  # 只起 PG / Redis / Meilisearch / MinIO

go run ./cmd/server         # 后端 http://localhost:8080，自动加载 .env
```

另开两个终端：

```bash
cd blog-web && npm run dev      # 读者端 http://localhost:3000
cd blog-admin && npm run dev    # 管理端 http://localhost:5173
```

开发态与生产态共用同一份 `.env`：容器内 `MINIO_ENDPOINT=minio:9000` 由 compose 注入，
本地 `.env` 里写 `127.0.0.1:9002`，两边互不干扰。

### 4.2 生产部署（全容器）

```bash
cd blog-api
cp .env.example .env && $EDITOR .env
docker compose up -d --build
curl http://127.0.0.1:8080/healthz   # {"status":{"postgres":"ok","redis":"ok"}}
```

完整步骤、宝塔建站、证书、备份恢复、排障清单见《部署与运维手册》。

---

## 5. 代码结构

```
blog/
├── blog-api/                 Go 后端与编排
│   ├── cmd/server/main.go    进程入口：加载配置 → 连依赖 → 迁移 → 起 HTTP
│   ├── internal/
│   │   ├── config/           环境变量读取与必填校验
│   │   ├── model/            GORM 模型（Post / Tag / Comment / User / ViewLog / ViewDaily）
│   │   ├── repository/       数据访问（文章、评论）
│   │   ├── service/          业务逻辑（发布、审核、统计、站点信息）
│   │   ├── handler/          HTTP 处理器（文章、评论、上传、搜索、看板、健康检查）
│   │   ├── middleware/       JWT、CORS、IP 限流
│   │   ├── cache/            Redis 版本号缓存
│   │   ├── search/           Meilisearch 索引与查询
│   │   └── storage/          MinIO 建桶、策略、预签名
│   ├── gateway/nginx.conf    统一入口网关的路径分流规则
│   ├── migrations/           SQL 迁移（AutoMigrate 之外的参考）
│   ├── scripts/backup.sh     每日备份脚本（pg_dump / redis RDB）
│   └── docker-compose.yml    全栈编排（含 backup-db / backup-redis / gateway）
├── blog-web/                 Nuxt 3 读者端
│   ├── pages/                首页、文章列表、详情、搜索、文档中心
│   ├── components/           导航、粒子背景、评论、统计卡片等
│   ├── composables/          useApi（SSR/CSR 双地址）、useTheme（主题记忆）
│   └── assets/css/main.css   全站设计变量（深浅主题都在这一个文件里换值）
├── blog-admin/               Vue 3 管理端
│   ├── src/                  登录、文章/标签/评论/媒体/回收站、能力线/在做的系统配置、站点设置、数据看板
│   └── vite.config.ts        base 前缀与 API 地址注入
├── docs/                     文档中心内容（Markdown，构建期打包进镜像）
└── README.md                 仓库门面：快速开始 + 文档索引
```

后端分层遵循 `handler → service → repository → model`，跨层调用只允许向左。
这样替换存储或加缓存时，改动面被限制在 service 之内。

---

## 6. 数据模型

| 表 | 关键字段 | 说明 |
|---|---|---|
| `posts` | `slug`（唯一）、`status`、`published_at`、`views` | 正文同时存 `content_md` 与净化后的 `content_html` |
| `tags` / `post_tags` | `name`、`slug` | 多对多，用于列表筛选与展示 |
| `comments` | `post_id`、`parent_id`、`status` | `status` 0 待审 / 1 通过 / 2 拒绝，支持二级回复 |
| `users` | `username`、`password_hash`、`role` | 管理端账号，密码只存哈希 |
| `view_logs` | `post_id`、`ip_hash`、`ua` | 阅读明细，便于后续做来源分析 |
| `view_daily` | `day` + `post_id` 唯一 | Redis 计数定时聚合落库，看板趋势图数据源 |

状态约定写死在 `internal/model` 常量里，前后端都按 0/1/2 解释，避免出现字符串状态码。

---

## 7. 接口一览

**公开**

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/healthz` | 健康检查（PG + Redis） |
| GET | `/api/v1/posts` | 文章列表（分页，仅已发布） |
| GET | `/api/v1/posts/:slug` | 文章详情，触发阅读计数 |
| GET | `/api/v1/posts/:slug/comments` | 已审核评论（含回复） |
| POST | `/api/v1/posts/:slug/comments` | 提交评论（蜜罐 + 限流） |
| GET | `/api/v1/search?q=` | 全文搜索，返回高亮片段 |
| GET | `/api/v1/site/overview` | 站点概览（统计 + 最新文章） |
| GET | `/api/v1/site/settings` | 站点设置（标题/副标题/描述/页脚/备案号/建站时间/评论开关/首页板块配置） |

**管理端（JWT）**

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/v1/admin/login` | 账号密码换 JWT |
| GET/POST/PUT/DELETE | `/api/v1/admin/posts[/:id]` | 文章增删改查（含草稿，`?q=` 搜标题、`?tag=` 按标签筛；DELETE 为移入回收站） |
| PUT | `/api/v1/admin/posts/:id/status` | 快速发布 / 下架（只改状态不动正文） |
| GET | `/api/v1/admin/trash/posts` | 回收站列表（`?q=` 搜标题） |
| POST/DELETE | `/api/v1/admin/posts/:id/restore`、`/api/v1/admin/posts/:id/purge` | 从回收站恢复 / 永久删除 |
| DELETE | `/api/v1/admin/trash` | 清空回收站 |
| GET/POST/DELETE | `/api/v1/admin/tags[/:id]` | 标签列表（含引用文章数）/ 新建（重名 409）/ 删除 |
| POST | `/api/v1/admin/upload/presign` | 取图片预签名直传 URL |
| GET/DELETE | `/api/v1/admin/uploads` | 媒体库列举 / 按 key 删除（仅限 `posts/` 前缀） |
| GET | `/api/v1/admin/comments` | 按状态筛选评论（`?q=` 搜作者/邮箱/内容，带所属文章标题/slug） |
| GET | `/api/v1/admin/comments/counts` | 各状态评论计数 |
| PUT | `/api/v1/admin/comments/:id/status` | 审核通过 / 拒绝 |
| POST | `/api/v1/admin/comments/batch/status`、`/batch/delete` | 批量审核 / 批量删除 |
| GET | `/api/v1/admin/stats/overview` | 看板数据（总量、趋势、待审/已拒绝/回收站数） |
| GET/PUT | `/api/v1/admin/settings` | 站点设置读取 / 保存（白名单键） |

---

## 8. 安全设计

| 风险 | 措施 | 位置 |
|---|---|---|
| 文章 XSS | 落库前 bluemonday UGC 白名单净化 | `service/post.go` |
| 评论注入 | StrictPolicy 剥离全部 HTML | `service/comment.go` |
| 评论刷屏 | Redis 限流 1 条/分钟/IP + 隐藏蜜罐字段 | `middleware/ratelimit.go`、评论页 |
| 未授权 | 管理接口全量 JWT，缺失或过期返回 401 | `middleware/jwt.go` |
| 弱口令 | 密钥缺失或过短时进程直接退出 | `config/config.go` |
| 公网暴露 | 容器只绑 127.0.0.1，防火墙仅放行 22/80/443 | compose + 宝塔 |

---

## 9. 里程碑

| 阶段 | 内容 | 验收方式 |
|---|---|---|
| M0 | 项目骨架、编排、健康检查 | `docker compose up` 全绿 |
| M1 | 读者端 SSR 列表/详情 + SEO meta | `curl` 能拿到直出 HTML |
| M2 | 管理端 CRUD + Markdown 编辑器 + 图片直传 + 内容净化 | 预签名 PUT/GET 返回 200 |
| M3 | 评论提交、审核流、限流、蜜罐 | 12 项端到端用例通过 |
| M4 | Meilisearch 中文搜索 + 存量回填 | 中文关键词命中并高亮 |
| M5 | Redis 缓存、异步阅读统计、看板、每日备份 | 计数与落库数量一致 |
| M6 | 深浅主题、个人主页、统一入口网关、文档中心 | 线上域名可访问 |

---

## 10. 文档索引

| 文档 | 内容 | 适合谁 |
|---|---|---|
| 项目概览（本页） | 定位、技术栈、架构、代码结构、数据模型、接口 | 第一次接触项目的人 |
| [部署与运维手册](/docs/02-deployment) | 从零上线、反代、证书、备份恢复、排障、检查清单 | 负责部署与运维的人 |
| [搭建方案与落地复盘](/docs/03-plan) | 选型对比、功能规划、实施节奏、实际落地差异 | 想了解设计取舍的人 |

仓库根目录的 `README.md` 只保留门面信息（快速开始 + 文档入口），
细节全部沉淀在文档中心，避免同一件事在两处描述不一致。
