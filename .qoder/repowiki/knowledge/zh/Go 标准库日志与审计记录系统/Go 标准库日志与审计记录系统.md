---
kind: logging_system
name: Go 标准库日志与审计记录系统
category: logging_system
scope:
    - '**'
source_files:
    - server/cmd/server/main.go
    - server/internal/repository/db.go
    - server/internal/middleware/audit.go
---

本项目的日志系统由两部分组成：后端使用 Go 标准库 `log` 包进行进程级输出，以及通过数据库持久化的结构化审计日志。前端未实现独立的日志收集机制。

**后端日志框架与输出**
- 所有业务代码（main、handler、collector、repository）均直接使用 `import "log"` 调用 `log.Println`、`log.Printf`、`log.Fatalf` 等标准库函数，未引入第三方日志框架（如 logrus、zap、slog）。
- 日志输出目标为标准错误流（stderr），未配置自定义输出重定向或文件写入。
- GORM 的 SQL 日志通过 `gorm.io/gorm/logger` 单独控制：默认 Warn 级别，当数据库名为 `slurm_web` 时降级为 Info 级别，便于开发调试。

**审计日志系统**
- 审计日志不写入文本文件，而是通过 `internal/middleware/audit.go` 中的 `Audit(action, resource)` Gin 中间件捕获请求上下文，将操作信息以结构化 JSON 形式存入 MySQL 的 `audit_logs` 表。
- 审计字段包括 method、path、status、request_ip、request_body（≤4096 字节）、用户 ID、用户名、动作、资源、IP 地址和时间戳。
- 响应体通过自定义 `AuditResponseWriter` 包装 `gin.ResponseWriter` 进行拦截读取。

**约定与约束**
- 启动阶段关键错误使用 `log.Fatalf` 直接终止进程（配置加载、数据库初始化、服务器启动失败）。
- 非致命警告使用 `log.Printf` 输出（如 seed admin 失败、websocket upgrade 错误）。
- 无全局日志级别配置开关，所有日志均为控制台输出，无法按模块或级别过滤。
- 审计日志仅在有认证用户时记录（`GetUserID(c) == 0` 时跳过）。