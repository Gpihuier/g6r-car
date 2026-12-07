CONFIG ?= configs/app.local.yaml
COMPOSE := docker compose -f devlops/docker-compose.yml

.DELETE_ON_ERROR:
.PHONY: help dev run db-up up up-local stop

help:
	@printf '%s\n' \
		'make dev       启动本地 MySQL 和 Redis，在前台运行 Go 后端' \
		'make run       使用已有 MySQL 和 Redis 运行后端，可传 CONFIG=路径' \
		'make db-up     启动 MySQL (13306) 和 Redis (16379)' \
		'make up        在 Docker 中构建并启动完整应用' \
		'make up-local  使用本机 Go 构建并通过 Docker 启动完整应用' \
		'make stop      停止 Compose 服务，保留数据卷'

dev: db-up
	$(MAKE) run

run: $(CONFIG)
	go run ./cmd/server -config "$(CONFIG)"

# 首次本机运行时从 Compose 示例生成配置，后续启动沿用开发者的修改。
configs/app.local.yaml:
	@umask 077 && sed -e 's|"db:3306"|"127.0.0.1:13306"|' -e 's|"redis:6379"|"127.0.0.1:16379"|' configs/app.example.yaml > "$@"

db-up:
	$(COMPOSE) -f devlops/docker-compose.navicat.yml up -d --wait db redis

up:
	$(COMPOSE) up -d --build

up-local:
	./devlops/build-local.sh

stop:
	$(COMPOSE) stop
