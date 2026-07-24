# API 接口文档

<cite>
**本文引用的文件**   
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/middleware/ratelimit.go](file://server/internal/middleware/ratelimit.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/model/base.go](file://server/internal/model/base.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/model/audit_log.go](file://server/internal/model/audit_log.go)
- [server/internal/config/config.go](file://server/internal/config/config.go)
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
本文件为 Slurm Web 后端服务的 RESTful API 接口文档，覆盖用户认证、作业管理、文件操作、系统监控与管理员功能等公共接口。文档包含：
- 每个端点的 HTTP 方法、URL 模式、请求/响应模型与认证要求
- 参数说明、返回值定义、错误码与处理策略
- 实际请求/响应示例（以路径引用代替具体代码）
- 状态码说明与安全建议
- 客户端实现指南、性能优化建议与调试工具使用
- API 版本管理、向后兼容性与迁移指南

## 项目结构
后端采用 Go 语言开发，路由集中在 router 模块，处理器 handler 按功能域划分，中间件负责鉴权与限流，通用响应体与 JWT 工具位于 pkg 层，数据模型位于 model 层，Slurm 客户端封装在 pkg/slurm。

```mermaid
graph TB
Client["客户端"] --> Router["路由注册<br/>router.go"]
Router --> AuthH["认证处理器<br/>handler/auth.go"]
Router --> JobH["作业处理器<br/>handler/job.go"]
Router --> FileH["文件处理器<br/>handler/file.go"]
Router --> AdminH["管理员处理器<br/>handler/admin.go"]
Router --> DashH["仪表盘处理器<br/>handler/dashboard.go"]
AuthH --> MWAuth["鉴权中间件<br/>middleware/auth.go"]
AuthH --> JWT["JWT 工具<br/>pkg/jwt/jwt.go"]
JobH --> Slurm["Slurm 客户端<br/>pkg/slurm/client.go"]
FileH --> FS["文件系统"]
AdminH --> DB["数据库/审计日志<br/>model/*"]
DashH --> Slurm
DashH --> DB
```

图表来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/model/audit_log.go](file://server/internal/model/audit_log.go)

章节来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/middleware/ratelimit.go](file://server/internal/middleware/ratelimit.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/model/base.go](file://server/internal/model/base.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/model/audit_log.go](file://server/internal/model/audit_log.go)
- [server/internal/config/config.go](file://server/internal/config/config.go)

## 核心组件
- 路由注册：集中定义所有 REST 端点与中间件挂载位置。
- 鉴权中间件：校验请求令牌、注入用户上下文。
- JWT 工具：签发、解析与刷新令牌。
- 统一响应体：标准化成功/失败返回结构。
- Slurm 客户端：封装集群命令与查询。
- 数据模型：用户、审计日志、基础实体等。

章节来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/model/base.go](file://server/internal/model/base.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/model/audit_log.go](file://server/internal/model/audit_log.go)

## 架构总览
下图展示一次典型受保护 API 的调用链：客户端携带令牌访问受保护路由，鉴权中间件校验令牌并注入用户信息，处理器执行业务逻辑，必要时调用 Slurm 客户端或读写数据库，最终通过统一响应体返回结果。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由"
participant M as "鉴权中间件"
participant H as "业务处理器"
participant S as "Slurm 客户端"
participant D as "数据库/存储"
C->>R : "HTTP 请求(含 Authorization)"
R->>M : "转发请求"
M->>M : "校验令牌/权限"
M-->>R : "注入用户上下文"
R->>H : "调用处理器"
alt "需要集群资源"
H->>S : "执行 Slurm 命令/查询"
S-->>H : "返回结果"
end
alt "需要持久化"
H->>D : "读写数据"
D-->>H : "返回结果"
end
H-->>C : "统一响应体"
```

图表来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)

## 详细组件分析

### 认证相关 API
- 登录
  - 方法：POST
  - 路径：/api/v1/auth/login
  - 认证：无
  - 请求体：用户名、密码
  - 响应体：访问令牌、过期时间、用户基本信息
  - 状态码：200 成功；401 凭据无效；429 频率限制
  - 安全：建议启用速率限制与最小密码强度校验
  - 参考实现路径：[登录处理器](file://server/internal/handler/auth.go)

- 注册
  - 方法：POST
  - 路径：/api/v1/auth/register
  - 认证：无
  - 请求体：用户名、邮箱、密码、可选角色
  - 响应体：新用户 ID、创建时间
  - 状态码：201 创建成功；400 参数校验失败；409 用户名已存在
  - 参考实现路径：[注册处理器](file://server/internal/handler/auth.go)

- 刷新令牌
  - 方法：POST
  - 路径：/api/v1/auth/refresh
  - 认证：需携带刷新令牌
  - 请求体：刷新令牌
  - 响应体：新的访问令牌
  - 状态码：200 成功；401 令牌无效
  - 参考实现路径：[刷新令牌处理器](file://server/internal/handler/auth.go)、[JWT 工具](file://server/internal/pkg/jwt/jwt.go)

- 登出
  - 方法：POST
  - 路径：/api/v1/auth/logout
  - 认证：需携带访问令牌
  - 响应体：成功标志
  - 状态码：200 成功；401 未认证
  - 参考实现路径：[登出处理器](file://server/internal/handler/auth.go)

- 获取当前用户信息
  - 方法：GET
  - 路径：/api/v1/auth/me
  - 认证：需携带访问令牌
  - 响应体：用户基本信息
  - 状态码：200 成功；401 未认证
  - 参考实现路径：[当前用户处理器](file://server/internal/handler/auth.go)

- 更新个人信息
  - 方法：PUT
  - 路径：/api/v1/auth/profile
  - 认证：需携带访问令牌
  - 请求体：可更新的字段（如昵称、邮箱）
  - 响应体：更新后的用户信息
  - 状态码：200 成功；400 参数校验失败；401 未认证
  - 参考实现路径：[个人资料处理器](file://server/internal/handler/auth.go)

- 修改密码
  - 方法：PUT
  - 路径：/api/v1/auth/password
  - 认证：需携带访问令牌
  - 请求体：旧密码、新密码
  - 响应体：成功标志
  - 状态码：200 成功；400 参数校验失败；401 未认证；403 权限不足
  - 参考实现路径：[密码修改处理器](file://server/internal/handler/auth.go)

- 鉴权中间件
  - 作用：校验 Authorization 头中的 Bearer 令牌，解析用户上下文并注入到请求中
  - 参考实现路径：[鉴权中间件](file://server/internal/middleware/auth.go)、[JWT 工具](file://server/internal/pkg/jwt/jwt.go)

章节来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)

### 作业管理 API
- 提交作业
  - 方法：POST
  - 路径：/api/v1/jobs
  - 认证：需携带访问令牌
  - 请求体：作业描述（名称、队列、节点数、CPU/GPU、内存、运行脚本或模板 ID）
  - 响应体：作业 ID、提交时间、状态
  - 状态码：201 提交成功；400 参数校验失败；401 未认证；403 权限不足；429 频率限制
  - 参考实现路径：[提交作业处理器](file://server/internal/handler/job.go)、[Slurm 客户端](file://server/internal/pkg/slurm/client.go)

- 列出作业
  - 方法：GET
  - 路径：/api/v1/jobs
  - 认证：需携带访问令牌
  - 查询参数：状态过滤、分页、排序
  - 响应体：作业列表、总数、页码
  - 状态码：200 成功；401 未认证
  - 参考实现路径：[作业列表处理器](file://server/internal/handler/job.go)、[Slurm 客户端](file://server/internal/pkg/slurm/client.go)

- 获取作业详情
  - 方法：GET
  - 路径：/api/v1/jobs/{job_id}
  - 认证：需携带访问令牌
  - 路径参数：作业 ID
  - 响应体：作业详细信息（状态、节点、资源占用、输出日志路径）
  - 状态码：200 成功；404 不存在；401 未认证
  - 参考实现路径：[作业详情处理器](file://server/internal/handler/job.go)、[Slurm 客户端](file://server/internal/pkg/slurm/client.go)

- 取消作业
  - 方法：DELETE
  - 路径：/api/v1/jobs/{job_id}
  - 认证：需携带访问令牌
  - 路径参数：作业 ID
  - 响应体：操作结果
  - 状态码：200 成功；404 不存在；401 未认证；403 权限不足
  - 参考实现路径：[取消作业处理器](file://server/internal/handler/job.go)、[Slurm 客户端](file://server/internal/pkg/slurm/client.go)

- 批量操作
  - 方法：POST
  - 路径：/api/v1/jobs/batch
  - 认证：需携带访问令牌
  - 请求体：操作类型（取消/重调度）、作业 ID 列表
  - 响应体：批量操作结果
  - 状态码：200 成功；400 参数校验失败；401 未认证；403 权限不足
  - 参考实现路径：[批量作业处理器](file://server/internal/handler/job.go)、[Slurm 客户端](file://server/internal/pkg/slurm/client.go)

- 作业模板
  - 方法：GET /api/v1/templates
  - 方法：POST /api/v1/templates
  - 方法：GET /api/v1/templates/{template_id}
  - 方法：PUT /api/v1/templates/{template_id}
  - 方法：DELETE /api/v1/templates/{template_id}
  - 认证：需携带访问令牌
  - 请求体/响应体：模板名称、描述、默认参数、JSON 配置
  - 状态码：200/201/204 成功；400/404/401/403 相应错误
  - 参考实现路径：[模板处理器](file://server/internal/handler/template.go)、[模板模型](file://server/internal/model/job_template.go)

章节来源
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/template.go](file://server/internal/handler/template.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/model/job_template.go](file://server/internal/model/job_template.go)

### 文件操作 API
- 列出目录
  - 方法：GET
  - 路径：/api/v1/files
  - 认证：需携带访问令牌
  - 查询参数：路径、递归、显示隐藏
  - 响应体：文件/目录列表（名称、大小、修改时间、类型）
  - 状态码：200 成功；400 路径非法；401 未认证；403 权限不足
  - 参考实现路径：[文件列表处理器](file://server/internal/handler/file.go)

- 上传文件
  - 方法：POST
  - 路径：/api/v1/files/upload
  - 认证：需携带访问令牌
  - 请求体：multipart/form-data，字段 file
  - 响应体：上传结果（路径、大小、哈希）
  - 状态码：201 上传成功；400 参数错误；401 未认证；403 权限不足；413 文件过大
  - 参考实现路径：[文件上传处理器](file://server/internal/handler/file.go)

- 下载文件
  - 方法：GET
  - 路径：/api/v1/files/download
  - 认证：需携带访问令牌
  - 查询参数：路径
  - 响应体：二进制流
  - 状态码：200 成功；404 不存在；401 未认证；403 权限不足
  - 参考实现路径：[文件下载处理器](file://server/internal/handler/file.go)

- 删除文件/目录
  - 方法：DELETE
  - 路径：/api/v1/files
  - 认证：需携带访问令牌
  - 查询参数：路径
  - 响应体：删除结果
  - 状态码：200 成功；404 不存在；401 未认证；403 权限不足
  - 参考实现路径：[文件删除处理器](file://server/internal/handler/file.go)

- 移动/重命名
  - 方法：PUT
  - 路径：/api/v1/files/rename
  - 认证：需携带访问令牌
  - 请求体：源路径、目标路径
  - 响应体：操作结果
  - 状态码：200 成功；400 参数错误；401 未认证；403 权限不足；409 冲突
  - 参考实现路径：[文件重命名处理器](file://server/internal/handler/file.go)

- 复制
  - 方法：POST
  - 路径：/api/v1/files/copy
  - 认证：需携带访问令牌
  - 请求体：源路径、目标路径
  - 响应体：操作结果
  - 状态码：200 成功；400 参数错误；401 未认证；403 权限不足；409 冲突
  - 参考实现路径：[文件复制处理器](file://server/internal/handler/file.go)

章节来源
- [server/internal/handler/file.go](file://server/internal/handler/file.go)

### 系统监控 API
- 集群概览
  - 方法：GET
  - 路径：/api/v1/dashboard/cluster
  - 认证：需携带访问令牌
  - 响应体：节点数量、作业队列长度、资源利用率摘要
  - 状态码：200 成功；401 未认证
  - 参考实现路径：[集群概览处理器](file://server/internal/handler/dashboard.go)、[Slurm 客户端](file://server/internal/pkg/slurm/client.go)

- 节点列表
  - 方法：GET
  - 路径：/api/v1/dashboard/nodes
  - 认证：需携带访问令牌
  - 查询参数：状态过滤、分页
  - 响应体：节点列表（名称、状态、CPU/内存/磁盘使用率）
  - 状态码：200 成功；401 未认证
  - 参考实现路径：[节点列表处理器](file://server/internal/handler/dashboard.go)、[Slurm 客户端](file://server/internal/pkg/slurm/client.go)

- 作业统计
  - 方法：GET
  - 路径：/api/v1/dashboard/jobs/stats
  - 认证：需携带访问令牌
  - 查询参数：时间范围、分组维度
  - 响应体：作业数量、平均等待时间、完成比率
  - 状态码：200 成功；401 未认证
  - 参考实现路径：[作业统计处理器](file://server/internal/handler/dashboard.go)、[Slurm 客户端](file://server/internal/pkg/slurm/client.go)

- 资源历史
  - 方法：GET
  - 路径：/api/v1/dashboard/history
  - 认证：需携带访问令牌
  - 查询参数：指标类型、时间粒度、起止时间
  - 响应体：时序数据点
  - 状态码：200 成功；401 未认证
  - 参考实现路径：[资源历史处理器](file://server/internal/handler/dashboard.go)、[资源历史模型](file://server/internal/model/resource_history.go)

章节来源
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/model/resource_history.go](file://server/internal/model/resource_history.go)

### 管理员功能 API
- 用户管理
  - 方法：GET /api/v1/admin/users
  - 方法：POST /api/v1/admin/users
  - 方法：GET /api/v1/admin/users/{user_id}
  - 方法：PUT /api/v1/admin/users/{user_id}
  - 方法：DELETE /api/v1/admin/users/{user_id}
  - 认证：需管理员令牌
  - 请求体/响应体：用户基本信息、角色、状态
  - 状态码：200/201/204 成功；400/404/401/403 相应错误
  - 参考实现路径：[管理员用户处理器](file://server/internal/handler/admin.go)、[用户模型](file://server/internal/model/user.go)

- 审计日志
  - 方法：GET /api/v1/admin/audit-logs
  - 认证：需管理员令牌
  - 查询参数：时间范围、操作类型、用户、分页
  - 响应体：审计条目列表（时间、用户、动作、资源、结果）
  - 状态码：200 成功；401 未认证
  - 参考实现路径：[审计日志处理器](file://server/internal/handler/admin.go)、[审计日志模型](file://server/internal/model/audit_log.go)

- 系统配置
  - 方法：GET /api/v1/admin/config
  - 方法：PUT /api/v1/admin/config
  - 认证：需管理员令牌
  - 请求体/响应体：键值对配置项
  - 状态码：200 成功；400 参数错误；401 未认证；403 权限不足
  - 参考实现路径：[配置处理器](file://server/internal/handler/admin.go)、[配置模型](file://server/internal/config/config.go)

- 节点管理
  - 方法：GET /api/v1/admin/nodes
  - 方法：PUT /api/v1/admin/nodes/{node_id}/state
  - 认证：需管理员令牌
  - 请求体：节点状态（空闲/下线/维护）
  - 响应体：操作结果
  - 状态码：200 成功；400 参数错误；401 未认证；403 权限不足；404 不存在
  - 参考实现路径：[节点管理处理器](file://server/internal/handler/admin.go)、[Slurm 客户端](file://server/internal/pkg/slurm/client.go)

章节来源
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/model/audit_log.go](file://server/internal/model/audit_log.go)
- [server/internal/config/config.go](file://server/internal/config/config.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)

### 终端会话 API
- 建立终端会话
  - 方法：POST
  - 路径：/api/v1/terminal
  - 认证：需携带访问令牌
  - 请求体：主机名、命令参数
  - 响应体：会话 ID、连接地址
  - 状态码：201 创建成功；400 参数错误；401 未认证；403 权限不足
  - 参考实现路径：[终端处理器](file://server/internal/handler/terminal.go)

- 关闭终端会话
  - 方法：DELETE
  - 路径：/api/v1/terminal/{session_id}
  - 认证：需携带访问令牌
  - 路径参数：会话 ID
  - 响应体：关闭结果
  - 状态码：200 成功；404 不存在；401 未认证
  - 参考实现路径：[终端处理器](file://server/internal/handler/terminal.go)

章节来源
- [server/internal/handler/terminal.go](file://server/internal/handler/terminal.go)

### 统一响应体与错误码
- 统一响应体结构
  - 字段：code（数字）、message（字符串）、data（任意对象）
  - 用途：所有 API 返回统一格式，便于前端处理
  - 参考实现路径：[统一响应体](file://server/internal/pkg/response/response.go)

- 常见状态码
  - 200：成功
  - 201：创建成功
  - 204：删除成功（无内容）
  - 400：请求参数错误
  - 401：未认证或令牌无效
  - 403：权限不足
  - 404：资源不存在
  - 409：资源冲突
  - 413：请求体过大
  - 429：频率限制
  - 500：服务器内部错误

- 鉴权中间件
  - 作用：校验 Authorization 头中的 Bearer 令牌，解析用户上下文并注入到请求中
  - 参考实现路径：[鉴权中间件](file://server/internal/middleware/auth.go)、[JWT 工具](file://server/internal/pkg/jwt/jwt.go)

章节来源
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)

### 数据模型
- 基础实体
  - 字段：ID、创建时间、更新时间、是否删除
  - 参考实现路径：[基础模型](file://server/internal/model/base.go)

- 用户
  - 字段：ID、用户名、邮箱、角色、状态、创建时间、更新时间
  - 参考实现路径：[用户模型](file://server/internal/model/user.go)

- 审计日志
  - 字段：ID、用户 ID、操作、资源、结果、时间戳
  - 参考实现路径：[审计日志模型](file://server/internal/model/audit_log.go)

- 作业模板
  - 字段：ID、名称、描述、默认参数、JSON 配置、创建者、时间戳
  - 参考实现路径：[模板模型](file://server/internal/model/job_template.go)

- 资源历史
  - 字段：ID、指标类型、数值、时间戳、聚合维度
  - 参考实现路径：[资源历史模型](file://server/internal/model/resource_history.go)

章节来源
- [server/internal/model/base.go](file://server/internal/model/base.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/model/audit_log.go](file://server/internal/model/audit_log.go)
- [server/internal/model/job_template.go](file://server/internal/model/job_template.go)
- [server/internal/model/resource_history.go](file://server/internal/model/resource_history.go)

## 依赖分析
- 路由依赖处理器，处理器依赖中间件、JWT、Slurm 客户端与数据模型
- 鉴权中间件依赖 JWT 工具
- 作业与仪表盘处理器依赖 Slurm 客户端
- 管理员处理器依赖数据模型与配置

```mermaid
graph LR
Router["router.go"] --> AuthH["auth.go"]
Router --> JobH["job.go"]
Router --> FileH["file.go"]
Router --> AdminH["admin.go"]
Router --> DashH["dashboard.go"]
AuthH --> MWAuth["middleware/auth.go"]
AuthH --> JWT["pkg/jwt/jwt.go"]
JobH --> Slurm["pkg/slurm/client.go"]
DashH --> Slurm
AdminH --> ModelUser["model/user.go"]
AdminH --> ModelAudit["model/audit_log.go"]
AdminH --> Config["config/config.go"]
```

图表来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/model/audit_log.go](file://server/internal/model/audit_log.go)
- [server/internal/config/config.go](file://server/internal/config/config.go)

章节来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/model/audit_log.go](file://server/internal/model/audit_log.go)
- [server/internal/config/config.go](file://server/internal/config/config.go)

## 性能考虑
- 缓存热点数据：集群概览与节点列表可使用短期缓存降低 Slurm 查询压力
- 分页与过滤：作业列表与审计日志应支持分页与条件过滤，避免全量拉取
- 并发控制：批量作业操作应限制并发度，防止过载
- 速率限制：登录、注册、提交作业等敏感接口启用限流
- 大文件传输：上传/下载支持断点续传与分块传输
- 异步任务：耗时操作（如批量删除、大规模统计）采用后台任务与进度回调

## 故障排查指南
- 鉴权失败
  - 检查 Authorization 头是否为 Bearer 令牌
  - 确认令牌未过期且签名有效
  - 参考实现路径：[鉴权中间件](file://server/internal/middleware/auth.go)、[JWT 工具](file://server/internal/pkg/jwt/jwt.go)

- 频率限制触发
  - 观察 429 响应，调整客户端重试退避策略
  - 参考实现路径：[速率限制中间件](file://server/internal/middleware/ratelimit.go)

- Slurm 通信异常
  - 检查 Slurm 客户端配置与网络连通性
  - 查看错误码与消息定位问题
  - 参考实现路径：[Slurm 客户端](file://server/internal/pkg/slurm/client.go)

- 文件权限错误
  - 确认服务账户对目标路径具备读写权限
  - 检查上传文件大小限制
  - 参考实现路径：[文件处理器](file://server/internal/handler/file.go)

- 审计日志缺失
  - 确认审计中间件已启用且写入正常
  - 参考实现路径：[审计日志模型](file://server/internal/model/audit_log.go)

章节来源
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/middleware/ratelimit.go](file://server/internal/middleware/ratelimit.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/model/audit_log.go](file://server/internal/model/audit_log.go)

## 结论
本 API 文档基于现有后端代码梳理了认证、作业、文件、监控与管理等核心能力，提供了统一的响应体与鉴权机制，并通过中间件实现了安全与稳定性保障。建议在客户端侧实现令牌自动刷新、重试与退避策略，并在服务端持续优化缓存与限流策略以提升整体性能与可用性。

## 附录

### 客户端实现指南
- 令牌管理
  - 登录后保存访问令牌与刷新令牌
  - 在请求前自动附加 Authorization 头
  - 遇到 401 时尝试刷新令牌并重试
- 错误处理
  - 根据统一响应体的 code 与 message 提示用户
  - 针对 429 进行指数退避重试
- 性能优化
  - 列表接口使用分页与过滤
  - 大文件上传/下载使用分块与进度回调
- 调试工具
  - 使用 cURL 或 Postman 构造请求，设置 Headers 与 Body
  - 开启服务端日志输出，结合审计日志定位问题

### API 版本管理与兼容性
- 版本前缀：/api/v1
- 向后兼容
  - 新增字段不破坏现有客户端
  - 废弃字段保留一段时间并提供迁移提示
- 迁移指南
  - 升级前检查响应体变更
  - 逐步替换旧版字段与新字段并存期
  - 提供版本切换开关与灰度发布策略