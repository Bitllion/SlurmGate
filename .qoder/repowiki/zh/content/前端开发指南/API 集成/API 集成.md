# API 集成

<cite>
**本文引用的文件**   
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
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
本文件面向前后端协作与集成，系统化说明统一的 HTTP 请求封装方案与各模块 API 的组织方式。内容涵盖：
- 统一请求封装：请求拦截器、响应处理、错误统一管理、重试机制
- 模块 API 组织：认证、作业管理、文件操作、仪表板数据、管理员接口
- 最佳实践：参数校验、响应转换、类型定义、异步处理
- 调试技巧、性能优化与缓存策略

## 项目结构
前端采用按领域划分的 API 模块（auth、jobs、files、dashboard、admin），并通过一个统一的入口进行封装与导出；后端以 handler 层暴露 RESTful 接口，配合中间件完成鉴权与审计，使用统一的响应体包装。

```mermaid
graph TB
subgraph "前端"
A["web/src/api/index.ts<br/>统一请求封装"]
B["web/src/api/auth.ts<br/>认证接口"]
C["web/src/api/jobs.ts<br/>作业管理接口"]
D["web/src/api/files.ts<br/>文件操作接口"]
E["web/src/api/dashboard.ts<br/>仪表板接口"]
F["web/src/api/admin.ts<br/>管理员接口"]
end
subgraph "后端"
G["server/internal/handler/auth.go<br/>认证处理器"]
H["server/internal/handler/job.go<br/>作业处理器"]
I["server/internal/handler/file.go<br/>文件处理器"]
J["server/internal/handler/dashboard.go<br/>仪表板处理器"]
K["server/internal/handler/admin.go<br/>管理员处理器"]
L["server/internal/middleware/auth.go<br/>鉴权中间件"]
M["server/internal/pkg/response/response.go<br/>统一响应体"]
end
A --> B
A --> C
A --> D
A --> E
A --> F
B --> G
C --> H
D --> I
E --> J
F --> K
G --> L
H --> L
I --> L
J --> L
K --> L
G --> M
H --> M
I --> M
J --> M
K --> M
```

图表来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 核心组件
本节聚焦统一 HTTP 请求封装方案的关键点，包括请求拦截器、响应处理、错误管理与重试机制的设计要点与落地建议。

- 请求拦截器
  - 自动注入鉴权头：在请求发出前附加 Token（如 Authorization: Bearer ...）
  - 基础路径与超时：统一 baseURL、默认超时时间、取消令牌支持
  - 幂等性标记：对 GET/HEAD/OPTIONS 等幂等方法启用重试开关
  - 日志与追踪：记录请求 URL、方法、耗时、状态码，便于问题定位

- 响应处理
  - 统一响应体解包：根据后端统一响应格式提取 data、code、message
  - 类型转换：将后端返回的字符串时间、数字等转换为前端类型
  - 空值与边界：对 null/undefined 做安全降级，避免上层业务崩溃

- 错误统一管理
  - 网络异常：断网、DNS 解析失败、连接超时等
  - HTTP 状态码：4xx 客户端错误、5xx 服务端错误
  - 业务错误码：基于后端 code 字段映射到用户可读提示
  - 全局错误钩子：集中展示 Toast、跳转登录页、上报监控

- 重试机制
  - 触发条件：仅对幂等请求且非 4xx 错误时重试
  - 退避策略：指数退避 + 抖动，限制最大重试次数与总时长
  - 并发控制：队列化或信号量限制并发重试，避免雪崩
  - 可观测性：记录重试次数、延迟、最终结果

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)

## 架构总览
下图展示了从前端调用到后端处理器与统一响应的完整链路，以及鉴权中间件的介入位置。

```mermaid
sequenceDiagram
participant FE as "前端应用"
participant API as "统一请求封装<br/>web/src/api/index.ts"
participant AuthH as "认证处理器<br/>server/internal/handler/auth.go"
participant JobH as "作业处理器<br/>server/internal/handler/job.go"
participant FileH as "文件处理器<br/>server/internal/handler/file.go"
participant DashH as "仪表板处理器<br/>server/internal/handler/dashboard.go"
participant AdminH as "管理员处理器<br/>server/internal/handler/admin.go"
participant MW as "鉴权中间件<br/>server/internal/middleware/auth.go"
participant RESP as "统一响应体<br/>server/internal/pkg/response/response.go"
FE->>API : "发起请求(带Token)"
API->>MW : "转发至对应处理器"
alt "需要鉴权的接口"
MW-->>API : "鉴权通过/拒绝"
end
API->>AuthH : "POST /api/auth/login"
API->>JobH : "GET/POST/PUT/DELETE /api/jobs/*"
API->>FileH : "GET/POST/PUT/DELETE /api/files/*"
API->>DashH : "GET /api/dashboard/*"
API->>AdminH : "GET/POST/... /api/admin/*"
AuthH-->>RESP : "构造统一响应"
JobH-->>RESP : "构造统一响应"
FileH-->>RESP : "构造统一响应"
DashH-->>RESP : "构造统一响应"
AdminH-->>RESP : "构造统一响应"
RESP-->>API : "返回{code,message,data}"
API-->>FE : "解包并返回业务数据"
```

图表来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 详细组件分析

### 认证接口（auth）
- 典型流程
  - 登录：提交用户名/密码，成功后保存 Token 到本地存储并在后续请求中自动携带
  - 刷新/登出：刷新 Token 或清除本地状态
- 关键实现要点
  - 请求拦截器在登录成功后写入鉴权头
  - 401 时触发自动登出与跳转登录页
  - 敏感信息不进入日志

```mermaid
sequenceDiagram
participant UI as "登录页面"
participant API as "统一请求封装"
participant AuthH as "认证处理器"
participant MW as "鉴权中间件"
participant RESP as "统一响应体"
UI->>API : "POST /api/auth/login {username,password}"
API->>AuthH : "转发请求"
AuthH->>MW : "鉴权检查(可选)"
AuthH-->>RESP : "返回{code,message,data : {token}}"
RESP-->>API : "统一响应"
API-->>UI : "保存token并返回业务数据"
```

图表来源
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

### 作业管理接口（jobs）
- 能力范围
  - 查询作业列表、详情、创建、删除、状态变更等
- 调用约定
  - 列表类接口支持分页、过滤、排序
  - 写操作需携带鉴权头
- 最佳实践
  - 列表接口开启缓存与增量更新
  - 大对象详情按需加载
  - 批量操作提供事务语义或幂等键

```mermaid
flowchart TD
Start(["进入作业列表"]) --> CheckCache["检查本地缓存是否命中"]
CheckCache --> |命中| ReturnCache["直接返回缓存数据"]
CheckCache --> |未命中| Fetch["发起GET /api/jobs?query"]
Fetch --> Resp{"响应成功?"}
Resp --> |否| HandleErr["统一错误处理/重试"]
Resp --> |是| Transform["类型转换与分页归一化"]
Transform --> UpdateCache["更新缓存与过期时间"]
UpdateCache --> ReturnData["返回数据给视图"]
HandleErr --> End(["结束"])
ReturnData --> End
ReturnCache --> End
```

图表来源
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

### 文件操作接口（files）
- 能力范围
  - 目录浏览、上传、下载、删除、重命名等
- 注意事项
  - 大文件上传分片与断点续传
  - 下载流式处理与进度回调
  - 文件名与路径的安全校验

```mermaid
sequenceDiagram
participant UI as "文件页面"
participant API as "统一请求封装"
participant FileH as "文件处理器"
participant RESP as "统一响应体"
UI->>API : "GET /api/files/list?path=..."
API->>FileH : "转发请求"
FileH-->>RESP : "返回文件列表"
RESP-->>API : "统一响应"
API-->>UI : "渲染目录树"
UI->>API : "POST /api/files/upload (multipart/form-data)"
API->>FileH : "接收文件流"
FileH-->>RESP : "返回上传结果"
RESP-->>API : "统一响应"
API-->>UI : "显示上传进度与结果"
```

图表来源
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

### 仪表板数据接口（dashboard）
- 能力范围
  - 系统概览、资源使用率、作业统计等
- 设计要点
  - 高频读取、低更新频率，适合强缓存
  - 聚合计算在后端完成，前端只做展示
  - 支持手动刷新与定时轮询

```mermaid
flowchart TD
Enter(["进入仪表板"]) --> Load["读取缓存/首次拉取"]
Load --> CacheHit{"缓存有效?"}
CacheHit --> |是| Render["渲染数据"]
CacheHit --> |否| Fetch["GET /api/dashboard/stats"]
Fetch --> Ok{"请求成功?"}
Ok --> |否| Retry["重试/降级为上次缓存"]
Ok --> |是| Save["写入缓存并设置TTL"]
Save --> Render
Render --> Poll["定时轮询(可选)"]
Poll --> Refresh["刷新数据"]
Refresh --> Save
```

图表来源
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

### 管理员接口（admin）
- 能力范围
  - 用户管理、节点管理、审计日志查看等
- 安全要求
  - 必须鉴权且具备管理员权限
  - 敏感操作需二次确认与审计记录

```mermaid
sequenceDiagram
participant AdminUI as "管理后台"
participant API as "统一请求封装"
participant AdminH as "管理员处理器"
participant MW as "鉴权中间件"
participant RESP as "统一响应体"
AdminUI->>API : "GET /api/admin/users"
API->>MW : "鉴权+权限校验"
MW-->>API : "通过"
API->>AdminH : "转发请求"
AdminH-->>RESP : "返回用户列表"
RESP-->>API : "统一响应"
API-->>AdminUI : "渲染表格"
```

图表来源
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 依赖分析
- 前端模块耦合
  - 各业务 API 模块均依赖统一请求封装，降低重复代码
  - 业务模块之间无直接依赖，职责清晰
- 前后端契约
  - 统一响应体结构由后端定义，前端统一解包
  - 鉴权中间件对所有受保护接口生效

```mermaid
graph LR
Index["统一请求封装<br/>web/src/api/index.ts"] --> Auth["认证接口<br/>web/src/api/auth.ts"]
Index --> Jobs["作业接口<br/>web/src/api/jobs.ts"]
Index --> Files["文件接口<br/>web/src/api/files.ts"]
Index --> Dashboard["仪表板接口<br/>web/src/api/dashboard.ts"]
Index --> Admin["管理员接口<br/>web/src/api/admin.ts"]
Auth --> AuthH["认证处理器<br/>server/internal/handler/auth.go"]
Jobs --> JobH["作业处理器<br/>server/internal/handler/job.go"]
Files --> FileH["文件处理器<br/>server/internal/handler/file.go"]
Dashboard --> DashH["仪表板处理器<br/>server/internal/handler/dashboard.go"]
Admin --> AdminH["管理员处理器<br/>server/internal/handler/admin.go"]
AuthH --> MW["鉴权中间件<br/>server/internal/middleware/auth.go"]
JobH --> MW
FileH --> MW
DashH --> MW
AdminH --> MW
AuthH --> RESP["统一响应体<br/>server/internal/pkg/response/response.go"]
JobH --> RESP
FileH --> RESP
DashH --> RESP
AdminH --> RESP
```

图表来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/handler/admin.go](file://server/internal/handler/admin.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 性能考虑
- 缓存策略
  - 读多写少接口（仪表板、作业列表）启用内存缓存与磁盘持久化
  - 合理设置 TTL 与失效策略，支持主动失效与被动过期
- 请求合并与去抖
  - 短时间内多次相同请求合并为一次
  - 输入框搜索场景使用去抖减少请求量
- 分页与懒加载
  - 列表接口默认分页，详情页按需加载
- 传输优化
  - 启用 gzip/br 压缩
  - 图片与静态资源走 CDN
- 重试与熔断
  - 幂等接口指数退避重试
  - 连续失败触发熔断，快速失败并回退到缓存

[本节为通用指导，无需具体文件引用]

## 故障排查指南
- 常见问题
  - 401 未授权：检查 Token 是否存在与是否过期，确认鉴权中间件配置
  - 403 禁止访问：检查当前用户角色与权限
  - 500 服务器错误：查看后端日志与统一响应 message
  - 网络错误：检查代理、跨域、证书与超时配置
- 调试技巧
  - 打开请求日志，记录 URL、方法、耗时、状态码与响应摘要
  - 使用浏览器开发者工具 Network 面板筛选 XHR/Fetch
  - 对关键接口添加 traceId 贯穿前后端日志
- 恢复策略
  - 自动重试与降级到缓存
  - 用户友好提示与一键重试按钮

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)

## 结论
通过统一的请求封装与后端统一响应体，本项目实现了清晰的 API 契约与一致的错误处理体验。结合鉴权中间件、缓存与重试策略，既保证了安全性与稳定性，也提升了用户体验与系统性能。建议在新增模块时遵循本文规范，保持前后端一致性与可维护性。

[本节为总结性内容，无需具体文件引用]

## 附录
- 类型定义建议
  - 统一响应体类型：包含 code、message、data
  - 分页类型：包含 total、page、pageSize、list
  - 业务实体类型：严格对齐后端字段，必要时增加只读字段
- 参数验证建议
  - 前端表单级校验与 API 入参二次校验
  - 白名单校验与长度/格式限制
- 异步处理建议
  - 使用 Promise/async-await 统一错误捕获
  - 长任务使用进度回调与取消令牌
- 调试清单
  - 环境变量与 baseURL 配置正确
  - 跨域与 Cookie/Token 传递策略一致
  - 日志级别与采样策略合理

[本节为通用指导，无需具体文件引用]