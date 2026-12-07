# g6r-car 基础服务

Go 1.27.4 模块化单体，使用 Gin、GORM、MySQL 8 和 Redis。启动时连接数据库和 Redis，装配 HTTP 中间件并开放健康检查和 Swagger 文档。业务重写前，服务可以在空数据库上独立运行。

## 启动

在仓库根目录运行 `make dev`。它启动本地 MySQL 和 Redis，首次生成 `configs/app.local.yaml`，然后在前台运行 Go 服务。需要整体通过 Docker 启动时，运行 `make up`。启动后打开 [Swagger 文档](http://127.0.0.1:8080/docs)。

| 用途 | 命令或地址 |
| --- | --- |
| 使用已有 MySQL 和 Redis | `make run CONFIG=configs/app.local.yaml` |
| 只启动本机开发依赖 | `make db-up` |
| MySQL / Navicat | `127.0.0.1:13306`，库名 `g6r-car`，本地账号和密码均为 `root` |
| Redis | `127.0.0.1:16379`，默认 DB 0 |
| 停止本地服务 | 前台服务按 Ctrl+C，Compose 服务运行 `make stop` |

Compose 内的应用通过 `db:3306`、`redis:6379` 连接依赖。数据库使用独立的 `service-db` 卷。自定义配置可从 [配置样例](configs/app.example.yaml) 复制，已有本机配置应对照样例更新。

## 服务接口

| 接口 | 行为 |
| --- | --- |
| `GET /health/live` | 进程可接收 HTTP 请求时返回 200 |
| `GET /health/ready` | MySQL 和 Redis 均可用时返回 200，依赖不可用时返回 503 |
| `GET /docs`、`GET /docs/openapi.json` | 本地 Swagger UI 与按实际启用路由生成的 OpenAPI 文档 |

访问日志包含路由、耗时、状态码和追踪编号，客户端可从 `X-Trace-ID` 获取同一编号。配置 `cors_origin` 可允许指定的浏览器前端来源。配置文件保存后会重新校验和装配依赖，新配置就绪后才切换流量。日志位于 `runtime/slog/{server,app,mysql}/YYYYMMDD.log`。

### JWT 与角色权限

需要验证认证基础设施时，向 Go 进程或 Compose 提供 `G6R_JWT_SECRET`，使用至少 32 字节的随机密钥。各实例共享同一密钥、签发方 `g6r-car` 和持久化 Redis。启动后，Swagger 会列出以下接口。

| 接口 | 所需权限 |
| --- | --- |
| `GET /api/v1/session` | 已认证用户查看自己的身份 |
| `DELETE /api/v1/session` | 已认证用户撤销本次登录，撤销标记保留至 JWT 到期 |
| `GET /api/v1/diagnostics` | `operator` 角色查看 MySQL 和 Redis 的可用状态 |

签发入口留给后续身份模块。当前基础库提供 `jwtx.Signer.Issue` 和验签方法。Casbin 策略在 `internal/access/policy.csv`，请求时从 Redis 读取角色，未分配角色的有效身份使用 `authenticated`。受保护接口按直连来源限流，每分钟最多 120 次，多个实例共享计数。

## 工程目录

| 目录 | 职责 |
| --- | --- |
| `cmd/server` | 解析启动参数，处理退出信号和退出码 |
| `internal/server` | Wire 装配、Gin 路由、依赖探测、配置热更新与优雅停机 |
| `internal/config`、`internal/logging`、`internal/storage` | YAML 配置、结构化日志、MySQL 和 Redis 连接池 |
| `internal/access` | Casbin 角色策略、限流和共享撤销状态 |
| `pkg` | 公共封装按原 Go 包名加 `x` 命名，如 `ginx`、`gormx`、`jwtx`、`casbinx`、`redisx` |
| `_archive/demo` | 旧车行业务后端源码和 SQL，供重写时参考 |
| `web`、`miniapp` | 原电脑后台和微信小程序源码，待业务重写时接入 |
| `devlops` | 基础服务容器镜像和 Compose 配置 |

## 开发验证

修改依赖装配后，运行 `go tool wire ./internal/server` 更新生成文件。日常编译直接使用已生成的代码。

```sh
go vet ./...
go test -race ./...
```

单元测试使用独立的临时 Redis 测试服务，覆盖 JWT 签名与过期、跨实例角色与撤销、限流、依赖故障时的健康状态和条件路由。后端开发遵循仓库 [g6r-go-backend 技能](.agents/skills/g6r-go-backend/SKILL.md)。
