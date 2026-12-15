.PHONY: run tidy up down logs infra dev-api

# ---- 本地开发（推荐）：依赖跑容器，前后端跑本机热更新 ----
# 1) 启动 PG / Redis / Meilisearch / MinIO
infra:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d postgres redis meilisearch minio

# 2) 启动后端（读 .env，MinIO 指向宿主机映射端口）
dev-api:
	@set -a; . ./.env; set +a; \
	MINIO_ENDPOINT=127.0.0.1:9002 \
	MINIO_ACCESS_KEY="$$MINIO_ROOT_USER" \
	MINIO_SECRET_KEY="$$MINIO_ROOT_PASSWORD" \
	go run ./cmd/server

# 直接 go run 也可以，会自动加载 .env；但 MinIO 需按上面方式指定宿主机地址
run:
	go run ./cmd/server

tidy:
	go mod tidy

# ---- 全容器部署 ----
up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f api
