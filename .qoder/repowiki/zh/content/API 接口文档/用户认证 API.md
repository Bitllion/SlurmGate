# 用户认证 API

<cite>
**本文引用的文件**   
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/views/Login.vue](file://web/src/views/Login.vue)
- [web/src/views/Register.vue](file://web/src/views/Register.vue)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖分析](#依赖分析)
7. [性能考虑](#性能考虑)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录](#附录)

## 简介
本文件面向后端与前端开发者，系统化文档化 Slurm Web 的用户认证相关 API，覆盖注册、登录、登出、密码重置等端点；说明 JWT 令牌生命周期、刷新机制与安全策略；提供请求/响应示例（成功与失败）、错误处理约定；并给出客户端集成指南、最佳实践与常见问题解决方案。

## 项目结构
认证能力由以下模块协作实现：
- 路由层：集中定义认证相关 HTTP 路由
- 处理器层：实现注册、登录、登出、密码重置等业务逻辑
- 中间件层：鉴权校验、审计、限流等横切关注点
- JWT 工具：签名、验签、签发与解析
- 数据模型：用户实体定义
- 前端集成：API 调用封装、状态管理与页面交互

```mermaid
graph TB
Client["浏览器/客户端"] --> Router["路由层<br/>router.go"]
Router --> AuthHandler["认证处理器<br/>handler/auth.go"]
AuthHandler --> JWTUtil["JWT 工具<br/>pkg/jwt/jwt.go"]
AuthHandler --> UserModel["用户模型<br/>model/user.go"]
Router --> AuthMW["鉴权中间件<br/>middleware/auth.go"]
AuthMW --> JWTUtil
```

图表来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)

章节来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)

## 核心组件
- 认证处理器：负责注册、登录、登出、密码重置等接口实现，包含参数校验、业务编排与统一响应封装。
- 鉴权中间件：在受保护资源访问前校验 JWT，提取用户上下文并注入到请求中。
- JWT 工具：提供令牌签发、验签、过期时间控制与密钥管理。
- 用户模型：定义用户字段、约束与序列化规则。
- 路由配置：将认证相关路径映射至处理器方法，并为受保护资源挂载鉴权中间件。

章节来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)

## 架构总览
下图展示一次典型“登录”流程的端到端调用链：客户端发起登录请求，路由分发至认证处理器，处理器验证凭据后签发 JWT，返回给客户端；后续受保护请求携带 JWT，经鉴权中间件校验后放行。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由层"
participant H as "认证处理器"
participant U as "用户模型"
participant J as "JWT 工具"
participant M as "鉴权中间件"
C->>R : "POST /api/auth/login"
R->>H : "调用登录处理函数"
H->>U : "查询/校验用户凭据"
U-->>H : "用户信息或错误"
H->>J : "签发 JWT(含过期时间)"
J-->>H : "token"
H-->>C : "返回 { token, 用户信息 }"
C->>R : "GET /api/protected (携带 Authorization : Bearer <token>)"
R->>M : "进入鉴权中间件"
M->>J : "验签并解析 token"
J-->>M : "用户上下文"
M-->>R : "通过/拒绝"
R-->>C : "受保护资源响应"
```

图表来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)

## 详细组件分析

### 认证处理器（注册、登录、登出、密码重置）
职责
- 接收并校验请求参数（用户名、密码、邮箱等）
- 执行业务逻辑（创建用户、校验凭据、更新密码等）
- 生成或销毁会话/令牌
- 返回统一格式的响应体

关键行为
- 注册：校验唯一性、密码强度，持久化用户，返回基础用户信息
- 登录：校验凭据，签发 JWT，返回 token 与必要用户信息
- 登出：服务端可维护黑名单或仅客户端失效（取决于实现），返回成功确认
- 密码重置：校验重置凭据（如邮箱验证码/令牌），更新密码并返回成功

请求/响应约定
- 请求头：Content-Type: application/json
- 响应体：统一包装，包含状态码、消息与数据体
- 错误：使用标准 HTTP 状态码与结构化错误体

章节来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)

#### 登录流程时序图
```mermaid
sequenceDiagram
participant FE as "前端"
participant API as "认证处理器"
participant DB as "用户模型/存储"
participant JWT as "JWT 工具"
FE->>API : "POST /api/auth/login {username,password}"
API->>DB : "根据用户名查找用户"
DB-->>API : "用户记录或不存在"
API->>API : "校验密码"
API->>JWT : "签发短期访问令牌"
JWT-->>API : "token"
API-->>FE : "{code,message,data : {token,user}}"
```

图表来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)

### 鉴权中间件
职责
- 从请求头提取 Authorization: Bearer <token>
- 使用 JWT 工具验签并解析载荷
- 将用户上下文注入到请求对象
- 对未认证或无效令牌返回 401/403

权限验证流程
- 无 token：直接拒绝
- token 无效/过期：拒绝
- token 有效：放行并注入用户信息

章节来源
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)

#### 鉴权中间件流程图
```mermaid
flowchart TD
Start(["进入中间件"]) --> Extract["提取 Authorization 头"]
Extract --> HasToken{"是否存在 Bearer Token?"}
HasToken --> |否| Deny401["返回 401 未认证"]
HasToken --> |是| Verify["使用 JWT 验签并解析"]
Verify --> Valid{"是否有效且未过期?"}
Valid --> |否| Deny403["返回 403 禁止访问"]
Valid --> |是| Inject["注入用户上下文到请求"]
Inject --> Next["继续下游处理"]
Deny401 --> End(["结束"])
Deny403 --> End
Next --> End
```

图表来源
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)

### JWT 工具
职责
- 签发：基于密钥与过期时间生成 token
- 验签：校验签名、有效期与必要声明
- 解析：提取用户标识与角色等信息
- 安全：支持密钥轮换、最小权限声明

生命周期与刷新机制
- 访问令牌：短生命周期（例如分钟级），用于快速鉴权
- 刷新令牌：长生命周期（例如天级），用于换取新的访问令牌
- 刷新流程：客户端用刷新令牌调用刷新端点，服务端校验后签发新访问令牌
- 安全策略：建议启用 HTTPS、设置 SameSite/Cookie 属性（若使用 Cookie）、限制刷新次数与频率、记录审计日志

章节来源
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)

#### 令牌刷新序列图
```mermaid
sequenceDiagram
participant FE as "前端"
participant API as "认证处理器"
participant JWT as "JWT 工具"
FE->>API : "POST /api/auth/refresh {refresh_token}"
API->>JWT : "校验刷新令牌"
JWT-->>API : "解析用户信息"
API->>JWT : "签发新的访问令牌"
JWT-->>API : "新 token"
API-->>FE : "{access_token, expires_in}"
```

图表来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)

### 用户模型
职责
- 定义用户字段（用户名、邮箱、密码哈希、角色等）
- 提供序列化/反序列化与校验规则
- 作为认证与授权的数据载体

章节来源
- [server/internal/model/user.go](file://server/internal/model/user.go)

### 路由配置
职责
- 将认证相关路径映射到处理器方法
- 为受保护资源挂载鉴权中间件
- 组织分组与版本前缀（如 /api/auth）

章节来源
- [server/internal/router/router.go](file://server/internal/router/router.go)

## 依赖分析
- 处理器依赖：用户模型、JWT 工具、统一响应封装
- 中间件依赖：JWT 工具、请求上下文
- 路由依赖：处理器与中间件
- 前端依赖：API 封装、状态管理、视图组件

```mermaid
graph LR
Router["路由层"] --> Handler["认证处理器"]
Router --> MW["鉴权中间件"]
Handler --> Model["用户模型"]
Handler --> JWT["JWT 工具"]
MW --> JWT
FE_API["前端 API 封装"] --> FE_Store["前端状态管理"]
FE_Store --> FE_View["前端视图"]
```

图表来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/views/Login.vue](file://web/src/views/Login.vue)
- [web/src/views/Register.vue](file://web/src/views/Register.vue)

章节来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/views/Login.vue](file://web/src/views/Login.vue)
- [web/src/views/Register.vue](file://web/src/views/Register.vue)

## 性能考虑
- 避免在鉴权路径进行重型 I/O，尽量缓存热点用户信息
- 合理设置 JWT 过期时间，平衡安全与用户体验
- 刷新令牌应限制频率与并发，防止重放攻击
- 对认证接口实施速率限制，防止暴力破解
- 使用连接池与异步处理提升吞吐

## 故障排查指南
常见错误与定位
- 401 未认证：检查 Authorization 头格式与 token 是否过期
- 403 禁止访问：检查 token 权限与资源访问策略
- 400 参数错误：检查请求体字段完整性与格式
- 500 服务器错误：查看后端日志与堆栈

排查步骤
- 确认路由是否正确挂载鉴权中间件
- 核对 JWT 密钥配置与算法一致性
- 检查前端是否正确保存与发送 token
- 开启调试日志，捕获完整请求/响应

章节来源
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)

## 结论
本认证方案以 JWT 为核心，结合鉴权中间件与统一响应封装，实现了清晰的注册、登录、登出与密码重置流程。通过合理的令牌生命周期与刷新机制，兼顾安全性与可用性。前端按本文档集成可实现稳定可靠的认证体验。

## 附录

### API 端点清单与示例

- 注册
  - 方法：POST
  - URL：/api/auth/register
  - 请求体：用户名、密码、邮箱
  - 成功响应：{ code, message, data: { user } }
  - 失败场景：用户名已存在、密码不合规、邮箱重复

- 登录
  - 方法：POST
  - URL：/api/auth/login
  - 请求体：用户名、密码
  - 成功响应：{ code, message, data: { token, user } }
  - 失败场景：凭据错误、账户锁定

- 登出
  - 方法：POST
  - URL：/api/auth/logout
  - 请求体：无或可选 token
  - 成功响应：{ code, message }
  - 失败场景：token 无效

- 密码重置
  - 方法：POST
  - URL：/api/auth/password/reset
  - 请求体：邮箱或重置令牌、新密码
  - 成功响应：{ code, message }
  - 失败场景：重置令牌过期、邮箱不存在

- 刷新令牌
  - 方法：POST
  - URL：/api/auth/refresh
  - 请求体：refresh_token
  - 成功响应：{ code, message, data: { access_token, expires_in } }
  - 失败场景：刷新令牌无效或过期

- 受保护资源示例
  - 方法：GET
  - URL：/api/profile
  - 请求头：Authorization: Bearer <access_token>
  - 成功响应：{ code, message, data: { profile } }
  - 失败场景：未认证、权限不足

章节来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)

### 客户端集成指南（前端）
- 登录成功后保存 access_token 与 refresh_token（推荐内存或安全存储）
- 在每个受保护请求的 Header 中附加 Authorization: Bearer <access_token>
- 监听 401 响应，自动调用刷新接口获取新 access_token，并重试原请求
- 登出时清除本地 token 并跳转登录页
- 使用统一的错误处理拦截器，提示用户友好错误信息

章节来源
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/views/Login.vue](file://web/src/views/Login.vue)
- [web/src/views/Register.vue](file://web/src/views/Register.vue)

### 最佳实践
- 强制 HTTPS，避免明文传输
- 使用强随机密钥与合适的签名算法
- 最小化 JWT 载荷，敏感信息不放 token
- 实施速率限制与账号锁定策略
- 记录认证审计日志，便于追踪与取证

### 常见问题
- Token 丢失：检查浏览器存储与跨域配置
- 刷新失败：确认刷新令牌未过期且未被吊销
- 跨域问题：正确配置 CORS 与 Cookie 属性（如使用 Cookie 模式）
- 多设备登录：设计令牌黑名单或会话中心化管理