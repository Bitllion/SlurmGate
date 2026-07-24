# 作业管理 API

<cite>
**本文引用的文件**   
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/template.go](file://server/internal/handler/template.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/model/job_template.go](file://server/internal/model/job_template.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/views/Jobs.vue](file://web/src/views/Jobs.vue)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/middleware/ratelimit.go](file://server/internal/middleware/ratelimit.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能考虑](#性能考虑)
8. [故障排除指南](#故障排除指南)
9. [结论](#结论)
10. [附录：API 参考](#附录api-参考)

## 简介
本文件面向 Slurm Web 项目的“作业管理”能力，系统化梳理与 Slurm 集群交互的作业提交、查询、监控、控制与管理端点。内容覆盖 Sbatch 脚本上传与参数配置、状态查询（squeue 集成）、作业控制（取消、暂停、恢复）、批量操作、作业模板系统、参数验证与资源限制、请求/响应模式（含作业 ID、状态码、资源使用信息、错误处理），以及与 Slurm 的异步处理和实时状态更新机制。同时提供生命周期管理、性能优化建议与故障排除指南，帮助开发者快速集成与排障。

## 项目结构
后端采用 Go 语言分层架构：路由层将 HTTP 请求分发到处理器（handler），处理器调用服务或客户端（如 Slurm 客户端）完成业务逻辑，并通过统一响应格式返回结果。前端通过 TypeScript API 模块与后端交互，页面视图负责展示作业列表、详情与控制操作。

```mermaid
graph TB
subgraph "前端"
FE_Jobs["jobs.ts"]
FE_View["Jobs.vue"]
end
subgraph "后端"
Router["router.go"]
Handler_Job["handler/job.go"]
Handler_Template["handler/template.go"]
Slurm_Client["pkg/slurm/client.go"]
Response["pkg/response/response.go"]
Middleware_Auth["middleware/auth.go"]
Middleware_Rate["middleware/ratelimit.go"]
end
FE_Jobs --> Router
FE_View --> Router
Router --> Handler_Job
Router --> Handler_Template
Handler_Job --> Slurm_Client
Handler_Template --> Slurm_Client
Handler_Job --> Response
Handler_Template --> Response
Router --> Middleware_Auth
Router --> Middleware_Rate
```

图表来源 
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/template.go](file://server/internal/handler/template.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/middleware/ratelimit.go](file://server/internal/middleware/ratelimit.go)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/views/Jobs.vue](file://web/src/views/Jobs.vue)

章节来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/template.go](file://server/internal/handler/template.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/middleware/ratelimit.go](file://server/internal/middleware/ratelimit.go)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/views/Jobs.vue](file://web/src/views/Jobs.vue)

## 核心组件
- 路由与中间件
  - 路由集中注册作业相关端点，并挂载认证与限流中间件，确保请求鉴权与速率控制。
- 作业处理器（job handler）
  - 实现作业提交（Sbatch 脚本上传与参数化）、状态查询（squeue 集成）、作业控制（取消、暂停、恢复）、批量操作等接口。
- 模板处理器（template handler）
  - 提供作业模板的增删改查与渲染，支持参数校验与默认值注入。
- Slurm 客户端（slurm client）
  - 封装与 Slurm 集群的交互（如 squeue、scancel、scontrol 等命令或 REST 接口），处理异步任务与状态轮询。
- 响应封装（response）
  - 统一成功/失败响应结构与错误码映射，便于前端解析与错误提示。

章节来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/template.go](file://server/internal/handler/template.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 架构总览
作业管理的整体流程如下：前端通过 jobs.ts 发起请求，路由层进行鉴权与限流后交由 job 处理器处理；处理器调用 Slurm 客户端执行集群命令或查询，最终通过 response 封装返回。模板相关操作由 template 处理器处理，同样依赖 Slurm 客户端进行参数校验与模板渲染。

```mermaid
sequenceDiagram
participant FE as "前端(jobs.ts)"
participant Router as "路由(router.go)"
participant Auth as "认证(auth.go)"
participant Rate as "限流(ratelimit.go)"
participant JobH as "作业处理器(job.go)"
participant TplH as "模板处理器(template.go)"
participant Slurm as "Slurm客户端(client.go)"
participant Resp as "响应(response.go)"
FE->>Router : "POST /api/jobs/submit"
Router->>Auth : "校验令牌"
Auth-->>Router : "通过/拒绝"
Router->>Rate : "速率限制检查"
Rate-->>Router : "允许/拒绝"
Router->>JobH : "转发请求"
JobH->>TplH : "可选：模板渲染与参数校验"
JobH->>Slurm : "提交作业/查询状态/控制作业"
Slurm-->>JobH : "返回结果/错误"
JobH->>Resp : "封装响应"
Resp-->>FE : "JSON 响应"
```

图表来源 
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/middleware/ratelimit.go](file://server/internal/middleware/ratelimit.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/template.go](file://server/internal/handler/template.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 详细组件分析

### 作业处理器（job handler）
- 职责
  - 接收作业提交请求（Sbatch 脚本上传、参数配置）。
  - 查询作业状态（集成 squeue）。
  - 控制作业（取消、暂停、恢复）。
  - 批量操作（批量取消、批量查询）。
- 关键流程
  - 提交作业：校验请求体与模板参数 -> 渲染 Sbatch 脚本 -> 调用 Slurm 客户端提交 -> 返回作业 ID 与初始状态。
  - 状态查询：根据作业 ID 调用 squeue 获取状态、节点、资源使用等信息 -> 封装响应。
  - 作业控制：根据操作类型调用 scancel/scontrol -> 返回操作结果。
  - 批量操作：遍历作业 ID 列表，并行或串行执行控制/查询 -> 汇总结果。
- 错误处理
  - 参数校验失败返回 400。
  - Slurm 集群不可达或权限不足返回 500/403。
  - 作业不存在返回 404。

```mermaid
flowchart TD
Start(["进入作业处理器"]) --> Validate["校验请求参数与模板"]
Validate --> Valid{"参数有效?"}
Valid --> |否| Err400["返回 400 参数错误"]
Valid --> |是| SubmitOrQuery{"操作类型"}
SubmitOrQuery --> |提交| Render["渲染 Sbatch 脚本"]
Render --> CallSlurmSubmit["调用 Slurm 客户端提交作业"]
CallSlurmSubmit --> ReturnSubmit["返回作业ID与初始状态"]
SubmitOrQuery --> |查询| CallSlurmStatus["调用 squeue 查询状态"]
CallSlurmStatus --> ReturnStatus["返回状态与资源使用信息"]
SubmitOrQuery --> |控制| CallSlurmControl["调用 scancel/scontrol 控制作业"]
CallSlurmControl --> ReturnControl["返回控制结果"]
SubmitOrQuery --> |批量| BatchLoop["循环处理作业ID列表"]
BatchLoop --> ReturnBatch["返回批量结果"]
Err400 --> End(["结束"])
ReturnSubmit --> End
ReturnStatus --> End
ReturnControl --> End
ReturnBatch --> End
```

图表来源 
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

### 模板处理器（template handler）
- 职责
  - 提供作业模板的增删改查。
  - 支持模板渲染与参数校验，生成可提交的 Sbatch 脚本。
- 关键流程
  - 创建模板：校验模板内容与参数定义 -> 持久化存储。
  - 渲染模板：根据模板与用户参数生成 Sbatch 脚本 -> 返回用于提交。
  - 删除/更新模板：按模板 ID 操作 -> 返回结果。
- 错误处理
  - 模板不存在返回 404。
  - 参数校验失败返回 400。
  - 权限不足返回 403。

```mermaid
classDiagram
class TemplateHandler {
+CreateTemplate(data) Response
+UpdateTemplate(id, data) Response
+DeleteTemplate(id) Response
+GetTemplate(id) Response
+RenderTemplate(id, params) Response
}
class SlurmClient {
+ValidateParams(params) bool
+RenderScript(template, params) string
}
TemplateHandler --> SlurmClient : "参数校验与脚本渲染"
```

图表来源 
- [server/internal/handler/template.go](file://server/internal/handler/template.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)

章节来源
- [server/internal/handler/template.go](file://server/internal/handler/template.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)

### Slurm 客户端（slurm client）
- 职责
  - 封装与 Slurm 集群的交互，包括 squeue（状态查询）、scancel（取消）、scontrol（控制）等。
  - 处理异步任务与状态轮询，支持超时与重试策略。
- 关键方法
  - 提交作业：调用 sbatch 或 Slurm REST API -> 返回作业 ID。
  - 查询状态：调用 squeue -> 返回作业状态、节点、资源使用。
  - 控制作业：调用 scancel/scontrol -> 返回操作结果。
  - 批量操作：并发或串行处理多个作业 ID。
- 错误处理
  - 网络错误、权限不足、命令执行失败等 -> 映射为统一错误码。

```mermaid
sequenceDiagram
participant JobH as "作业处理器"
participant Slurm as "Slurm客户端"
participant Cluster as "Slurm集群"
JobH->>Slurm : "提交作业(脚本+参数)"
Slurm->>Cluster : "sbatch/REST submit"
Cluster-->>Slurm : "作业ID"
Slurm-->>JobH : "作业ID与初始状态"
JobH->>Slurm : "查询状态(作业ID)"
Slurm->>Cluster : "squeue"
Cluster-->>Slurm : "状态/资源使用"
Slurm-->>JobH : "状态响应"
JobH->>Slurm : "控制作业(取消/暂停/恢复)"
Slurm->>Cluster : "scancel/scontrol"
Cluster-->>Slurm : "控制结果"
Slurm-->>JobH : "控制响应"
```

图表来源 
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)

章节来源
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)

### 前端 API 与视图
- jobs.ts
  - 封装作业相关的 API 调用（提交、查询、控制、批量操作）。
  - 处理错误与加载状态，提供统一的请求/响应结构。
- Jobs.vue
  - 展示作业列表、详情与控制按钮。
  - 支持实时刷新与状态更新（轮询或 WebSocket）。

章节来源
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/views/Jobs.vue](file://web/src/views/Jobs.vue)

## 依赖关系分析
- 路由层依赖认证与限流中间件，确保安全性与稳定性。
- 作业处理器依赖模板处理器与 Slurm 客户端，完成参数校验、脚本渲染与集群交互。
- 模板处理器依赖 Slurm 客户端进行参数校验与脚本渲染。
- Slurm 客户端直接依赖 Slurm 集群接口（命令行或 REST）。
- 响应封装统一输出格式，便于前端解析。

```mermaid
graph LR
Router["router.go"] --> Auth["auth.go"]
Router --> Rate["ratelimit.go"]
Router --> JobH["job.go"]
Router --> TplH["template.go"]
JobH --> TplH
JobH --> Slurm["client.go"]
TplH --> Slurm
JobH --> Resp["response.go"]
TplH --> Resp
```

图表来源 
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/middleware/ratelimit.go](file://server/internal/middleware/ratelimit.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/template.go](file://server/internal/handler/template.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

章节来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/middleware/ratelimit.go](file://server/internal/middleware/ratelimit.go)
- [server/internal/handler/job.go](file://server/internal/handler/job.go)
- [server/internal/handler/template.go](file://server/internal/handler/template.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)

## 性能考虑
- 异步处理
  - 作业提交与控制操作应异步执行，避免阻塞 HTTP 请求。
  - 使用队列或后台任务处理长时间运行的操作。
- 状态轮询
  - 前端可采用短轮询或长轮询获取作业状态，合理设置间隔以避免过载。
  - 后端可缓存 squeue 结果，减少频繁查询。
- 批量操作
  - 批量取消/查询时，使用并发控制限制并发数，避免对 Slurm 集群造成压力。
- 资源限制
  - 在模板中定义资源上限（CPU、内存、GPU），并在参数校验阶段强制执行。
- 缓存与索引
  - 对常用模板与作业元数据进行缓存，提升查询性能。

[本节为通用指导，不直接分析具体文件]

## 故障排除指南
- 常见问题
  - 作业提交失败：检查脚本语法、参数合法性与权限。
  - 状态查询无响应：确认 Slurm 集群可达性与 squeue 权限。
  - 控制操作无效：验证作业状态是否允许该操作（如已完成的作业无法取消）。
- 调试步骤
  - 查看后端日志，定位错误堆栈。
  - 使用 Slurm 命令行工具（squeue、scancel、scontrol）验证集群状态。
  - 检查认证令牌与限流配置。
- 错误码映射
  - 400：参数错误。
  - 403：权限不足。
  - 404：作业或模板不存在。
  - 500：服务器内部错误或 Slurm 集群异常。

章节来源
- [server/internal/pkg/response/response.go](file://server/internal/pkg/response/response.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/middleware/ratelimit.go](file://server/internal/middleware/ratelimit.go)

## 结论
本 API 文档系统化梳理了 Slurm Web 项目的作业管理能力，涵盖从提交、查询、控制到模板系统与资源限制的完整链路。通过清晰的架构图与流程图，帮助开发者理解组件交互与数据流。结合性能优化建议与故障排除指南，可有效提升系统的稳定性与用户体验。

[本节为总结性内容，不直接分析具体文件]

## 附录：API 参考
- 作业提交
  - 路径：POST /api/jobs/submit
  - 请求体：包含 Sbatch 脚本内容与参数键值对。
  - 响应：作业 ID、初始状态、提交时间。
- 作业状态查询
  - 路径：GET /api/jobs/{id}/status
  - 响应：作业状态、节点分配、资源使用（CPU、内存、GPU）。
- 作业控制
  - 路径：POST /api/jobs/{id}/cancel | pause | resume
  - 响应：操作结果与消息。
- 批量操作
  - 路径：POST /api/jobs/batch
  - 请求体：作业 ID 列表与操作类型。
  - 响应：各作业的操作结果。
- 模板管理
  - 路径：POST /api/templates | GET /api/templates/{id} | PUT /api/templates/{id} | DELETE /api/templates/{id}
  - 响应：模板信息与渲染结果。

[本节为 API 概览，不直接分析具体文件]