---
title: 部署与运维手册
description: 从零上线到日常运维的完整操作手册：架构、密钥、启动、反代、备份恢复、排障与检查清单
order: 2
---

# 部署与运维手册

> 适用对象：把本仓库部署到一台带宝塔面板的 Linux 服务器，并长期维护它。
> 版本基线：Go 1.26 / Nuxt 3.14 / Vue 3.5 / PostgreSQL 16 / Redis 7 / Meilisearch 1.12 / MinIO。
> 前置阅读：[项目概览](01-overview.md)（架构与代码结构）、[搭建方案与落地复盘](03-plan.md)（选型与规划）。
>
> 文中域名、路径、账号一律为示例值（`blog.example.com`、`/www/wwwroot/blog` 等），部署时替换成自己的即可。

---

## 目录

1. [部署架构](#1-部署架构)
2. [服务器与域名准备](#2-服务器与域名准备)
3. [拉取代码与目录规划](#3-拉取代码与目录规划)
4. [配置环境变量](#4-配置环境变量)
5. [构建与启动](#5-构建与启动)
6. [部署后验证](#6-部署后验证)
7. [宝塔建站与统一入口网关](#7-宝塔建站与统一入口网关)
8. [图片上传的协议一致性](#8-图片上传的协议一致性)
9. [安全加固](#9-安全加固)
10. [日常运维](#10-日常运维)
11. [备份与恢复](#11-备份与恢复)
12. [故障排查](#12-故障排查)
13. [部署检查清单](#13-部署检查清单)
14. [附录：环境变量与常用命令](#14-附录环境变量与常用命令)
15. [监控与告警](#15-监控与告警)
16. [性能调优](#16-性能调优)
17. [常见问答](#17-常见问答)

---

## 1. 部署架构

### 1.1 组件清单

| 组件 | 技术 | 角色 | 对外暴露 |
|---|---|---|---|
| `blog-api` | Go + Gin + GORM | REST API、JWT 鉴权、内容净化、限流、阅读统计 | 经 Nginx 反代 |
| `blog-web` | Nuxt 3（SSR） | 读者端：主页、文章列表、详情、搜索、评论 | 经 Nginx 反代 |
| `blog-admin` | Vue 3 + Element Plus | 管理端 SPA：发文、审核评论、看板 | 经 Nginx 反代 |
| `postgres` | PostgreSQL 16 | 主数据存储 | 不暴露 |
| `redis` | Redis 7 | 页面缓存、阅读计数、评论限流 | 不暴露 |
| `meilisearch` | Meilisearch 1.12 | 中文全文搜索 | 不暴露 |
| `minio` | MinIO | 图片对象存储（预签名直传） | 经 Nginx 反代 |
| `gateway` | nginx:alpine | 统一入口，按路径前缀分流到 web / admin / api / minio | `127.0.0.1:8088` |
| `backup-db` / `backup-redis` | 官方镜像 + crond | 每日 03:00 备份 | 不暴露 |

### 1.2 流量拓扑

```
                 公网 443
                    │
            ┌───────┴────────┐
            │   宝塔 Nginx    │  证书 / 强制 HTTPS / 一条全局反代
            └───────┬────────┘
                    │  /* → 127.0.0.1:8088
            ┌───────┴────────┐
            │  gateway 容器   │  nginx:alpine，按路径前缀分流
            └───────┬────────┘
      ┌─────────┬───┴────┬──────────┐
      ▼         ▼        ▼          ▼
  :3080      :8090    :8080      :9002        ← 均只绑定 127.0.0.1
 blog-web  blog-admin  blog-api   minio
      │         │        │          │
      └─────────┴────────┴──────────┘
                          │
                Docker 内网（不暴露端口）
                          │
          ┌────────┬──────┴─────┬──────────┐
          ▼        ▼            ▼          ▼
      postgres   redis    meilisearch   minio(9000)
```

关键约束：所有容器端口只绑定 `127.0.0.1`，公网流量一律从宝塔 Nginx 进入；
数据库、Redis、Meilisearch 完全不映射到宿主机。

### 1.3 端口分配

| 服务 | 容器内端口 | 宿主机绑定 | 说明 |
|---|---|---|---|
| gateway | 80 | `127.0.0.1:8088` | 唯一入口，宝塔只反代它 |
| blog-api | 8080 | `127.0.0.1:8080` | API 与 `/healthz` |
| blog-web | 3000 | `127.0.0.1:3080` | 宿主机 3000 常被占用，故用 3080 |
| blog-admin | 80 | `127.0.0.1:8090` | Nginx 静态站点容器 |
| minio S3 | 9000 | `127.0.0.1:9002` | 图片读写入口 |
| minio 控制台 | 9001 | `127.0.0.1:9001` | 仅本机/跳板机访问 |
| postgres | 5432 | 不映射 | 仅容器网络 |
| redis | 6379 | 不映射 | 仅容器网络 |
| meilisearch | 7700 | 不映射 | 仅容器网络 |

> 本地开发用 `docker-compose.dev.yml` 额外把 5432 / 6379 / 7700 映射到宿主机，供 `go run`、`npm run dev` 直连。生产环境**只能**使用 `docker-compose.yml`。

---

## 2. 服务器与域名准备

### 2.1 硬件与系统

| 项目 | 最低 | 建议 |
|---|---|---|
| CPU | 2 核 | 2 核及以上 |
| 内存 | 2 GB | 4 GB（构建 Node 镜像时吃内存） |
| 磁盘 | 20 GB | 40 GB（镜像 + 构建缓存 + 备份） |
| 系统 | CentOS 7+ / Ubuntu 20.04+ / Debian 11+ | Ubuntu 22.04 / Debian 12 |

内存只有 2 GB 时，`docker compose build` 可能因 Node 构建 OOM 失败，先加 2 GB swap：

```bash
fallocate -l 2G /swapfile && chmod 600 /swapfile && mkswap /swapfile && swapon /swapfile
echo '/swapfile none swap sw 0 0' >> /etc/fstab
```

### 2.2 宝塔面板与 Docker

在宝塔「软件商店」安装 **Docker 管理器**（或命令行安装 Docker Engine 24+ 与 compose v2 插件），确认版本：

```bash
docker -v                 # Docker version 24.x 及以上
docker compose version    # Docker Compose version v2.x
```

若只有 `docker-compose`（v1），请升级到 compose v2 插件，本项目的编排写法依赖 v2。

### 2.3 域名规划

本项目采用**单域名 + 路径**方式部署，只需 1 条 A 记录解析到服务器公网 IP：

| 域名 | 用途 |
|---|---|
| `blog.example.com` | 读者端、管理端、API、图片全部走这一个域名 |

公网路径分工（宝塔只把 `/*` 交给 gateway 容器，容器内部再按前缀分发）：

| 路径 | gateway 内的目标 | 说明 |
|---|---|---|
| `/` | `web:3000` | 读者端（Nuxt SSR），同时承载 `/posts`、`/search`、`/docs` |
| `/api/` | `api:8080` | REST API |
| `/admin/` | `admin:80` | 管理端 SPA（构建时带 `/admin/` 前缀） |
| `/blog/` | `minio:9000` | MinIO 图片，`/blog` 是存储桶名，路径不可改写 |

> 域名按自己的实际情况替换。
> 如果不想用网关、或想用 4 个独立子域（blog / admin / api / img），见
> [7.8 不用网关的写法](#78-可选不用网关在宝塔直接写四条-location)与
> [7.9 独立子域名方案](#79-可选独立子域名方案)。

---

## 3. 拉取代码与目录规划

```bash
mkdir -p /www/wwwroot && cd /www/wwwroot
git clone <你的仓库地址> blog
cd blog
```

推荐目录：

```
/www/wwwroot/blog/
├── blog-api/               Go 后端 + docker-compose.yml + 备份脚本
│   ├── .env                生产密钥（首次创建，已在 .gitignore）
│   ├── backups/            每日备份产物（自动创建）
│   ├── gateway/nginx.conf  统一入口分流规则（挂载进 gateway 容器）
│   └── scripts/backup.sh
├── blog-web/               读者端（Nuxt 3）
├── blog-admin/             管理端（Vue 3）
├── docs/                   文档中心内容（Markdown，随镜像一起构建）
└── README.md               仓库门面与文档入口
```

> compose 文件位于 `blog-api/`，所有 `docker compose` 命令都要先 `cd /www/wwwroot/blog/blog-api`。后续命令默认在该目录执行。
>
> 若代码放在其他目录，把命令里的路径同步替换即可。
> 注意 **compose 项目名取自目录名**，数据卷名会变成 `<目录名>_pgdata` 这种形式，
> 执行备份恢复命令前先用 `docker volume ls` 确认实际卷名。

---

## 4. 配置环境变量

### 4.1 生成强随机密钥

```bash
cd /www/wwwroot/blog/blog-api
cp .env.example .env

openssl rand -hex 16   # → DB_PASSWORD
openssl rand -hex 32   # → JWT_SECRET
openssl rand -hex 12   # → ADMIN_PASSWORD（管理端登录密码）
openssl rand -hex 24   # → MEILI_MASTER_KEY
openssl rand -hex 16   # → MINIO_ROOT_PASSWORD
```

逐项填入 `.env`，生产完整示例：

```dotenv
# 数据库
DB_PASSWORD=替换为openssl生成的16字节hex

# JWT（至少 16 位，建议 32 字节 hex）
JWT_SECRET=替换为openssl生成的32字节hex

# 管理端登录账号
ADMIN_USER=admin
ADMIN_PASSWORD=替换为openssl生成的12字节hex

# 搜索
MEILI_MASTER_KEY=替换为openssl生成的24字节hex

# 对象存储
MINIO_ROOT_USER=blogadmin
MINIO_ROOT_PASSWORD=替换为openssl生成的16字节hex

# 站点主域：读者端与 API（/api/）、管理端（/admin/）共用
PUBLIC_API_BASE=https://blog.example.com

# 图片对外地址（MinIO），单域名部署时与 PUBLIC_API_BASE 相同
MINIO_PUBLIC_BASE_URL=https://blog.example.com

# 管理端构建前缀，必须与 Nginx 的 /admin/ 一致；独立域名部署时留空或写 /
ADMIN_BASE_PATH=/admin/
```

`chmod 600 .env` 收紧权限。

### 4.2 参数说明与易错点

| 变量 | 作用 | 注意 |
|---|---|---|
| `DB_PASSWORD` | PostgreSQL 密码 | **只在数据卷首次初始化时写入**。之后改 `.env` 不生效，需改库或重建卷（见 [12.1](#121-改了-db_password-后-api-起不来)） |
| `JWT_SECRET` | 签发/校验管理端 token | 少于 16 位进程直接退出 |
| `ADMIN_USER` / `ADMIN_PASSWORD` | 管理端登录凭据 | `ADMIN_PASSWORD` 少于 8 位进程直接退出；改后重启 `api` 即生效 |
| `MEILI_MASTER_KEY` | Meilisearch 主密钥 | 必须与 `meilisearch` 容器一致；改了要同时重启两者 |
| `MINIO_ROOT_USER` / `MINIO_ROOT_PASSWORD` | MinIO 凭据，同时作为 API 的 access/secret key | 密码至少 8 位 |
| `PUBLIC_API_BASE` | 浏览器访问 API 的地址，也是管理端打包期固化的 API 地址 | 单域名部署填站点主域（`https://blog.example.com`），API 走 `/api/`；改了必须重新构建 `admin` 与 `web` |
| `MINIO_PUBLIC_BASE_URL` | 图片对外地址（带协议） | 单域名部署与 `PUBLIC_API_BASE` 相同；图片实际地址形如 `https://blog.example.com/blog/posts/...`（`/blog` 是桶名） |
| `ADMIN_BASE_PATH` | 管理端构建前缀 | 与 Nginx 的 `/admin/` 保持一致；独立域名部署写 `/`；改了必须重新构建 `admin` |

> `.env` 中的 `MINIO_ENDPOINT`（`127.0.0.1:9002`）只在 `go run` 本地开发时使用；容器部署时 compose 会注入 `minio:9000`，无需改动这一行。

### 4.3 配置校验

compose 对缺失的必填项会直接报错，先做一次静态检查：

```bash
docker compose config --quiet && echo "配置完整"
```

若输出 `请先设置 DB_PASSWORD（见 .env.example）` 之类，说明 `.env` 有遗漏。

---

## 5. 构建与启动

### 5.1 一键启动

```bash
cd /www/wwwroot/blog/blog-api
docker compose up -d --build
```

首次执行会：拉取 6 个基础镜像（约 2 GB）、编译 Go 二进制、构建 Nuxt SSR 产物与管理端静态文件、创建 4 个数据卷。整个过程一次性完成。

### 5.2 启动顺序与自愈

API 启动时会顺序等待依赖就绪，无需手动编排：

1. PostgreSQL：最多重试 10 次（每次 3 秒），失败才退出；
2. 建表：`AutoMigrate` 自动创建 `posts / tags / post_tags / comments / users / view_logs / view_daily`；
3. Redis：Ping 失败直接退出（缓存与限流是强依赖）；
4. MinIO：未就绪只告警，图片上传接口返回 503，其余功能正常；
5. Meilisearch：未就绪只告警，搜索接口返回 503；就绪后自动把已发布文章**回填索引**（幂等）。

因此首次 `up` 后即便搜索短暂不可用，等待二三十秒会自动恢复。

### 5.3 查看构建与启动状态

```bash
docker compose ps                 # 全部应为 Up / healthy
docker compose logs -f api        # 观察 API 日志，Ctrl+C 退出
```

### 5.4 数据卷说明

| 卷名（默认 project 前缀 `blog-api_`） | 内容 |
|---|---|
| `blog-api_pgdata` | 数据库数据 |
| `blog-api_redisdata` | Redis RDB |
| `blog-api_meilidata` | 搜索索引 |
| `blog-api_miniodata` | 图片对象 |

卷名可用 `docker volume ls` 确认。**不要随意 `docker compose down -v`**，`-v` 会删除全部数据。

---

## 6. 部署后验证

按顺序执行，每一步都要有预期输出。

### 6.1 健康检查

```bash
curl -s http://127.0.0.1:8080/healthz
# 预期：{"status":{"postgres":"ok","redis":"ok"}}
```

### 6.2 容器状态

```bash
docker compose ps
# postgres / redis / minio 应为 (healthy)；api / web / admin / backup-* 为 Up
```

### 6.3 接口与前端口

```bash
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8080/api/v1/posts   # 200
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:3080/               # 200
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8090/               # 200
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:9002/minio/health/live  # 200
```

### 6.4 功能验证（浏览器，走域名）

| 项 | 操作 | 预期 |
|---|---|---|
| 读者端 | 打开 `https://blog.example.com` | 深色主页 + 粒子背景，右上角有主题切换按钮 |
| 文章列表 | 点「文章」或访问 `/posts` | 有数据；空库时显示正常空态文案 |
| 搜索 | 搜索框输入关键词 | 返回结果并高亮 |
| 管理端登录 | 打开 `https://blog.example.com/admin/`，用 `ADMIN_USER` / `ADMIN_PASSWORD` 登录 | 进入后台 |
| 发文 | 新建文章 → 发布 | 读者端列表出现该文 |
| 搜索索引 | 搜索刚发布的标题 | 能搜到 |
| 图片上传 | 编辑器内插入图片 | 返回 `https://blog.example.com/blog/posts/...` 且能显示 |
| 评论 | 读者端提交评论 | 提示待审核；管理端审核通过后展示 |

> 图片上传若失败，先看 [第 8 章](#8-图片上传的协议一致性) 的排查顺序。

---

## 7. 宝塔建站与统一入口网关

### 7.1 创建站点与证书

宝塔「网站」→「添加站点」，只建一个站点 `blog.example.com`（PHP 版本选「纯静态」，根目录留空即可，全站走反代不需要本地文件）。

站点「设置」→「SSL」→「Let's Encrypt」申请证书，并打开「强制 HTTPS」。

### 7.2 一条全局反代：只指向 gateway 容器

宝塔面板的站点配置里，「全局反向代理」和「目录反向代理」不能混用——同时配置会在保存时报错，
这也是早期方案（在面板里写四条 location）反复踩坑的原因。

现在的做法是把**路径分流下沉到 `gateway` 容器**：面板里永远只有一条 `/*` 反代，指到网关端口即可。

| 面板项 | 填写值 |
|---|---|
| 代理名称 | `blog-gateway` |
| 目标 URL | `http://127.0.0.1:8088` |
| 发送域名 | `$host` |

操作路径：「网站」→ 站点「设置」→「反向代理」→「添加反向代理」→ 按上表填写 → 保存。

等价于在站点配置文件里写入：

```nginx
location / {
    proxy_pass http://127.0.0.1:8088;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_read_timeout 120s;
}
```

> 网关容器已经在 compose 里声明，不需要额外安装。它监听容器 80 端口、宿主机 `127.0.0.1:8088`，
> 只要 `docker compose ps` 里 `gateway` 是 Up，面板这条反代就能通。

### 7.3 gateway 容器内的分流规则

分流规则保存在 `blog-api/gateway/nginx.conf`，由 compose 只读挂载进容器：

```nginx
server {
    listen 80;
    server_name _;

    # 图片直传要放宽请求体
    client_max_body_size 50m;

    # API
    location ^~ /api/ {
        proxy_pass http://api:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 60s;
    }

    location = /admin {
        return 301 /admin/;
    }

    # 管理端：末尾斜杠用于去掉 /admin/ 前缀
    location ^~ /admin/ {
        proxy_pass http://admin:80/;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # 图片：路径原样透传，MinIO 签名才校验通过
    location ^~ /blog/ {
        proxy_pass http://minio:9000;
        proxy_http_version 1.1;
        proxy_request_buffering off;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 120s;
        proxy_send_timeout 120s;
    }

    # 读者端（兜底）
    location / {
        proxy_pass http://web:3000;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 60s;
    }
}
```

三个易错点：

- `/admin/` 的 `proxy_pass` **末尾必须带斜杠**：Nginx 会把 `/admin/` 前缀去掉再转发，容器内收到的才是 `/login`、`/assets/...`；
- `/blog/` 的 `proxy_pass` **末尾不能带斜杠**：MinIO 的签名把路径算进去了，路径一变就 `SignatureDoesNotMatch`；
- 所有 location 都要 `proxy_set_header Host $host;`，MinIO 签名会校验 Host，写成 `127.0.0.1` 会失败。

网关内的 `api` / `admin` / `minio` / `web` 都是 compose 服务名，由 Docker 内网 DNS 解析，
所以改端口只改 compose，不需要动这里的地址。

### 7.4 验证

```bash
curl -I https://blog.example.com/                    # 200，读者端首页
curl -s https://blog.example.com/api/v1/posts | head -c 200   # JSON
curl -I https://blog.example.com/admin/              # 200，管理端登录页
curl -I https://blog.example.com/blog/               # 403/404 均可，说明已到 MinIO
curl -I https://blog.example.com/docs                # 200，文档中心
```

再在服务器本机确认网关端口是通的：

```bash
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8088/api/v1/posts   # 200
ss -lntp | grep 8088                                                          # 只应有 127.0.0.1:8088
```

### 7.5 对应的 .env 配置

```dotenv
PUBLIC_API_BASE=https://blog.example.com
MINIO_PUBLIC_BASE_URL=https://blog.example.com
ADMIN_BASE_PATH=/admin/
```

- `PUBLIC_API_BASE`：管理端打包期固化的 API 地址，同时是读者端浏览器端请求的地址；单域名下就是站点主域，API 走 `/api/`；
- `MINIO_PUBLIC_BASE_URL`：图片对外地址；MinIO 是 path-style 访问，图片实际地址形如 `https://blog.example.com/blog/posts/2026/12/xxx.jpg`，其中 `/blog` 是存储桶名；
- `ADMIN_BASE_PATH`：管理端构建前缀，必须与网关的 `/admin/` 一致。

三项都影响打包产物，改完必须重建两个前端容器：

```bash
docker compose up -d --build admin web
```

### 7.6 管理端入口

`https://blog.example.com/admin/`，用 `.env` 里的 `ADMIN_USER` / `ADMIN_PASSWORD` 登录。

> 不想把管理端暴露到公网时，可以注释掉网关里的 `/admin/` 两段 location 并重启 gateway，
> 改用 SSH 隧道访问：`ssh -L 8090:127.0.0.1:8090 root@服务器IP`，本地打开 `http://127.0.0.1:8090`。
> 此时 `.env` 里 `ADMIN_BASE_PATH=/`，管理端需重新构建。

### 7.7 新增或调整路径（例如文档中心的 /docs）

网关是唯一的分流入口，加路径只需改仓库里的 `gateway/nginx.conf`：

```bash
cd /www/wwwroot/blog/blog-api
$EDITOR gateway/nginx.conf     # 例如把 /docs 单独指到某个静态目录
docker compose restart gateway # 只重启网关，秒级生效
docker compose exec gateway nginx -t   # 可选：先做配置语法检查
```

`/docs` 目前由读者端（Nuxt 路由）提供，属于兜底的 `location /`，因此无需额外配置。
只有当你希望把文档托管成独立静态站点（不再走 Nuxt）时，才需要在网关里加一段独立 location。

改完一定要用 `curl -I https://blog.example.com/新路径` 验证，不要只看容器状态。

### 7.8 可选：不用网关，在宝塔直接写四条 location

如果坚持不用网关容器，可以删掉 compose 里的 `gateway` 服务，在站点配置文件的 `server { ... }` 内
把默认的 `location /` 整段替换为下面四条：

```nginx
client_max_body_size 50m;

location ^~ /api/ {
    proxy_pass http://127.0.0.1:8080;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_read_timeout 60s;
}

location = /admin {
    return 301 /admin/;
}

location ^~ /admin/ {
    # 末尾斜杠：转发前去掉 /admin/ 前缀
    proxy_pass http://127.0.0.1:8090/;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}

location ^~ /blog/ {
    # 末尾不加斜杠：路径原样透传，签名才不会失效
    proxy_pass http://127.0.0.1:9002;
    proxy_http_version 1.1;
    proxy_request_buffering off;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_read_timeout 120s;
    proxy_send_timeout 120s;
}

location / {
    proxy_pass http://127.0.0.1:3080;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_read_timeout 60s;
}
```

保存后 Nginx 会自动 reload。代价是：一旦在宝塔面板里重新保存站点（改证书、改伪静态等），
面板可能重写这份配置，需要再粘一次；这也是推荐网关方案的原因。

### 7.9 可选：独立子域名方案

如果想给管理端、API、图片各自一个子域，在宝塔建 4 个站点并分别反代：

| 域名 | 反代目标 | `.env` 对应 |
|---|---|---|
| `blog.example.com` | `http://127.0.0.1:3080` | — |
| `admin.example.com` | `http://127.0.0.1:8090` | `ADMIN_BASE_PATH=/` |
| `api.example.com` | `http://127.0.0.1:8080` | `PUBLIC_API_BASE=https://api.example.com` |
| `img.example.com` | `http://127.0.0.1:9002` | `MINIO_PUBLIC_BASE_URL=https://img.example.com` |

每个站点都用最简单的根路径反代（保留 `Host` 头、`client_max_body_size 50m`），改完 `docker compose up -d --build admin web` 重建前端。
这种形态下网关容器可以不启动。

### 7.10 CDN（腾讯 EdgeOne 等）前置时的要点

如果域名不是直接解析到服务器，而是先经过 CDN 再回源（例如 `blog.example.com` CNAME 到 `xxx.eo.dnse1.com`），注意四点：

1. **源站只需监听 80**：TLS 在 CDN 层终结，源站不需要证书。上文 7.2 的配置就是纯 HTTP 的 `server` 块，可直接用；
2. **CDN 侧要单独开启 HTTPS**：EdgeOne 控制台为加速域名绑定免费证书并开启 HTTPS。未开启时访问 `https://` 会报 `tlsv1 alert access denied`，同时管理端上传图片也会失败（预签名地址是 https）；
3. **改完配置先清 CDN 缓存**：更换源站后，`/` 很可能仍命中旧缓存（现象：其它路径正常、只有首页是旧内容）。EdgeOne「缓存管理」里刷新 URL 即可，或在地址后加随机参数 `?x=1` 验证源站是否已更新；
4. **CDN 必须原样透传 `Host` 与路径**：MinIO 的 V4 签名把 host 和 path 算进去了，任何改写都会导致图片上传 `SignatureDoesNotMatch`。

回源协议建议选 HTTP（源站 8088/8080/3080/8090/9002 都只绑定 127.0.0.1，不需要额外证书）。

> 若源站 vhost 是手工写入 `/www/server/panel/vhost/nginx/` 的，宝塔「网站」列表里不会出现该站点。
> 需要面板管理站点时再在面板里创建同名站点，届时会覆盖这份配置，之后按 7.2 重新添加那条全局反代即可（只有一条，不容易漏）。

---

## 8. 图片上传的协议一致性

### 8.1 机制

`blog-api/internal/storage/minio.go` 会创建两个 MinIO 客户端：

| 客户端 | 地址来源 | 用途 |
|---|---|---|
| `ops` | `MINIO_ENDPOINT`（如 `minio:9000`） | 建桶、设匿名只读策略 |
| `sign` | `MINIO_PUBLIC_BASE_URL`（如 `https://blog.example.com`） | 生成浏览器直传用的预签名 PUT URL |

预签名客户端的 `Secure` 由公开地址的协议推导：

```go
sign, err := minio.New(stripScheme(publicBaseURL), &minio.Options{
    Secure: strings.HasPrefix(publicBaseURL, "https://"),
    Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
})
```

即 `MINIO_PUBLIC_BASE_URL` 用 `https://` 时，上传地址也是 `https://`，不会触发浏览器的混合内容拦截；纯内网 `http://` 部署同样正常。

另外，预签名客户端的 `Region` 是从内网客户端读取后固定的，生成签名时不会再去访问公网域名。因此即使 CDN 侧还没开 HTTPS、或公网地址暂时不可达，`/api/v1/admin/upload/presign` 依然能正常签出 URL（真正 PUT 时才需要公网可达）。

### 8.2 上传失败时的排查顺序

若管理端上传图片报错（`SignatureDoesNotMatch` / `403` / Mixed Content），按以下顺序检查：

1. **`MINIO_PUBLIC_BASE_URL` 与浏览器地址栏的域名逐字一致**：含协议、不含末尾斜杠，单域名部署填 `https://blog.example.com`；
2. **Nginx 透传原始 Host**：`/blog/` 的 location 必须有 `proxy_set_header Host $host;`，写成 `127.0.0.1` 会让签名校验失败（参与签名的 Host 与请求 Host 不一致）；
3. **`/blog/` 的 `proxy_pass` 末尾不带斜杠**：路径被改写会导致 `SignatureDoesNotMatch`；
4. **允许请求体与 PUT 方法**：`client_max_body_size 50m;`，并确认没有只放行 GET 的规则；
5. **改完配置后重启 API**：`docker compose up -d api`，让新的 `MINIO_PUBLIC_BASE_URL` 生效。

### 8.3 为什么 https 回源到 http 也不破坏签名

`stripScheme` 只去掉协议，签名里的 Host 仍是域名本身；MinIO 的 V4 签名只校验 Host、路径与时间戳，不校验 scheme。因此 Nginx 把 `https://blog.example.com/blog/...` 反向代理到 `http://127.0.0.1:9002` 是安全的。

> 若使用的是早期版本代码（`Secure: false` 写死），请先按 [10.2](#102-手动重建重启与升级) 升级到当前版本再排查上述项。

---

## 9. 安全加固

### 9.1 防火墙

宝塔「安全」只放行 `22 / 80 / 443`。以下端口**不得**对公网开放（它们本已只绑定 127.0.0.1，仍需在防火墙层面拦住）：

`8080  3080  8090  9001  9002  5432  6379  7700`

用 `ss -lntp | grep -E '5432|6379|7700'` 确认没有 `0.0.0.0` 监听。

### 9.2 口令

- 管理端密码用 `openssl rand -hex 12` 生成，不要用生日、`admin123` 之类；
- 定期轮换 `ADMIN_PASSWORD`：改 `.env` 后 `docker compose up -d api` 即生效；
- 轮换 `JWT_SECRET` 会让所有已登录会话失效，属于应急手段。

### 9.3 Meilisearch 生产模式

`docker-compose.yml` 中 `MEILI_ENV` 当前为 `development`。正式环境建议改为 `production`（要求 master key ≥ 16 字节，我们生成的 48 字符 hex 满足）：

```yaml
meilisearch:
  environment:
    MEILI_ENV: production
```

改后 `docker compose up -d meilisearch`，索引数据保留在 `meilidata` 卷中。

### 9.4 MinIO 控制台

`https://` 之外的 9001 控制台只允许本机访问。需要远程管理时用 SSH 隧道，不要把 9001 暴露到公网：

```bash
ssh -L 9001:127.0.0.1:9001 root@服务器IP
# 本地浏览器打开 http://127.0.0.1:9001
```

### 9.5 代码层已有防护

| 风险 | 处理 |
|---|---|
| 文章 XSS | `content_html` 落库前经 bluemonday UGC 白名单净化 |
| 评论注入 | StrictPolicy 剥离全部 HTML |
| 评论刷屏 | Redis 限流 1 条/分钟/IP + 隐藏蜜罐字段 |
| 未授权访问 | 管理端全部接口走 JWT，缺失/过期返回 401 |
| 弱口令启动 | `JWT_SECRET` / `ADMIN_PASSWORD` / `DB_PASSWORD` 缺失时进程拒绝启动 |
| 跨域 | API 当前返回 `Access-Control-Allow-Origin: *`；鉴权走 `Authorization` 头而非 Cookie，风险可控。若后续引入 Cookie 鉴权，必须改为域名白名单 |

---

## 10. 日常运维

### 10.1 常用命令

```bash
cd /www/wwwroot/blog/blog-api

docker compose ps                     # 状态
docker compose logs -f --tail=100 api # API 日志
docker compose logs --tail=50 web     # 读者端 SSR 日志
docker compose restart api            # 重启单个服务
docker compose up -d                  # 应用 .env 变更（如改密码）
docker stats --no-stream              # 资源占用
```

### 10.2 手动重建、重启与升级

#### 先理解三种操作的区别

| 操作 | 是否读取到新代码 | 说明 |
|---|---|---|
| `docker compose restart web` | 否 | 只重启现有容器，仍运行旧镜像，适合进程异常时临时重启 |
| `git pull` + `docker compose up -d web` | 否 | 镜像已存在时直接复用旧镜像，只会重建容器并加载新的 `.env` |
| `git pull` + `docker compose up -d --build web` | 是 | 重新执行 Dockerfile 构建，再替换容器 |

原因是 `web` / `api` / `admin` 的源码和构建产物都通过 Dockerfile `COPY` 打包进镜像，容器运行时没有挂载宿主机代码目录。因此**代码有变更时必须带 `--build`**，只 `restart` 或只 `up -d` 都不会让新代码生效。

#### 单独重建某一端（推荐，节省时间）

```bash
cd /www/wwwroot/blog
git pull

cd blog-api
docker compose up -d --build web    # 读者端 Nuxt
docker compose up -d --build api    # 后端 Go API
docker compose up -d --build admin  # 管理端 Vue
```

#### 重建全部服务

```bash
cd /www/wwwroot/blog
git pull
cd blog-api
docker compose up -d --build        # 重建有变更的镜像并替换容器
curl -fsS http://127.0.0.1:8080/healthz   # 验证 API
```

#### 仅重启（不重建）

```bash
cd /www/wwwroot/blog/blog-api
docker compose restart web          # 只重启读者端
docker compose restart              # 重启全部服务
```

#### 修改 `.env` 后让配置生效

```bash
cd /www/wwwroot/blog/blog-api
docker compose up -d web            # 按需替换 web / api / admin，加载新的环境变量
```

> `restart` 不会重新读取 `.env`，必须用 `up -d` 重建容器；仅改环境变量时不需要 `--build`。

#### 各改动范围对应命令速查

| 改动范围 | 命令 | 是否需要 `--build` |
|---|---|---|
| 后端 Go 代码 | `docker compose up -d --build api` | 是 |
| 读者端 Nuxt 代码 | `docker compose up -d --build web` | 是 |
| 管理端 Vue 代码 | `docker compose up -d --build admin` | 是 |
| 只改 `PUBLIC_API_BASE`（域名） | `docker compose up -d --build admin` + `docker compose up -d web` | admin 需要 |
| 只改 `ADMIN_BASE_PATH`（管理端路径） | `docker compose up -d --build admin` | 是 |
| 只改 `MINIO_PUBLIC_BASE_URL` 等 API 环境变量 | `docker compose up -d api` | 否 |
| 网关 Nginx 配置 | `docker compose restart gateway` | 否 |

> `admin` 的 API 地址与部署路径都是 Vite 打包期常量（Dockerfile 的 `ARG VITE_API_BASE` / `ARG VITE_BASE`），改了不重建会继续用旧值；`web` 用的是 Nuxt runtimeConfig，重建镜像后生效。

#### 确认新代码已生效

```bash
cd /www/wwwroot/blog/blog-api
docker compose ps                              # 确认容器 Up / healthy
docker compose logs --tail=100 web             # 查看启动日志有无报错
curl -I http://127.0.0.1:3080/                 # 通过容器本机端口验证页面可访问
```

浏览器访问线上域名时若仍是旧页面，先强制刷新（`Ctrl+Shift+R`）；若前置 CDN，再按需刷新 CDN 缓存。

### 10.3 回滚

```bash
cd /www/wwwroot/blog
git log --oneline -5
git checkout <上一个稳定提交>
cd blog-api && docker compose up -d --build
```

回滚代码不会回滚数据库结构（`AutoMigrate` 只增不删）。若本次升级包含删表/改列，需先备份并按 [11.4](#114-恢复演练) 还原。

### 10.4 日志与磁盘

```bash
docker compose logs --tail=200 api | grep -i error
df -h                                 # 关注 /var/lib/docker 与 backups
docker system df                      # 镜像/构建缓存占用
```

定期清理构建缓存（不影响运行中的数据）：

```bash
docker image prune -f
docker builder prune -f --filter until=168h
```

---

## 11. 备份与恢复

### 11.1 自动备份机制

`docker-compose.yml` 中的 `backup-db` 与 `backup-redis` 两个容器各自运行 crond，每天 **03:00** 执行 `scripts/backup.sh`：

| 容器 | 内容 | 命令 |
|---|---|---|
| `backup-db` | PostgreSQL 逻辑备份（gzip） | `pg_dump --no-owner --no-privileges \| gzip` |
| `backup-redis` | Redis RDB 快照（gzip） | `redis-cli BGSAVE` + `--rdb` |

产物落在 `blog-api/backups/`（已 gitignore），日志写 `backups/backup.log`，默认保留 7 天。

```bash
ls -lh backups/
tail -20 backups/backup.log
```

手动触发一次，确认可用：

```bash
docker compose exec backup-db /scripts/backup.sh
docker compose exec backup-redis /scripts/backup.sh
```

> 脚本对 MinIO 图片备份需要镜像内存在 `mc`，两个官方镜像均未包含，因此这一步会自动跳过。图片请用 [11.2](#112-图片额外的异地备份) 的方式单独备份。

### 11.2 图片额外的异地备份

```bash
# 卷名先用 docker volume ls 确认（默认 blog-api_miniodata）
docker run --rm \
  -v blog-api_miniodata:/data:ro \
  -v /www/backup/minio:/backup \
  alpine tar czf /backup/minio_$(date +%F).tar.gz -C /data .
```

### 11.3 异地备份

宝塔「计划任务」→「Shell 脚本」，每天凌晨 04:00 执行，把备份推到另一台机器或对象存储：

```bash
rsync -az --delete /www/wwwroot/blog/blog-api/backups/ backup@<备份主机IP>:/data/blog-backup/
```

异地至少保留一份，避免服务器整体故障导致本地备份一起丢失。

### 11.4 恢复演练

**数据库**

```bash
cd /www/wwwroot/blog/blog-api
gunzip -c backups/db_20261215_030000.sql.gz \
  | docker compose exec -T postgres psql -U blog -d blog
```

**Redis**

```bash
cd /www/wwwroot/blog/blog-api
docker compose stop redis
docker run --rm \
  -v blog-api_redisdata:/data \
  -v "$PWD/backups":/backup \
  alpine sh -c "gunzip -c /backup/redis_20261215_030000.rdb.gz > /data/dump.rdb"
docker compose start redis
```

**MinIO 图片**

```bash
docker run --rm \
  -v blog-api_miniodata:/data \
  -v /www/backup/minio:/backup \
  alpine sh -c "cd /data && tar xzf /backup/minio_2026-12-15.tar.gz"
docker compose restart minio
```

**搜索索引**（最省事，直接重建）

```bash
docker compose restart api
# 启动时会自动把已发布文章回填到 Meilisearch
```

建议每季度做一次恢复演练，把备份解到临时库验证：

```bash
docker compose exec -T postgres createdb -U blog blog_restore
gunzip -c backups/db_xxx.sql.gz | docker compose exec -T postgres psql -U blog -d blog_restore
docker compose exec postgres psql -U blog -d blog_restore -c "select count(*) from posts;"
docker compose exec postgres dropdb -U blog blog_restore
```

---

## 12. 故障排查

### 12.1 改了 DB_PASSWORD 后 API 起不来

原因：密码在 `pgdata` 卷首次初始化时写入，之后改 `.env` 不影响库内密码。两种修法：

```bash
# 修法一（保留数据）：把库内密码改成新值
docker compose exec postgres psql -U blog -d blog -c "ALTER USER blog WITH PASSWORD '新密码';"
docker compose up -d api
```

```bash
# 修法二（清库重建，会丢数据）：改回 .env 里的旧密码后先备份
docker compose down
docker volume rm blog-api_pgdata
docker compose up -d
```

### 12.2 页面提示加载失败 / 502

```bash
curl -s http://127.0.0.1:8080/healthz
docker compose ps api
docker compose logs --tail=80 api
```

- `connection refused`：`api` 没起来，看日志里是否报配置校验失败；
- `healthz` 返回 503：`postgres` 或 `redis` 不健康，`docker compose ps` 看健康状态；
- 8080 被宿主机其他进程占用：`ss -lntp | grep 8080`，停掉旧进程（常见于服务器上残留的 `go run`）。

### 12.3 图片上传失败（SignatureDoesNotMatch）

- 检查 `img` 站点反代是否透传了原始 Host（`proxy_set_header Host $host;`）；
- 检查 `.env` 的 `MINIO_PUBLIC_BASE_URL` 是否与 `img` 域名逐字一致（含协议、无末尾斜杠）；
- 修改后用 `docker compose up -d api` 让新配置生效；
- 图片地址与 `.env` 中 `MINIO_PUBLIC_BASE_URL` 不一致时，按 [第 8 章](#8-图片上传的协议一致性) 逐项排查。

### 12.4 搜索接口 503 或搜不到新文章

```bash
docker compose logs --tail=50 api | grep -i meili
docker compose exec meilisearch wget -qO- http://127.0.0.1:7700/health
```

- Meilisearch 未就绪：重启 `api` 会重新建索引并回填；
- 中文搜不到：确认关键词在标题或摘要中；索引只收录**已发布**文章；
- 改了 `MEILI_MASTER_KEY`：`meilisearch` 与 `api` 必须同时重启。

### 12.5 管理端登录后立刻掉线

- 确认 `JWT_SECRET` 长度 ≥ 16 位；
- 确认浏览器请求的是 `PUBLIC_API_BASE` 指向的域名，且该域名 `https` 证书有效；
- 若刚重建过 `api` 且改过 `JWT_SECRET`，旧 token 全部失效，重新登录即可。

### 12.6 构建失败

| 现象 | 原因 | 处理 |
|---|---|---|
| `npm ci` 卡住 | 服务器访问 npm 慢 | 在 `blog-web`/`blog-admin` 配 `.npmrc` 镜像源后重试 |
| `JavaScript heap out of memory` | 内存不足 | 加 swap，或本地构建镜像后 `docker push` 到服务器 |
| `go mod download` 超时 | 国内访问 `proxy.golang.org` 不通 | 镜像已默认 `GOPROXY=https://goproxy.cn,direct`；如需换源用 `--build-arg GOPROXY=...` |
| `failed to solve: ... no space left on device` | 磁盘满 | `docker image prune -af`、清理 `backups/` 旧文件 |

### 12.7 端口冲突

```bash
ss -lntp | grep -E ':(3080|8090|8080|9001|9002)\b'
```

宿主机被占用时，改 `docker-compose.yml` 中对应 `ports` 的左侧端口（如 `127.0.0.1:3081:3000`），同时更新 Nginx 反代目标。

---

## 13. 部署检查清单

部署完成后逐项打勾：

- [ ] `docker compose ps` 全部 Up，`postgres/redis/minio` 为 healthy
- [ ] `curl http://127.0.0.1:8080/healthz` 返回 postgres/redis ok
- [ ] 4 个公网路径均通过 HTTPS 访问，无证书告警：`/`、`/api/v1/posts`、`/admin/`、`/blog/`
- [ ] 站点主页正常渲染，粒子背景与主题切换可用
- [ ] 管理端 (`/admin/`) 能用 `ADMIN_USER`/`ADMIN_PASSWORD` 登录
- [ ] 发布一篇文章，读者端列表与详情正常展示
- [ ] 搜索能命中刚发布的文章
- [ ] 编辑器上传图片成功，图片地址为 `https://blog.example.com/blog/...` 且可打开
- [ ] 读者端提交评论 → 管理端审核通过 → 前台展示
- [ ] 防火墙仅放行 22/80/443，`ss -lntp` 无 5432/6379/7700 公网监听
- [ ] `.env` 权限 600，所有密钥非默认值
- [ ] 手动执行一次 `backup-db` / `backup-redis`，`backups/` 有产物
- [ ] 已配置异地备份计划任务
- [ ] `/blog/` 反代透传 Host 且不改写路径，图片上传与访问均正常

---

## 14. 附录：环境变量与常用命令

### 14.1 `.env` 变量总表

| 变量 | 必填 | 示例 | 说明 |
|---|---|---|---|
| `DB_PASSWORD` | 是 | `openssl rand -hex 16` | PostgreSQL 密码，首启固化 |
| `JWT_SECRET` | 是 | `openssl rand -hex 32` | ≥ 16 位 |
| `ADMIN_USER` | 否 | `admin` | 默认 admin |
| `ADMIN_PASSWORD` | 是 | `openssl rand -hex 12` | ≥ 8 位 |
| `MEILI_MASTER_KEY` | 是 | `openssl rand -hex 24` | 与搜索容器一致 |
| `MINIO_ROOT_USER` | 否 | `blogadmin` | 默认 blogadmin |
| `MINIO_ROOT_PASSWORD` | 是 | `openssl rand -hex 16` | ≥ 8 位 |
| `MINIO_ENDPOINT` | 否 | `127.0.0.1:9002` | 仅 `go run` 本地开发使用 |
| `PUBLIC_API_BASE` | 生产必填 | `https://blog.example.com` | 浏览器 API 地址（走 `/api/`）+ 管理端打包地址 |
| `MINIO_PUBLIC_BASE_URL` | 生产必填 | `https://blog.example.com` | 图片对外地址，带协议，单域名下与上一项相同 |
| `ADMIN_BASE_PATH` | 单域名必填 | `/admin/` | 管理端构建前缀，须与 Nginx 路径一致 |

### 14.2 容器内注入变量（由 compose 管理，无需写进 `.env`）

`APP_PORT`、`DB_HOST`、`DB_PORT`、`DB_USER`、`DB_NAME`、`REDIS_ADDR`、`JWT_TTL`、`MINIO_ENDPOINT`、`MINIO_BUCKET`、`MINIO_ACCESS_KEY`、`MINIO_SECRET_KEY`、`MEILI_HOST`、`NUXT_API_BASE`、`VITE_API_BASE`、`VITE_BASE`。

需要调优时（例如把 `JWT_TTL` 从 `2h` 改成 `8h`），直接改 `docker-compose.yml` 后 `docker compose up -d api`。

### 14.3 一键命令速查

```bash
cd /www/wwwroot/blog/blog-api

# 启动 / 停止 / 重启
docker compose up -d --build
docker compose stop
docker compose restart api

# 状态与日志
docker compose ps
docker compose logs -f --tail=100 api

# 健康检查
curl -s http://127.0.0.1:8080/healthz

# 进入容器（排障）
docker compose exec postgres psql -U blog -d blog
docker compose exec redis redis-cli
docker compose exec api sh

# 手动备份
docker compose exec backup-db /scripts/backup.sh
docker compose exec backup-redis /scripts/backup.sh

# 升级
cd /www/wwwroot/blog && git pull && cd blog-api && docker compose up -d --build

# 常见磁盘清理
docker image prune -f
docker builder prune -f --filter until=168h
```

### 14.4 数据库直连（仅服务器本机）

生产未映射 5432，需要排查数据时可以临时进入容器：

```bash
docker compose exec postgres psql -U blog -d blog
\dt                      # 列出表
select id, title, status, views from posts order by id desc limit 10;
select id, author_name, status, created_at from comments order by id desc limit 10;
```

---

## 15. 监控与告警

单人博客不需要 Prometheus 全套，但**四件事**必须能回答：服务活着吗、备份成了吗、磁盘满了吗、证书过期了吗。

### 15.1 健康检查口径

| 检查项 | 命令 | 正常表现 |
|---|---|---|
| 进程与依赖 | `curl -s http://127.0.0.1:8080/healthz` | `{"status":{"postgres":"ok","redis":"ok"}}` |
| 容器状态 | `docker compose ps` | 除备份容器外全部 `Up`，`postgres/redis/minio` 为 `healthy` |
| 网关 | `curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8088/` | `200` |
| 公网入口 | `curl -s -o /dev/null -w '%{http_code}' https://blog.example.com/` | `200` |

`healthz` 返回 503 说明 PG 或 Redis 不可用，此时读者端会提示文章列表加载失败，先看
[12.2](#122-页面提示加载失败--502)。

### 15.2 资源巡检

```bash
docker stats --no-stream                 # 各容器 CPU / 内存
df -h /                                  # 根分区余量
df -h /var/lib/docker                    # 镜像与卷余量
docker system df                         # 镜像 / 构建缓存 / 卷占用明细
free -h                                  # 内存与 swap
```

经验阈值（2 核 4G 机器）：

| 指标 | 警戒线 | 处理 |
|---|---|---|
| 根分区使用率 | > 80% | 清 `docker builder prune`、清理旧备份与旧镜像 |
| 内存使用率 | 持续 > 85% | 检查 Nuxt SSR 进程是否堆积，必要时重启 `web` |
| `docker system df` 可回收 | > 10 GB | `docker image prune -af`、`docker builder prune -f --filter until=168h` |
| 备份目录 | > 2 GB | 降低 `BACKUP_KEEP` 或改异地存储 |

### 15.3 日志

各容器日志默认由 Docker 的 json-file 驱动管理，`docker compose logs` 即可检索：

```bash
docker compose logs --since 1h api | grep -iE 'error|panic|fail'
docker compose logs --since 30m web | tail -100       # SSR 渲染报错
docker compose logs --since 30m gateway | tail -50    # 反代 502/504
```

长期占用过高时，可在 `/etc/docker/daemon.json` 限制单容器日志大小（改完需重启 Docker）：

```json
{
  "log-driver": "json-file",
  "log-opts": { "max-size": "20m", "max-file": "5" }
}
```

### 15.4 备份有效性巡检

备份「有文件」不等于「能恢复」，每周至少确认一次日志尾部和文件时间：

```bash
cd /www/wwwroot/blog/blog-api
tail -20 backups/backup.log
ls -lh backups/ | tail -5
```

正常表现：`backup.log` 里每天 03:00 有两条成功记录，`db_*.sql.gz` 与 `redis_*.rdb.gz`
的最大时间戳不超过 24 小时。恢复演练步骤见 [11.4](#114-恢复演练)。

### 15.5 轻量告警（宝塔计划任务）

宝塔「计划任务」新增一条 Shell 脚本，每 5 分钟执行一次，异常时推送到你的邮箱或机器人 Webhook：

```bash
#!/bin/bash
URL="https://blog.example.com/healthz"
CODE=$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "$URL")
if [ "$CODE" != "200" ]; then
  curl -s -X POST "https://你的机器人Webhook地址" \
    -H 'Content-Type: application/json' \
    -d "{\"msgtype\":\"text\",\"text\":{\"content\":\"博客异常：healthz 返回 $CODE，时间 $(date '+%F %T')\"}}"
fi
```

同样的思路可以加两条：磁盘使用率超 85%、证书剩余天数少于 15 天（宝塔「SSL」页有到期提示，
也可用 `openssl x509 -enddate -noout -in /www/server/panel/vhost/cert/blog.example.com/fullchain.pem` 自行判断）。

---

## 16. 性能调优

### 16.1 缓存分层

| 层 | 内容 | 失效方式 |
|---|---|---|
| 浏览器 | 文章页 HTML、静态资源 | Nuxt 资源带 hash 文件名，可长期缓存 |
| Nuxt SSR | 页面级缓存（如启用） | 重建容器 |
| Redis | 站点信息、文章列表、文章详情 | **版本号整体换 key**，不做 KEYS 扫描 |
| PostgreSQL | 查询结果 | 数据变更即失效 |

缓存策略刻意选择「版本号换代」而不是逐条删除：写操作只递增版本号，旧 key 自然过期，
避免 `KEYS *` 阻塞 Redis。调参入口在 `internal/cache`。

### 16.2 数据库

- 高频查询字段已有索引：`posts.slug`、`posts.status`、`comments.post_id`、`comments.status`；
- 阅读数不从 `view_logs` 聚合，而是 Redis 计数定时落 `view_daily`，避免页面访问打穿数据库；
- 数据量增长后（文章 > 5 万、评论 > 50 万）再考虑给 `posts.created_at` 加复合索引；
- 备份/恢复占用 IO，安排在凌晨 03:00（已内置）。

### 16.3 读者端

- SSR 直出，首屏不依赖客户端 JS 拉数据；
- 粒子背景是 Canvas 实现且仅在客户端挂载（`.client.vue`），首屏不阻塞；
- 图片使用 MinIO 原图，暂未接图片处理；若流量变大，建议在 CDN 侧开启图片瘦身或加一层缩略图；
- 字体使用系统字体栈，不额外拉取 web font。

### 16.4 网关与 Nginx

- 网关只做路径分流，不做压缩与缓存，交给宝塔 Nginx 与 CDN；
- 可在宝塔站点里开启 gzip/brotli 与 HTTP/2（面板「设置」→「配置文件」已有 http2 指令）；
- `client_max_body_size` 已放宽到 50m，图片再大建议先在管理端压缩。

### 16.5 容量参考

| 规模 | 建议配置 |
|---|---|
| 个人博客（< 1 万 PV/日） | 2 核 2G + 2G swap |
| 中等流量（1~5 万 PV/日） | 2 核 4G，前置 CDN |
| 构建频繁 | 4 核 8G，否则 Node 构建易 OOM |

---

## 17. 常见问答

**Q1：只想在本地写文章，不上服务器行不行？**

可以。本地 `make infra` + `go run` + `npm run dev` 就是完整功能，数据在本地容器卷里。
但要注意：本地卷删除即数据消失，重要内容要备份 `pgdata` 或导出 SQL。

**Q2：为什么文章阅读数不是实时跳变？**

阅读计数先进 Redis，再按周期聚合落库（`view_daily`）。这样单篇文章被频繁刷新时不会反复写库。
所以后台看板与前台数字可能有分钟级延迟，属正常现象。

**Q3：图片为什么必须走预签名直传，不经过 API？**

大图经过 API 会占用 Go 进程内存与带宽，且无法利用 Nginx/MinIO 的流式传输。
预签名让浏览器直接 PUT 到 MinIO，API 只负责签发一次性地址，成本最低。

**Q4：换域名要改哪些地方？**

`.env` 的 `PUBLIC_API_BASE`、`MINIO_PUBLIC_BASE_URL`（`ADMIN_BASE_PATH` 视路径而定），
宝塔站点与证书，以及 CDN（若有）。改完执行：

```bash
cd /www/wwwroot/blog/blog-api
docker compose up -d --build admin web   # 前端三项是构建期常量
docker compose up -d api                 # 图片公开地址是运行期变量
```

漏掉任何一项的典型症状：管理端请求打旧域名、图片地址还是 http、上传报 `SignatureDoesNotMatch`。

**Q5：换服务器怎么迁？**

```bash
# 旧机：导出
cd /www/wwwroot/blog/blog-api
docker compose exec backup-db /scripts/backup.sh
tar czf blog-move.tgz backups/ .env
# 迁移 blog-move.tgz 到新机后：还原目录、恢复 .env、docker compose up -d --build
# 再按 11.4 导入数据库，最后重配宝塔站点与证书记录
```

图片在 `miniodata` 卷里，需要一并打包（见 [11.2](#112-图片额外的异地备份)）。

**Q6：忘了管理端密码怎么办？**

改 `.env` 的 `ADMIN_PASSWORD` 后 `docker compose up -d api`，用新密码登录即可
（API 启动时以配置为准，不依赖数据库里的历史密码）。

**Q7：文档中心的内容怎么改？**

文档源文件在仓库根目录 `docs/`，每篇顶部有 `title / description / order`
三个字段控制标题、摘要与排序。改动后：

```bash
cd /www/wwwroot/blog && git pull
cd blog-api && docker compose up -d --build web
```

文档通过 Nuxt/Nitro 的 `serverAssets` 在**构建期打包**进镜像，只改 Markdown 也必须重建 `web` 容器，重启无效。

---

文档维护：部署相关的路径、端口、域名改动后，请同步更新本文第 1、3、7 章。
