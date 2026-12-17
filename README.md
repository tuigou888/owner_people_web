# 个人博客系统

前后端分离的 BS 架构博客，包含 Go 后端 API、Nuxt 3 读者端（SSR）、Vue 3 管理端三部分，全部由 Docker Compose 编排。

**在线文档**：站内 `/docs`（文档中心，含概览、部署运维手册、搭建复盘）

## 目录结构

```
blog/
├── blog-api/       Go + Gin + GORM 后端，含编排文件、网关配置与备份脚本
│   └── gateway/    统一入口 Nginx 配置（按路径分流，宝塔只需一条反代）
├── blog-web/       Nuxt 3 读者端（SSR，SEO 友好）
├── blog-admin/     Vue 3 + Element Plus 管理端（SPA）
├── docs/           文档中心内容（Markdown，随镜像构建）
└── README.md       仓库门面与文档入口
```

## 文档导航

| 文档 | 内容 |
|---|---|
| [项目概览](docs/01-overview.md) | 技术栈、运行架构、代码结构、数据模型、接口 |
| [部署与运维手册](docs/02-deployment.md) | 上线步骤、网关反代、备份恢复、排障、监控、检查清单 |
| [搭建方案与落地复盘](docs/03-plan.md) | 选型对比、功能规划、实际落地差异与踩坑记录 |

以上三篇同时发布在站内 `/docs`，内容与仓库内文件一致（文档源在根目录 `docs/`）。

## 技术栈

| 层 | 选型 |
|---|---|
| 后端 | Go + Gin + GORM + golang-jwt |
| 数据库 | PostgreSQL 16（AutoMigrate 开发期建表） |
| 缓存 / 计数 | Redis 7（页面缓存、阅读计数、评论限流） |
| 全文搜索 | Meilisearch v1.12（中文分词内置） |
| 对象存储 | MinIO（预签名 URL 直传） |
| 读者端 | Nuxt 3 + SSR |
| 管理端 | Vue 3 + Vite + Element Plus + md-editor-v3 |

## 快速启动

### 方式一：本地开发（推荐，前端热更新）

依赖服务跑容器，前后端跑本机，改代码即时生效。

推荐用仓库根目录的一键脚本，不必开三个终端：

```bash
./dev.sh          # 一键启动：依赖容器 + API + 读者端 + 管理端，Ctrl+C 全部停止
./stop.sh         # 一键停止所有开发进程（包括手动启动的）；--dry-run 先预览
./dev.sh stop     # 只停 dev.sh 启动的服务
./dev.sh check    # 检查环境（依赖 / .env / 端口 / 容器状态）
./dev.sh status   # 查看各服务运行状态
```

> 脚本会自动探测并跳过已在运行的服务；任一服务崩溃会连带停止其余服务，
> 避免半死不活的状态。依赖容器不受 `stop` 影响，保持运行以便下次秒启动。
> 以下是等价的纯手动步骤。

```bash
# 0) 首次：准备密钥
cd blog-api
cp .env.example .env
$EDITOR .env            # 逐项填入，密钥用 openssl rand -hex 32 生成

# 1) 只起 PostgreSQL / Redis / Meilisearch / MinIO（端口已映射到宿主机）
make infra

# 2) 后端：http://localhost:8080
go run ./cmd/server

# 3) 读者端：http://localhost:3000（另开终端）
cd ../blog-web && npm run dev

# 4) 管理端：http://localhost:5173（另开终端）
cd ../blog-admin && npm run dev
```

> 后端启动时自动加载 `blog-api/.env`，无需 `export`。`MINIO_ENDPOINT` 在 `.env` 里指向
> `127.0.0.1:9002`（宿主机映射端口）；容器部署时由 compose 注入 `minio:9000`，同一份 `.env` 通用。
> 前端两端的 API 地址默认就是 `http://localhost:8080`，无需额外配置。

### 方式二：全容器部署（接近生产）

```bash
cd blog-api
cp .env.example .env && $EDITOR .env
docker compose up -d --build
curl http://localhost:8080/healthz
```

> `.env.example` 中所有密钥均为空，缺失时 compose 会直接报错拒绝启动，不会用弱默认口令运行。
> `.env` 已被 gitignore，不会入库。

| 服务 | 本地开发地址 | 全容器地址 |
|---|---|---|
| 读者端 | http://localhost:3000 | http://localhost:3080 |
| 管理端 | http://localhost:5173 | http://localhost:8090 |
| API | http://localhost:8080 | http://localhost:8080 |
| MinIO 控制台 | http://localhost:9001 | http://localhost:9001 |
| Meilisearch | http://localhost:7700 | http://localhost:7700 |

管理端账号见 `.env` 的 `ADMIN_USER` / `ADMIN_PASSWORD`。

> 宿主机的 3000 / 9000 端口若已被其他服务占用，容器映射已分别改为 3080 / 9002。

## 接口一览

**公开**

```
GET    /healthz                       健康检查（PG + Redis）
GET    /api/v1/posts                  文章列表（分页）
GET    /api/v1/posts/:slug            文章详情（阅读数 +1）
GET    /api/v1/posts/:slug/comments   已审核评论
POST   /api/v1/posts/:slug/comments   提交评论（限流 1/分钟/IP）
GET    /api/v1/search?q=              全文搜索
GET    /api/v1/site/overview          站点概览（统计 + 最新文章）
GET    /api/v1/site/settings          站点设置（标题/副标题/描述/页脚/备案号/建站时间/评论开关/首页板块）
```

**管理端（JWT）**

```
POST   /api/v1/admin/login              登录换取 JWT
GET    /api/v1/admin/posts              全量列表（含草稿，可搜索，?q= 搜标题 ?tag= 按标签筛）
POST   /api/v1/admin/posts              新建
GET    /api/v1/admin/posts/:id          详情
PUT    /api/v1/admin/posts/:id          更新
PUT    /api/v1/admin/posts/:id/status   快速发布 / 下架（{"publish":true|false}）
DELETE /api/v1/admin/posts/:id          移入回收站（软删除）
GET    /api/v1/admin/trash/posts        回收站列表（?q= 搜标题）
POST   /api/v1/admin/posts/:id/restore  从回收站恢复
DELETE /api/v1/admin/posts/:id/purge    永久删除（清关联 + 评论）
DELETE /api/v1/admin/trash              清空回收站
GET    /api/v1/admin/tags               标签列表（含每标签引用文章数）
POST   /api/v1/admin/tags               新建标签（重名返回 409）
DELETE /api/v1/admin/tags/:id           删除标签（同时从文章摘除）
POST   /api/v1/admin/upload/presign     图片预签名直传
GET    /api/v1/admin/uploads            媒体库列举（posts/ 前缀，最新在前）
DELETE /api/v1/admin/uploads?key=       媒体库删除对象
GET    /api/v1/admin/comments           评论列表（按状态筛选，?q= 搜作者/邮箱/内容，带文章标题）
GET    /api/v1/admin/comments/counts    各状态评论计数
PUT    /api/v1/admin/comments/:id/status 审核（1 通过 / 2 拒绝）
POST   /api/v1/admin/comments/batch/status 批量审核（{"ids":[],"status":1|2}）
POST   /api/v1/admin/comments/batch/delete 批量删除（{"ids":[]}）
DELETE /api/v1/admin/comments/:id       删除评论
GET    /api/v1/admin/stats/overview     统计看板（含回收站计数）
GET    /api/v1/admin/settings           读取站点设置
PUT    /api/v1/admin/settings           保存站点设置（部分更新，白名单键）
```

## 生产部署（宝塔面板）

> 下面是速览版。完整步骤（密钥生成、网关分流规则、图片上传 https 处理、备份恢复、故障排查、监控告警、上线检查清单）见
> [部署与运维手册](docs/02-deployment.md) 或站内 `/docs/02-deployment`。

### 架构

容器只监听本机，公网流量全部由宝塔 Nginx 收口，再由 `gateway` 容器按路径分流（单域名部署）：

```
公网 443 ──▶ 宝塔 Nginx ──▶ 127.0.0.1:8088 gateway ──┬── /          ▶ web:3000    读者端
                                                     ├── /api/      ▶ api:8080    API
                                                     ├── /admin/    ▶ admin:80    管理端
                                                     └── /blog/     ▶ minio:9000   MinIO 图片
```

面板里只需一条全局反代 `/* → http://127.0.0.1:8088`，不需要（也不能）同时配目录反代。
数据库、Redis、Meilisearch 均不对外暴露任何端口。

### 1. 准备密钥

```bash
cd /www/wwwroot/blog/blog-api
cp .env.example .env
openssl rand -hex 16   # → DB_PASSWORD
openssl rand -hex 32   # → JWT_SECRET
openssl rand -hex 12   # → ADMIN_PASSWORD（管理端登录密码）
openssl rand -hex 24   # → MEILI_MASTER_KEY
openssl rand -hex 16   # → MINIO_ROOT_PASSWORD
$EDITOR .env
```

再追加对外地址（换成自己的域名）：

```dotenv
PUBLIC_API_BASE=https://blog.example.com
MINIO_PUBLIC_BASE_URL=https://blog.example.com
ADMIN_BASE_PATH=/admin/
```

### 2. 启动

```bash
cd /www/wwwroot/blog/blog-api
docker compose up -d --build
curl http://127.0.0.1:8080/healthz
```

### 3. 宝塔建站与反代

宝塔「网站」新建 1 个站点 `blog.example.com`，申请 Let's Encrypt 证书并开启强制 HTTPS，
然后添加**一条全局反向代理**：

| 面板项 | 值 |
|---|---|
| 目标 URL | `http://127.0.0.1:8088` |
| 发送域名 | `$host` |

路径分流由 `blog-api/gateway/nginx.conf` 在容器内完成（`/api/`、`/admin/`、`/blog/`、`/`），
面板里不要再加目录反代——宝塔不允许两者混用。新增路径只改网关配置后 `docker compose restart gateway`。

### 4. 防火墙

宝塔「安全」只放行 `22 / 80 / 443`，关闭 8088、8080、3080、8090、9002、5432、6379、7700 的公网访问。

### 5. 升级

```bash
cd /www/wwwroot/blog && git pull
cd blog-api && docker compose up -d --build
```

只改了某一端时单独重建即可，例如读者端 `docker compose up -d --build web`、后端 `docker compose up -d --build api`。

> 注意：`restart` 和 `up -d` 都不会让新代码生效（镜像复用旧构建产物），代码变更必须带 `--build`；仅改 `.env` 时才用 `up -d` 重建容器。完整命令速查与原理见
> [部署与运维手册 10.2 手动重建、重启与升级](docs/02-deployment.md#102-手动重建重启与升级)。

### 6. 备份外迁

容器每天 03:00 生成备份到 `blog-api/backups/`。宝塔「计划任务」增加一条 shell 任务，
把该目录同步到异地（rsync / 对象存储 / 另一台机器），实现异机备份。

## 数据备份

`blog-api/scripts/backup.sh` 由两个官方镜像容器每天 03:00 执行：

- `backup-db`（postgres:16-alpine）→ `pg_dump` 逻辑备份
- `backup-redis`（redis:7-alpine）→ `redis-cli --rdb` 快照

产物落在 `blog-api/backups/`（已 gitignore），保留 7 天。手动执行：

```bash
docker compose exec backup-db /scripts/backup.sh
docker compose exec backup-redis /scripts/backup.sh
```

## 已完成里程碑

| 阶段 | 内容 | 验收 |
|---|---|---|
| M0 | 项目骨架 + 编排 + 健康检查 | `docker compose up` 全绿 |
| M1 | 读者端 SSR 列表/详情 + SEO meta | 服务端直出 HTML |
| M2 | 管理端 CRUD + Markdown 编辑器 + 图片直传 + 内容净化 | 预签名直传 PUT/GET 200 |
| M3 | 评论系统 + 审核流 + Redis 限流 + 蜜罐 | 12 项 E2E 全通过 |
| M4 | Meilisearch 中文全文搜索 + 高亮 | 中文关键词命中 |
| M5 | Redis 缓存 + 阅读统计 + 看板 + 定时备份 | 计数与落库一致 |
| M6 | 深浅主题 + 个人主页 + 统一入口网关 + 站内文档中心 | 线上域名全路径可访问 |

## 安全说明

- 文章 `content_html` 落库前经 bluemonday UGC 白名单净化
- 评论内容走 StrictPolicy，剥离全部 HTML 标签
- 评论提交每 IP 每分钟 1 条，并有隐藏蜜罐字段拦截机器人
- 管理接口全部走 JWT 鉴权，未携带返回 401
- 代码内不存在弱默认口令：`JWT_SECRET`、`ADMIN_PASSWORD`、`DB_PASSWORD` 缺失时进程直接拒绝启动
