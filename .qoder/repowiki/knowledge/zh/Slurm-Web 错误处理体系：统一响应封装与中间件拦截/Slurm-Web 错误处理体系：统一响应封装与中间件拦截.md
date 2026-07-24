---
kind: error_handling
name: Slurm-Web 错误处理体系：统一响应封装与中间件拦截
category: error_handling
scope:
    - '**'
source_files:
    - server/internal/pkg/response/response.go
    - server/internal/middleware/auth.go
    - server/internal/middleware/ratelimit.go
    - web/src/api/index.ts
    - server/internal/handler/admin.go
    - server/internal/handler/auth.go
---

## 1. 系统/方法概述
后端采用 Go + Gin，通过统一的 `response` 包集中定义 HTTP 响应格式与错误码，所有 Handler 和中间件均通过该包返回结构化 JSON；前端基于 axios 拦截器对后端响应进行统一解析、提示与路由跳转。整个项目未使用自定义 error 类型或 panic/recover 机制，错误以返回值形式在调用链中传递，最终由 Handler 层转换为 HTTP 响应。

## 2. 核心文件与位置
- 后端统一响应封装：`server/internal/pkg/response/response.go`
- 认证与权限中间件（401/403）：`server/internal/middleware/auth.go`
- 限流中间件（429）：`server/internal/middleware/ratelimit.go`
- 审计日志中间件：`server/internal/middleware/audit.go`
- 前端 axios 拦截器（全局错误处理）：`web/src/api/index.ts`
- 典型 Handler 用法示例：`server/internal/handler/admin.go`、`server/internal/handler/auth.go`

## 3. 架构与约定
- 统一响应结构体 `Response{Code, Message, Data}` 作为所有 API 的固定 JSON 格式，成功路径使用 `response.Success` / `response.Page`，失败路径使用 `response.Error` 及其便捷方法 `BadRequest`、`Unauthorized`、`Forbidden`、`NotFound`、`InternalError`。
- 中间件负责横切错误场景：
  - `Auth` 中间件校验 Authorization 头与 JWT，失败时返回 401 并 `c.Abort()` 中断后续处理。
  - `AdminOnly` 中间件校验角色，非 admin 返回 403。
  - `LoginLimit` / `NormalLimit` 基于令牌桶实现按 IP/用户维度的请求频率限制，超限返回 429。
- Handler 层仅做业务编排与参数校验，所有错误通过 `response.*` 函数返回，不直接操作 `c.JSON`。
- 前端 axios 实例在 `/api/v1` 基址下统一注入 `Authorization: Bearer <token>` 请求头；响应拦截器根据 `res.code !== 200` 判定业务错误，结合 HTTP 状态码（401/403/429）触发 Element Plus 消息提示与路由跳转（如 401 清除 token 并跳回登录）。

## 4. 约定与约束
- **禁止直接使用 `c.JSON`**：所有响应必须经由 `response` 包提供的函数，保证 Code/Message/Data 三字段一致。
- **HTTP 状态码与业务码分离**：`Error(c, httpStatus, code, message)` 允许独立设置 HTTP 状态码与业务 code，当前 429 即体现此设计。
- **中间件内一律调用 `c.Abort()`**：认证失败、权限不足、限流超限时立即终止请求链，避免进入下游 Handler。
- **错误信息字符串化**：Handler 中对底层 error 的处理采用 `err.Error()` 拼接至 message，未定义领域错误类型或 sentinel error。
- **无 panic/recover**：全仓库未发现 `panic` 或 `recover` 的使用，错误均以返回值向上冒泡，由 Handler 层统一转为 HTTP 响应。
- **前端错误处理一致性**：axios 响应拦截器对所有非 200 响应统一弹出 `ElMessage.error`，并按状态码执行特定逻辑（401 登出重定向、403 权限提示、429 限流提示），网络异常则提示“网络连接失败”。