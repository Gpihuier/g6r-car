# 项目开发规范

编写或审查 Go 后端，以及为 Go、Vue 或微信小程序编写或审查代码注释时，使用仓库技能 [g6r-go-backend](.agents/skills/g6r-go-backend/SKILL.md)。后端按 [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) 组织代码，HTTP 使用 Gin，数据访问使用 GORM，Go 版本以 `go.mod` 为准。

后端采用单体架构，所有业务模块编译为一个 Go 可执行文件，在同一进程内通过 Go 包直接调用。按单体部署需求实现功能，不预留微服务兼容层。

`cmd/server/main.go` 只解析启动参数、处理进程信号和退出码。HTTP 服务的启动、配置热更新、资源管理与停机逻辑放在 `internal/server`。

与车行业务无关、可复用的 Go 包放在 `pkg` 下；零散的通用辅助函数放在 `pkg/utlis`。

封装标准库或第三方库时，目录名与 Go 包名一致，使用原包名加小写 `x`，例如 `pkg/ginx` 和 `pkg/gormx`。车行权限、车源和预约等业务代码放在 `internal`。
