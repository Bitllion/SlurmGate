# API 集成层设计

<cite>
**本文引用的文件**   
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能考量](#性能考量)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录](#附录)

## 简介
本设计文档聚焦于 Slurm Web 前端的 API 集成层，目标是建立统一的 HTTP 客户端封装与请求拦截器机制，明确各模块 API 文件的职责边界与组织模式，并规范请求重试、错误统一处理、响应数据转换策略。同时给出 API 版本管理、接口类型定义以及 Mock 数据支持方案，确保前后端协作高效、可维护且可扩展。

## 项目结构
前端 API 集成层位于 web/src/api 目录，采用“按领域/功能拆分”的组织方式：每个业务域一个文件（如 auth.ts、jobs.ts、files.ts），并通过 index.ts 进行统一导出。后端服务提供 RESTful 接口，返回统一响应体结构，便于前端统一解析与错误处理。

```mermaid
graph TB
subgraph "前端"
A["api/index.ts<br/>统一导出"]
B["api/auth.ts<br/>认证相关"]
C["api/jobs.ts<br/>作业相关"]
D["api/files.ts<br/>文件相关"]
E["api/admin.ts<br/>管理员相关"]
F["api/dashboard.ts<br/>仪表盘相关"]
G["store/auth.ts<br/>状态管理"]
end
subgraph "后端"
H["handler/auth.go<br/>认证处理器"]
I["handler/job.go<br/>作业处理器"]
J["handler/file.go<br/>文件处理器"]
K["pkg/response/response.go<br/>统一响应体"]
end
A --> B
A --> C
A --> D
A --> E
A --> F
G --> B
B --> H
C --> I
D --> J
H --> K
I --> K
J --> K
```

图表来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)

## 核心组件
- 统一 HTTP 客户端封装
  - 基于原生 fetch 或 axios 的轻量封装，集中配置基础 URL、超时、默认头、序列化/反序列化逻辑。
  - 通过拦截器在请求阶段注入鉴权信息（如 Token）、追踪 ID、API 版本；在响应阶段统一解包、错误码归一化、日志记录。
- 请求拦截器机制
  - 请求拦截：自动附加 Authorization、Content-Type、X-Request-Id、X-API-Version 等头部；对需要幂等的 GET 请求做缓存键生成。
  - 响应拦截：根据后端统一响应体结构提取 data 或 error，将非 2xx 状态码转换为标准错误对象；对网络异常、超时、CORS 错误进行分类。
- 错误统一处理
  - 将后端错误码映射为前端错误枚举，附带用户可读消息与调试上下文（URL、方法、参数、时间戳）。
  - 针对特定错误（如 401）触发登出流程或刷新 Token 流程。
- 响应数据转换策略
  - 统一将后端响应体包装为 { code, message, data } 形式，前端仅暴露 data 字段给业务调用方，屏蔽底层差异。
- 请求重试机制
  - 对幂等请求（GET、HEAD、OPTIONS）在网络错误或 5xx 时自动重试，支持指数退避与最大重试次数限制。
  - 对 429（限流）遵循服务端 Retry-After 或本地退避策略。
- API 版本管理
  - 通过路径前缀 /api/v1 或请求头 X-API-Version 控制版本；向后兼容策略与废弃标记由后端配合实现。
- 接口类型定义
  - 使用 TypeScript 类型声明所有入参与返回值，保证编译期校验与 IDE 提示。
- Mock 数据支持
  - 开发环境启用 mock 适配器，拦截指定路由返回模拟数据；生产环境关闭，直连真实后端。

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 架构总览
下图展示了从页面到后端的完整调用链路，包括统一客户端、拦截器、业务 API 模块与后端处理器及统一响应体的交互。

```mermaid
sequenceDiagram
participant UI as "页面/组件"
participant Store as "store/auth.ts"
participant API as "api/index.ts"
participant AuthAPI as "api/auth.ts"
participant JobsAPI as "api/jobs.ts"
participant FilesAPI as "api/files.ts"
participant ServerAuth as "handler/auth.go"
participant ServerJob as "handler/job.go"
participant ServerFile as "handler/file.go"
participant Resp as "pkg/response/response.go"
UI->>Store : "读取/刷新鉴权状态"
UI->>AuthAPI : "登录/注册/获取用户信息"
UI->>JobsAPI : "查询/提交/取消作业"
UI->>FilesAPI : "上传/下载/浏览文件"
AuthAPI->>API : "发起HTTP请求(带拦截)"
JobsAPI->>API : "发起HTTP请求(带拦截)"
FilesAPI->>API : "发起HTTP请求(带拦截)"
API->>ServerAuth : "POST /api/v1/auth/login"
API->>ServerJob : "GET /api/v1/jobs"
API->>ServerFile : "POST /api/v1/files/upload"
ServerAuth-->>Resp : "统一响应体{code,message,data}"
ServerJob-->>Resp : "统一响应体{code,message,data}"
ServerFile-->>Resp : "统一响应体{code,message,data}"
Resp-->>API : "返回标准化响应"
API-->>UI : "业务数据(data)/错误对象"
```

图表来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 详细组件分析

### 统一 HTTP 客户端与拦截器（index.ts）
- 职责
  - 创建并导出统一的请求函数（如 request/get/post/put/delete）。
  - 配置基础 URL、超时、默认头、序列化/反序列化。
  - 实现请求与响应拦截器：注入鉴权、版本、追踪 ID；统一解包与错误转换。
  - 提供重试策略配置（最大次数、退避算法、适用方法白名单）。
- 关键流程
  - 请求阶段：合并默认头与业务头；生成唯一请求 ID；写入 API 版本；对幂等请求计算缓存键。
  - 响应阶段：判断状态码；若成功则返回 data；若失败则构造标准错误对象；记录日志。
  - 重试阶段：仅在允许的方法与错误类型上重试；指数退避；超过上限抛出错误。
- 扩展点
  - 插件式拦截器链：可按需添加埋点、审计、灰度开关等。
  - 多实例：不同域名或租户可使用独立实例隔离配置。

```mermaid
flowchart TD
Start(["进入请求"]) --> BuildHeaders["构建请求头<br/>Authorization/X-API-Version/X-Request-Id"]
BuildHeaders --> CheckMethod{"是否幂等方法?"}
CheckMethod --> |是| CacheCheck["检查本地缓存键"]
CheckMethod --> |否| SendReq["发送HTTP请求"]
CacheCheck --> CacheHit{"命中缓存?"}
CacheHit --> |是| ReturnCache["返回缓存数据"]
CacheHit --> |否| SendReq
SendReq --> RespStatus{"响应状态码"}
RespStatus --> |2xx| Unpack["解包data"]
RespStatus --> |非2xx| NormalizeErr["标准化错误对象"]
NormalizeErr --> RetryCheck{"是否可重试?"}
RetryCheck --> |是| Backoff["指数退避等待"]
Backoff --> SendReq
RetryCheck --> |否| ThrowErr["抛出错误"]
Unpack --> End(["返回业务数据"])
ThrowErr --> End
ReturnCache --> End
```

图表来源
- [web/src/api/index.ts](file://web/src/api/index.ts)

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)

### 认证模块（auth.ts）
- 职责
  - 封装登录、注册、获取当前用户、刷新令牌等接口。
  - 与 store/auth.ts 联动，完成 Token 存取与失效处理。
- 典型调用序列
  - 登录成功后保存 Token；后续请求由拦截器自动携带。
  - 401 时触发刷新或登出流程。

```mermaid
sequenceDiagram
participant View as "登录页面"
participant AuthAPI as "api/auth.ts"
participant Client as "api/index.ts"
participant SrvAuth as "handler/auth.go"
participant Resp as "pkg/response/response.go"
View->>AuthAPI : "提交用户名/密码"
AuthAPI->>Client : "POST /api/v1/auth/login"
Client->>SrvAuth : "转发请求"
SrvAuth-->>Resp : "返回{code,message,data}"
Resp-->>Client : "标准化响应"
Client-->>AuthAPI : "返回data(含Token)"
AuthAPI-->>View : "保存Token并跳转"
```

图表来源
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

### 作业模块（jobs.ts）
- 职责
  - 封装作业列表查询、详情获取、提交、取消、批量操作等接口。
  - 提供分页、筛选、排序参数的类型约束与默认值。
- 注意事项
  - 大列表查询建议开启分页与增量更新。
  - 长时间任务建议使用轮询或 SSE/WebSocket（如需）。

章节来源
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

### 文件模块（files.ts）
- 职责
  - 封装文件上传、下载、目录浏览、删除等操作。
  - 处理分片上传、断点续传、进度回调（可选）。
- 注意事项
  - 上传大文件需考虑超时与重试策略。
  - 下载二进制流时需设置正确的 responseType。

章节来源
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [server/internal/handler/file.go](file://server/internal/handler/file.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

### 管理员模块（admin.ts）
- 职责
  - 封装节点管理、用户管理、审计日志等管理员能力。
  - 严格权限校验，结合后端中间件实现访问控制。

章节来源
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

### 仪表盘模块（dashboard.ts）
- 职责
  - 聚合系统概览指标（CPU、内存、队列长度等）。
  - 提供定时刷新与缓存策略，减少后端压力。

章节来源
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 依赖关系分析
- 耦合与内聚
  - api/index.ts 作为基础设施，被所有业务 API 模块复用，内聚高、耦合低。
  - 业务模块只依赖统一客户端，不直接感知网络细节，提升可测试性。
- 外部依赖
  - 后端统一响应体结构决定前端解包逻辑；任何变更需同步调整。
  - 鉴权中间件要求请求头包含有效 Token，否则返回 401。
- 潜在循环依赖
  - 避免在拦截器中直接调用业务 API，防止循环调用。

```mermaid
graph LR
Index["api/index.ts"] --> Auth["api/auth.ts"]
Index --> Jobs["api/jobs.ts"]
Index --> Files["api/files.ts"]
Index --> Admin["api/admin.ts"]
Index --> Dashboard["api/dashboard.ts"]
Auth --> Store["store/auth.ts"]
Auth --> Resp["pkg/response/response.go"]
Jobs --> Resp
Files --> Resp
Admin --> Resp
Dashboard --> Resp
```

图表来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 性能考量
- 请求去重与缓存
  - 对幂等请求基于 URL+参数生成缓存键，短时间重复请求直接返回缓存结果。
- 重试与退避
  - 指数退避降低瞬时风暴；限制最大重试次数避免雪崩。
- 并发控制
  - 对批量操作采用并发上限与失败快速失败策略。
- 资源优化
  - 大文件上传分片、断点续传；下载流式处理。
- 监控与埋点
  - 记录请求耗时、成功率、错误分布，辅助容量规划与问题定位。

[本节为通用指导，无需源码引用]

## 故障排查指南
- 常见错误分类
  - 网络错误：DNS 解析失败、连接超时、CORS 拒绝。
  - 服务端错误：4xx 客户端错误、5xx 服务器错误。
  - 业务错误：后端返回的业务码非零。
- 定位步骤
  - 查看浏览器 Network 面板，确认请求头、状态码与响应体。
  - 检查统一错误对象中的 message 与 debug 信息。
  - 核对 API 版本与鉴权头是否正确。
- 恢复策略
  - 401：尝试刷新 Token；失败则引导重新登录。
  - 429：遵循 Retry-After 或本地退避。
  - 5xx：自动重试；持续失败时降级展示友好提示。

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 结论
通过统一的 HTTP 客户端与拦截器机制，Slurm Web 前端实现了稳定的 API 集成层：清晰的职责划分、一致的错误处理、可控的重试与缓存、完善的类型定义与版本管理。该设计提升了可维护性与可观测性，并为后续扩展（如多租户、灰度发布、Mock 平台）奠定了坚实基础。

[本节为总结性内容，无需源码引用]

## 附录

### API 版本管理策略
- 路径前缀：/api/v1、/api/v2
- 请求头：X-API-Version
- 兼容性：新增字段保持向后兼容；废弃字段保留一段时间并打标签

### 接口类型定义规范
- 入参类型：严格定义必填/可选字段与取值范围
- 返回值类型：统一包裹在 data 中，错误通过标准错误对象表达
- 枚举与常量：集中管理，避免硬编码

### Mock 数据支持方案
- 开发环境：启用 mock 适配器，拦截指定路由返回固定或随机数据
- 生产环境：禁用 mock，直连真实后端
- 切换方式：环境变量或构建参数控制

[本节为概念性说明，无需源码引用]