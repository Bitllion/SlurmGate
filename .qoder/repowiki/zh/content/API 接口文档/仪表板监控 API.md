# 仪表板监控 API

<cite>
**本文引用的文件**   
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/views/Dashboard.vue](file://web/src/views/Dashboard.vue)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能考虑](#性能考虑)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录](#附录) 

## 简介
本文件面向仪表板与系统监控相关 API，覆盖集群概览、节点健康检查、作业队列状态、实时数据流（WebSocket）以及数据采集器的工作原理、缓存策略与性能优化。文档同时给出请求/响应格式说明，包含时间序列数据、图表数据与告警信息，并说明与系统监控工具的集成、数据持久化与历史查询方式，以及前端集成要点。

## 项目结构
本项目采用前后端分离架构：
- 后端 Go 服务提供 REST 接口与 WebSocket 推送，封装 Slurm 客户端与采集器，负责聚合指标、缓存与持久化。
- 前端 Vue 应用通过 API 模块调用后端接口，渲染仪表盘与实时监控视图。

```mermaid
graph TB
FE["前端 Dashboard.vue<br/>API: dashboard.ts"] --> Router["路由 router.go"]
Router --> Handler["处理器 dashboard.go"]
Handler --> Collector["采集器 collector.go"]
Collector --> SlurmClient["Slurm 客户端 client.go"]
Handler --> DB["数据库/持久化"]
Handler --> Cache["内存缓存"]
Handler --> WS["WebSocket 推送"]
```

**图示来源** 
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [web/src/views/Dashboard.vue](file://web/src/views/Dashboard.vue)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)

**章节来源**
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/views/Dashboard.vue](file://web/src/views/Dashboard.vue)

## 核心组件
- 路由层：注册监控相关 REST 与 WebSocket 路由，统一鉴权与限流中间件。
- 处理器层：实现集群概览、节点健康、作业队列、时间序列与告警等接口逻辑。
- 采集器：定时或按需从 Slurm 获取资源使用、节点状态、作业队列等信息，并进行聚合与缓存。
- Slurm 客户端：封装与 Slurm 控制器的交互，执行查询命令或调用 API。
- 前端：Dashboard 页面与 API 模块，发起请求、订阅 WebSocket、渲染图表与告警。

**章节来源**
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/views/Dashboard.vue](file://web/src/views/Dashboard.vue)

## 架构总览
整体流程如下：
- 前端通过 REST 接口拉取快照数据（如集群概览、节点健康、作业队列）。
- 采集器周期性抓取 Slurm 数据，写入缓存与数据库，供接口快速返回。
- 前端通过 WebSocket 订阅实时事件（如节点状态变更、作业状态更新、告警触发）。
- 处理器在返回数据前优先读取缓存，未命中则回源至采集器/Slurm 客户端，并回填缓存。

```mermaid
sequenceDiagram
participant FE as "前端 Dashboard"
participant API as "REST 处理器"
participant COL as "采集器"
participant SL as "Slurm 客户端"
participant DB as "数据库"
participant WS as "WebSocket 推送"
FE->>API : GET /api/dashboard/cluster-overview
API->>COL : 获取最新指标(带缓存)
alt 缓存命中
COL-->>API : 返回缓存数据
else 缓存未命中
COL->>SL : 查询 Slurm 状态
SL-->>COL : 原始数据
COL->>DB : 持久化历史
COL-->>API : 聚合后的指标
end
API-->>FE : JSON 响应
FE->>WS : 连接 /ws/dashboard/stream
WS-->>FE : 实时事件(节点/作业/告警)
```

**图示来源** 
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)

## 详细组件分析

### 处理器：dashboard.go
职责：
- 暴露 REST 接口：集群概览、节点健康、作业队列、时间序列、告警列表与详情。
- 处理参数校验、权限控制、错误码与统一响应体。
- 协调缓存与采集器，必要时触发增量刷新。
- 管理 WebSocket 会话，广播实时事件。

关键能力：
- 集群概览：CPU/内存/GPU 使用率、作业数、排队数、失败率。
- 节点健康：在线/离线、负载、内存占用、GPU 利用率、磁盘 I/O。
- 作业队列：运行中、排队、完成、失败统计及按用户/分区维度聚合。
- 时间序列：支持按时间范围与粒度拉取 CPU/内存/GPU/作业数曲线。
- 告警：阈值触发、级别、最近 N 条告警与详情。

请求/响应约定（示例字段说明）：
- 通用响应体：包含 code、message、data 字段；data 为具体业务对象。
- 集群概览 data：包含 cpu_usage、memory_usage、gpu_usage、jobs_running、jobs_pending、jobs_failed、timestamp。
- 节点健康 data：数组，每项含 node_name、state、cpu_load、mem_used、mem_total、gpu_util、disk_io、updated_at。
- 作业队列 data：running/pending/completed/failed 计数，可选按 user/partition 分组。
- 时间序列 data：points 数组，每项含 timestamp、metric、value；支持多 metric 并行。
- 告警 data：alerts 数组，每项含 id、level、node/job_id、message、triggered_at、resolved_at。

错误处理：
- 参数缺失或非法：返回 400 与明确 message。
- 下游不可用（Slurm）：返回 502 或 503，附带重试建议。
- 内部错误：返回 500，记录追踪 ID。

**章节来源**
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)

### 采集器：collector.go
职责：
- 定时任务：周期性地从 Slurm 客户端拉取指标，进行聚合与缓存。
- 缓存策略：内存 LRU + 过期时间；热点数据（如集群概览）短 TTL，时间序列长 TTL。
- 数据持久化：将关键指标落库，支持历史查询与回溯。
- 异常恢复：对 Slurm 调用失败进行退避重试与熔断降级。

工作流程：
```mermaid
flowchart TD
Start(["启动"]) --> Init["初始化配置与缓存"]
Init --> Loop{"定时触发?"}
Loop --> |是| Fetch["调用 Slurm 客户端获取数据"]
Fetch --> Parse["解析与聚合指标"]
Parse --> Cache["写入内存缓存"]
Cache --> Persist["持久化到数据库"]
Persist --> Notify["推送 WebSocket 事件"]
Notify --> Loop
Loop --> |否| Wait["等待下一周期"]
```

**图示来源** 
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)

**章节来源**
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)

### Slurm 客户端：client.go
职责：
- 封装与 Slurm 控制器的通信，执行查询命令或调用 API。
- 处理认证、超时、重试与错误映射。
- 提供统一的查询方法：节点状态、作业列表、资源使用等。

典型操作：
- 获取节点状态：返回节点名、状态、负载、内存、GPU 等。
- 获取作业队列：返回作业 ID、用户、分区、状态、资源需求等。
- 获取资源使用：CPU/内存/GPU 使用率、I/O 统计。

**章节来源**
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)

### 前端集成：dashboard.ts 与 Dashboard.vue
职责：
- dashboard.ts：封装 REST 请求与 WebSocket 订阅，统一错误处理与重试。
- Dashboard.vue：渲染集群概览、节点健康、作业队列、时间序列与告警面板；自动轮询与实时更新。

集成要点：
- 轮询间隔：默认 5-10 秒，可配置；避免频繁刷新导致抖动。
- WebSocket：断线重连、心跳保活、消息去重。
- 图表：时间序列折线图、节点热力图、作业堆叠柱状图。
- 告警：高亮提示、声音提醒、点击跳转详情。

**章节来源**
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/views/Dashboard.vue](file://web/src/views/Dashboard.vue)

## 依赖关系分析
```mermaid
classDiagram
class DashboardHandler {
+getClusterOverview()
+getNodeHealth()
+getJobQueue()
+getTimeSeries()
+getAlerts()
+handleWebSocket()
}
class Collector {
+collectMetrics()
+cacheData()
+persistData()
+pushEvents()
}
class SlurmClient {
+getNodeStatus()
+getJobList()
+getResourceUsage()
}
class Database {
+saveHistory()
+queryHistory()
}
class WebSocket {
+subscribe()
+broadcast()
}
DashboardHandler --> Collector : "调用"
DashboardHandler --> Database : "读写"
DashboardHandler --> WebSocket : "推送"
Collector --> SlurmClient : "查询"
Collector --> Database : "持久化"
```

**图示来源** 
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)

**章节来源**
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)

## 性能考虑
- 缓存策略：热点数据短 TTL，时间序列长 TTL；LRU 淘汰；分层缓存（内存+本地/分布式）。
- 批量聚合：减少多次 Slurm 调用，合并查询结果。
- 异步处理：采集与持久化异步执行，避免阻塞请求。
- 限流与熔断：对 Slurm 调用设置超时与重试上限，失败快速失败。
- 前端优化：分页加载、增量更新、防抖与节流、图表懒加载。

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
常见问题与定位：
- 接口超时：检查 Slurm 客户端超时配置与网络连通性；查看采集器重试日志。
- 数据不一致：确认缓存是否过期；对比数据库与缓存时间戳。
- WebSocket 断开：检查心跳与重连机制；确认服务端广播通道正常。
- 告警误报：核对阈值配置与采样频率；检查数据清洗逻辑。

定位步骤：
- 查看处理器日志中的错误码与追踪 ID。
- 检查采集器任务执行时间与失败次数。
- 验证 Slurm 客户端返回数据的完整性与格式。
- 前端控制台查看请求与 WebSocket 消息。

**章节来源**
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)
- [server/internal/pkg/slurm/client.go](file://server/internal/pkg/slurm/client.go)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/views/Dashboard.vue](file://web/src/views/Dashboard.vue)

## 结论
本监控系统以处理器为核心，结合采集器与 Slurm 客户端，提供稳定的集群概览、节点健康、作业队列与实时推送能力。通过合理的缓存与持久化策略，兼顾了响应速度与历史回溯。前端集成简洁直观，支持轮询与 WebSocket 双通道，满足实时监控与告警需求。

[本节为总结，不直接分析具体文件]

## 附录

### API 定义与请求/响应格式
- 集群概览
  - 路径：GET /api/dashboard/cluster-overview
  - 响应 data：{ cpu_usage, memory_usage, gpu_usage, jobs_running, jobs_pending, jobs_failed, timestamp }
- 节点健康
  - 路径：GET /api/dashboard/node-health
  - 响应 data：[{ node_name, state, cpu_load, mem_used, mem_total, gpu_util, disk_io, updated_at }]
- 作业队列
  - 路径：GET /api/dashboard/job-queue
  - 响应 data：{ running, pending, completed, failed, groups?: [{ user, partition, counts }] }
- 时间序列
  - 路径：GET /api/dashboard/time-series?metrics=cpu,memory,gpu&from=...&to=...&granularity=...
  - 响应 data：{ points: [{ timestamp, metric, value }] }
- 告警
  - 路径：GET /api/dashboard/alerts?limit=...&level=...
  - 响应 data：{ alerts: [{ id, level, node/job_id, message, triggered_at, resolved_at }] }

**章节来源**
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)

### 实时监控与 WebSocket 推送
- 连接：WS /ws/dashboard/stream
- 事件类型：node_status_change、job_status_change、alert_triggered、alert_resolved
- 消息体：{ type, payload, ts }
- 前端：建立连接、订阅频道、处理心跳与重连

**章节来源**
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [web/src/api/dashboard.ts](file://web/src/api/dashboard.ts)
- [web/src/views/Dashboard.vue](file://web/src/views/Dashboard.vue)

### 数据持久化与历史查询
- 表设计：指标快照表、节点状态表、作业状态表、告警记录表
- 查询接口：/api/dashboard/history?entity=node|job|alert&time_range=...
- 归档策略：冷热分离、压缩存储、定期清理

**章节来源**
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)

### 与系统监控工具集成
- 导出 Prometheus 指标：/metrics
- 接入 Grafana：导入预置仪表盘模板
- 告警联动：对接企业 IM/邮件/短信网关

**章节来源**
- [server/internal/handler/dashboard.go](file://server/internal/handler/dashboard.go)
- [server/internal/pkg/collector/collector.go](file://server/internal/pkg/collector/collector.go)