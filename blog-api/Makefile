.PHONY: run tidy up down logs infra

# ---- 本地开发 ----
# 依赖服务跑容器（PG / Redis / Meilisearch / MinIO，端口映射到宿主机）
infra:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d postgres redis meilisearch minio

# 后端：go run 即可，自动加载 .env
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
