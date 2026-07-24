# HTTP 客户端封装

<cite>
**本文引用的文件**   
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/main.ts](file://web/src/main.ts)
- [web/vite.config.ts](file://web/vite.config.ts)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能与可靠性](#性能与可靠性)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：扩展与自定义示例路径](#附录扩展与自定义示例路径)

## 简介
本文件面向前端工程中的 HTTP 客户端封装，目标是提供统一的请求封装实现，包括 Axios 实例配置、请求拦截器（添加认证令牌、设置通用请求头）、响应拦截器（统一响应处理、错误处理、状态码处理），并说明重试机制、超时、取消请求、并发控制等高级能力的实现思路与配置要点。文档同时给出在现有代码库中如何扩展和自定义请求行为的参考路径。

## 项目结构
本项目为前后端分离的 Slurm Web 应用。HTTP 客户端相关的前端代码集中在 web 子工程中，API 模块位于 src/api 下，认证状态管理位于 src/store/auth.ts，应用入口位于 src/main.ts，Vite 构建配置位于 vite.config.ts。

```mermaid
graph TB
A["应用入口<br/>src/main.ts"] --> B["Axios 实例与拦截器<br/>src/api/index.ts"]
B --> C["认证 API<br/>src/api/auth.ts"]
B --> D["管理员 API<br/>src/api/admin.ts"]
B --> E["仪表盘 API<br/>src/api/dashboard.ts"]
B --> F["文件 API<br/>src/api/files.ts"]
B --> G["作业 API<br/>src/api/jobs.ts"]
H["认证状态存储<br/>src/store/auth.ts"] --> B
I["Vite 配置<br/>web/vite.config.ts"] --> A
```

图表来源
- [web/src/main.ts](file://web/src/main.ts)
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/vite.config.ts](file://web/vite.config.ts)

章节来源
- [web/src/main.ts](file://web/src/main.ts)
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/vite.config.ts](file://web/vite.config.ts)

## 核心组件
- Axios 实例与全局配置
  - 通过创建独立 Axios 实例集中管理 baseURL、超时时间、默认请求头等基础配置。
  - 建议将 baseURL 与跨域代理或环境变量结合使用，便于多环境切换。
- 请求拦截器
  - 自动注入认证令牌：从认证状态存储读取 token 并写入 Authorization 请求头。
  - 通用请求头设置：如 Content-Type、Accept、业务追踪 ID 等。
  - 可选：为每个请求生成唯一 requestId，便于日志与调试。
- 响应拦截器
  - 统一响应体解包：对服务端返回的标准结构进行解析，提取 data、message、code 等字段。
  - 错误处理：区分网络错误、超时、服务端错误与业务错误，抛出结构化异常对象。
  - 状态码处理：针对 401/403/404/5xx 等常见状态码进行分支处理，例如跳转登录页、提示用户等。
- 重试机制
  - 基于可配置的重试策略：按错误类型（网络错误、超时、特定状态码）决定是否重试，支持最大重试次数与退避间隔。
  - 注意：仅对幂等请求（GET、HEAD、OPTIONS、PUT、DELETE）启用重试；POST/PATCH 需谨慎。
- 高级能力
  - 请求超时：为实例或单个请求设置 timeout。
  - 取消请求：使用 AbortController 或 Axios 的 CancelToken 在组件卸载或用户操作时中断请求。
  - 并发控制：通过信号量或队列限制并发数，避免瞬时大量请求导致雪崩。

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)

## 架构总览
下图展示了从页面调用到后端响应的完整链路，以及拦截器与重试机制的介入点。

```mermaid
sequenceDiagram
participant UI as "页面/组件"
participant API as "API 模块<br/>auth.ts / jobs.ts / ... "
participant Client as "Axios 实例与拦截器<br/>api/index.ts"
participant Store as "认证状态存储<br/>store/auth.ts"
participant Server as "后端服务"
UI->>API : 调用业务方法(参数)
API->>Client : 发起请求(方法, URL, 数据)
Client->>Store : 读取认证令牌
Store-->>Client : 返回 token
Client->>Client : 请求拦截器(附加令牌/请求头)
Client->>Server : 发送 HTTP 请求
Server-->>Client : 返回响应
Client->>Client : 响应拦截器(解包/错误处理/状态码)
alt 需要重试
Client->>Client : 判断是否满足重试条件
Client->>Server : 延迟后重试
end
Client-->>API : 返回标准化结果
API-->>UI : 渲染/更新状态
```

图表来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)

## 详细组件分析

### Axios 实例与拦截器（api/index.ts）
- 职责
  - 创建并导出 Axios 实例，集中配置 baseURL、timeout、headers 等。
  - 注册请求拦截器：注入认证令牌、通用请求头、请求标识。
  - 注册响应拦截器：统一解包响应体、处理错误与状态码、触发重试逻辑。
- 关键设计点
  - 认证令牌来源：优先从 store/auth.ts 获取最新 token，确保刷新后自动生效。
  - 错误分类：网络错误、超时、服务端错误、业务错误分别处理，便于上层捕获与展示。
  - 重试策略：根据错误类型与请求方法决定重试，支持指数退避与抖动。
  - 取消与并发：暴露 abort 控制器与并发控制工具，供各 API 模块按需使用。
- 扩展建议
  - 增加请求/响应日志记录，便于问题定位。
  - 支持按模块覆盖默认配置（如某些接口需要不同 headers）。

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)

### 认证状态存储（store/auth.ts）
- 职责
  - 维护当前用户的认证信息（token、过期时间等）。
  - 提供读写接口供请求拦截器读取 token，并在登录/登出时更新。
- 与 HTTP 客户端协作
  - 请求拦截器每次发出请求前读取最新 token，保证令牌一致性。
  - 当服务端返回 401 时，可在响应拦截器中触发登出或刷新流程。

章节来源
- [web/src/store/auth.ts](file://web/src/store/auth.ts)

### API 模块（auth.ts / admin.ts / dashboard.ts / files.ts / jobs.ts）
- 职责
  - 封装具体业务接口，复用统一的 Axios 实例与拦截器。
  - 定义清晰的入参与返回值类型，提升可维护性与可读性。
- 最佳实践
  - 保持方法幂等性声明清晰，以便重试策略正确执行。
  - 对敏感操作（如写接口）禁用自动重试，必要时由上层显式重试。
  - 合理组织路由与方法名，避免重复请求。

章节来源
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)

### 应用入口与构建配置（main.ts / vite.config.ts）
- main.ts
  - 初始化应用、挂载根组件、注册插件与全局配置。
  - 建议在入口处初始化全局错误边界与日志上报。
- vite.config.ts
  - 配置开发服务器代理，解决本地跨域问题。
  - 可配置环境变量注入，用于切换不同环境的 baseURL。

章节来源
- [web/src/main.ts](file://web/src/main.ts)
- [web/vite.config.ts](file://web/vite.config.ts)

## 依赖关系分析
- 低耦合高内聚
  - api/index.ts 作为 HTTP 基础设施层，被所有 API 模块依赖，但不反向依赖业务模块。
  - store/auth.ts 提供认证状态，被请求拦截器读取，避免在各处分散获取 token。
- 外部依赖
  - Axios：HTTP 客户端核心库。
  - Vite：开发与构建工具，提供代理与环境变量注入。
- 潜在风险
  - 若认证状态更新不及时，可能导致请求携带过期 token。
  - 重试策略不当可能放大服务端压力，需严格限定方法与场景。

```mermaid
graph LR
Index["api/index.ts"] --> Auth["store/auth.ts"]
Index --> AuthAPI["api/auth.ts"]
Index --> AdminAPI["api/admin.ts"]
Index --> DashAPI["api/dashboard.ts"]
Index --> FilesAPI["api/files.ts"]
Index --> JobsAPI["api/jobs.ts"]
Main["main.ts"] --> Index
Vite["vite.config.ts"] --> Main
```

图表来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/api/admin.ts](file://web/src/api/admin.ts)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/api/files.ts](file://web/src/api/files.ts)
- [web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- [web/src/main.ts](file://web/src/main.ts)
- [web/vite.config.ts](file://web/vite.config.ts)

## 性能与可靠性
- 超时与取消
  - 为实例设置默认超时，避免长时间阻塞；对长耗时任务单独设置更长超时。
  - 使用 AbortController 在组件卸载或用户主动取消时中断请求，减少资源浪费。
- 重试与退避
  - 仅对幂等请求启用自动重试，失败后采用指数退避与随机抖动，降低雪崩风险。
  - 限制最大重试次数，防止无限重试。
- 并发控制
  - 使用信号量或队列限制并发数，避免瞬时大量请求导致浏览器或后端过载。
  - 对批量操作进行合并与去重，减少重复请求。
- 缓存与预取
  - 对静态或低频变化数据实施短期缓存，提高首屏与交互体验。
  - 在合适时机预取下一页或关联数据，降低等待时间。

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 常见问题
  - 401 未授权：检查认证状态是否正确加载，token 是否过期或被清除。
  - 跨域错误：确认开发代理配置与后端 CORS 设置。
  - 超时错误：评估网络状况与服务端处理时长，调整超时阈值。
  - 重复请求：检查组件生命周期与请求去重策略。
- 定位手段
  - 开启请求/响应日志，记录 requestId、URL、方法、耗时与错误堆栈。
  - 在响应拦截器中对错误进行分类与上报，便于监控与分析。
  - 使用浏览器开发者工具的 Network 面板查看请求详情与响应体。

章节来源
- [web/src/api/index.ts](file://web/src/api/index.ts)
- [web/vite.config.ts](file://web/vite.config.ts)

## 结论
通过统一的 Axios 实例与拦截器，本项目实现了认证令牌注入、通用请求头设置、统一响应处理与错误分类，并结合重试、超时、取消与并发控制等高级能力，提升了前端 HTTP 调用的稳定性与可维护性。建议在后续迭代中完善日志上报、监控指标与错误告警，持续优化用户体验与系统可靠性。

[本节为总结性内容，不直接分析具体文件]

## 附录：扩展与自定义示例路径
- 新增业务 API 模块
  - 参考路径：[web/src/api/jobs.ts](file://web/src/api/jobs.ts)
- 修改认证令牌注入逻辑
  - 参考路径：[web/src/api/index.ts](file://web/src/api/index.ts)、[web/src/store/auth.ts](file://web/src/store/auth.ts)
- 调整响应解包与错误处理
  - 参考路径：[web/src/api/index.ts](file://web/src/api/index.ts)
- 配置开发代理与 baseURL
  - 参考路径：[web/vite.config.ts](file://web/vite.config.ts)
- 应用初始化与全局错误处理
  - 参考路径：[web/src/main.ts](file://web/src/main.ts)