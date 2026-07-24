# 基于角色的访问控制(RBAC)

<cite>
**本文档引用的文件**   
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/router/index.ts](file://web/src/router/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/views/Login.vue](file://web/src/views/Login.vue)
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
本文件面向Slurm Web项目的RBAC（基于角色的访问控制）系统，系统性阐述用户角色模型、权限层次结构、权限分配机制、请求级权限校验与资源访问控制、以及前后端在权限控制与UI条件渲染方面的实现要点。文档同时提供可操作的流程图与时序图，帮助读者快速理解并落地自定义权限检查逻辑与中间件集成方案。

## 项目结构
本项目采用前后端分离架构：
- 后端（Go）负责认证、鉴权、业务接口与数据持久化；关键模块包括认证处理器、鉴权中间件、JWT工具、路由注册与用户模型。
- 前端（Vue/TS）负责登录流程、状态管理、路由守卫与UI元素的条件渲染。

```mermaid
graph TB
subgraph "前端"
FE_Login["登录页面<br/>Login.vue"]
FE_Store["认证状态管理<br/>auth.ts"]
FE_Router["路由守卫<br/>router/index.ts"]
FE_API["API封装<br/>api/auth.ts"]
end
subgraph "后端"
BE_MW_Auth["鉴权中间件<br/>middleware/auth.go"]
BE_Handler_Auth["认证处理器<br/>handler/auth.go"]
BE_JWT["JWT工具<br/>pkg/jwt/jwt.go"]
BE_Model_User["用户模型<br/>model/user.go"]
BE_Router["路由注册<br/>router/router.go"]
end
FE_Login --> FE_API
FE_API --> BE_Handler_Auth
BE_Handler_Auth --> BE_JWT
BE_Router --> BE_MW_Auth
BE_MW_Auth --> BE_Model_User
FE_Store --> FE_Router
```

图表来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/router/index.ts](file://web/src/router/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/views/Login.vue](file://web/src/views/Login.vue)

章节来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/router/index.ts](file://web/src/router/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/views/Login.vue](file://web/src/views/Login.vue)

## 核心组件
- 用户与角色模型：定义用户实体、角色标识与权限集合，支撑角色到权限的映射。
- JWT令牌：承载用户身份与角色信息，用于无状态鉴权。
- 鉴权中间件：解析令牌、校验签名与过期时间、注入上下文中的用户与角色信息。
- 认证处理器：处理登录、注册、登出等认证相关接口。
- 路由与权限策略：按路由或资源维度配置访问策略，结合中间件进行统一拦截。
- 前端认证状态与路由守卫：维护登录态、角色信息，并在路由层做前置权限校验。
- UI条件渲染：根据当前用户角色与权限动态显示/隐藏菜单与操作按钮。

章节来源
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/router/index.ts](file://web/src/router/index.ts)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)

## 架构总览
RBAC整体流程分为“认证”和“鉴权”两个阶段：
- 认证阶段：前端调用登录接口，后端验证凭据后签发包含角色信息的JWT。
- 鉴权阶段：后续请求携带JWT，中间件解析并校验，将用户与角色注入上下文，再由业务处理器或细粒度策略完成资源访问控制。

```mermaid
sequenceDiagram
participant U as "用户"
participant FE as "前端应用"
participant API as "认证处理器"
participant MW as "鉴权中间件"
participant JWT as "JWT工具"
participant DB as "用户存储"
U->>FE : "输入用户名/密码"
FE->>API : "POST /login"
API->>DB : "查询用户与角色"
DB-->>API : "返回用户与角色"
API->>JWT : "签发包含角色信息的Token"
JWT-->>API : "返回Token"
API-->>FE : "返回Token与用户基本信息"
FE->>FE : "保存Token与角色信息"
U->>FE : "访问受保护资源"
FE->>MW : "携带Token发起请求"
MW->>JWT : "解析并校验Token"
JWT-->>MW : "返回用户与角色"
MW->>MW : "匹配路由/资源权限策略"
MW-->>FE : "放行或拒绝"
```

图表来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)

## 详细组件分析

### 用户与角色模型
- 用户实体：包含唯一标识、登录名、状态、创建时间等基础字段。
- 角色与权限：通过角色标识与权限集合表达，支持多角色与多权限组合。
- 建议的数据流：用户 -> 角色 -> 权限，便于扩展与维护。

```mermaid
classDiagram
class 用户 {
+字符串 id
+字符串 用户名
+字符串 邮箱
+布尔 是否启用
+时间 创建时间
+时间 更新时间
}
class 角色 {
+字符串 标识
+字符串 名称
+集合 权限集合
}
class 权限 {
+字符串 资源
+字符串 动作
}
用户 "1" --> "n" 角色 : "拥有"
角色 "1" --> "n" 权限 : "包含"
```

图表来源
- [server/internal/model/user.go](file://server/internal/model/user.go)

章节来源
- [server/internal/model/user.go](file://server/internal/model/user.go)

### 认证处理器（登录/注册/登出）
- 登录：校验凭据，生成JWT并返回；同时将用户基本信息与角色写入响应体。
- 注册：校验输入，创建用户并赋予默认角色。
- 登出：服务端可选择性注销会话或仅客户端清除本地状态。

```mermaid
flowchart TD
Start(["进入登录接口"]) --> Validate["校验请求参数"]
Validate --> Valid{"参数有效?"}
Valid --> |否| Err["返回参数错误"]
Valid --> |是| QueryUser["查询用户与角色"]
QueryUser --> Found{"找到用户?"}
Found --> |否| AuthErr["返回认证失败"]
Found --> |是| CheckStatus["检查用户状态"]
CheckStatus --> Active{"用户已启用?"}
Active --> |否| Disabled["返回账户禁用"]
Active --> |是| GenToken["生成JWT(含角色信息)"]
GenToken --> Resp["返回Token与用户信息"]
Resp --> End(["结束"])
Err --> End
AuthErr --> End
Disabled --> End
```

图表来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)

章节来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)

### 鉴权中间件（请求级权限检查）
- 解析请求头中的Authorization，提取并校验JWT。
- 从JWT中恢复用户与角色信息，注入请求上下文。
- 根据路由或资源策略判断是否允许访问，未授权则返回401/403。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由"
participant M as "鉴权中间件"
participant J as "JWT工具"
participant S as "业务处理器"
C->>R : "携带Token的请求"
R->>M : "进入鉴权中间件"
M->>J : "解析并校验Token"
J-->>M : "返回用户与角色"
M->>M : "匹配资源权限策略"
M-->>S : "通过则继续处理"
M-->>C : "未通过则返回401/403"
```

图表来源
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)

章节来源
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)

### 路由与权限策略
- 路由注册时绑定鉴权中间件，对受保护路径统一拦截。
- 可在路由级别附加权限标签（如资源:动作），由中间件或处理器进行细粒度校验。
- 管理员与普通用户的访问范围可通过路由分组与策略配置区分。

```mermaid
flowchart TD
A["请求到达"] --> B["路由匹配"]
B --> C{"是否需要鉴权?"}
C --> |否| H["直接交由处理器处理"]
C --> |是| D["执行鉴权中间件"]
D --> E{"权限匹配成功?"}
E --> |是| F["交由处理器处理"]
E --> |否| G["返回401/403"]
```

图表来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)

章节来源
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)

### 前端认证状态与路由守卫
- 登录成功后，前端保存Token与用户角色信息至状态管理。
- 路由守卫在导航前检查目标路由所需权限，未满足则重定向或提示。
- 菜单与操作按钮根据当前用户角色与权限进行条件渲染。

```mermaid
sequenceDiagram
participant V as "登录页面"
participant A as "API封装"
participant S as "认证状态管理"
participant R as "路由守卫"
V->>A : "提交登录表单"
A-->>V : "返回Token与用户信息"
V->>S : "保存Token与角色"
V->>R : "尝试访问受保护路由"
R->>S : "读取当前角色与权限"
R-->>V : "允许或拒绝导航"
```

图表来源
- [web/src/views/Login.vue](file://web/src/views/Login.vue)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/router/index.ts](file://web/src/router/index.ts)

章节来源
- [web/src/views/Login.vue](file://web/src/views/Login.vue)
- [web/src/api/auth.ts](file://web/src/api/auth.ts)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/router/index.ts](file://web/src/router/index.ts)

### 权限分配机制与动态调整
- 角色到权限的映射：建议在数据库或配置中维护角色-权限表，支持一对多关系。
- 动态调整：通过管理接口更新用户角色或权限集合，无需重启服务即可生效。
- 缓存策略：可将高频使用的角色-权限映射缓存于内存，提升鉴权性能。

```mermaid
flowchart TD
Start(["开始"]) --> LoadRole["加载用户角色"]
LoadRole --> LoadPerm["加载角色权限集合"]
LoadPerm --> CacheCheck{"命中缓存?"}
CacheCheck --> |是| UseCache["使用缓存结果"]
CacheCheck --> |否| UpdateDB["更新数据库映射"]
UpdateDB --> SaveCache["写入缓存"]
SaveCache --> UseCache
UseCache --> Apply["应用到鉴权决策"]
Apply --> End(["结束"])
```

[此图为概念性流程，不直接对应具体源码文件]

## 依赖关系分析
- 中间件依赖JWT工具解析令牌，依赖用户模型获取角色信息。
- 认证处理器依赖JWT工具签发令牌，依赖用户模型校验凭据。
- 路由注册依赖中间件进行统一鉴权。
- 前端依赖状态管理与路由守卫实现客户端权限控制。

```mermaid
graph LR
Handler["认证处理器"] --> JWT["JWT工具"]
Handler --> User["用户模型"]
Middleware["鉴权中间件"] --> JWT
Middleware --> User
Router["路由注册"] --> Middleware
FE_Store["前端状态管理"] --> FE_Router["前端路由守卫"]
```

图表来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/router/index.ts](file://web/src/router/index.ts)

章节来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [server/internal/model/user.go](file://server/internal/model/user.go)
- [server/internal/router/router.go](file://server/internal/router/router.go)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/router/index.ts](file://web/src/router/index.ts)

## 性能考虑
- JWT解析开销：尽量复用解析逻辑，避免重复计算；必要时对令牌进行短期缓存。
- 权限查找优化：角色-权限映射建议使用哈希或索引结构，减少线性扫描。
- 中间件链长度：精简鉴权中间件链，避免过多嵌套导致延迟增加。
- 前端状态同步：避免频繁刷新权限状态，按需更新与懒加载。

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 登录失败：检查凭据校验逻辑与用户状态；确认数据库记录与密码策略。
- Token无效：核对签名算法、密钥配置与过期时间；确保客户端正确传递Authorization头。
- 权限不足：检查路由策略与角色-权限映射；确认中间件是否正确注入用户与角色上下文。
- 前端导航被拒：确认状态管理中角色信息是否正确保存；检查路由守卫的权限判定逻辑。

章节来源
- [server/internal/handler/auth.go](file://server/internal/handler/auth.go)
- [server/internal/middleware/auth.go](file://server/internal/middleware/auth.go)
- [server/internal/pkg/jwt/jwt.go](file://server/internal/pkg/jwt/jwt.go)
- [web/src/store/auth.ts](file://web/src/store/auth.ts)
- [web/src/router/index.ts](file://web/src/router/index.ts)

## 结论
本RBAC系统以“用户-角色-权限”为核心模型，结合JWT无状态鉴权与中间件统一拦截，实现了清晰的权限层次结构与灵活的权限分配机制。前后端协同完成认证、鉴权与UI条件渲染，既保证了安全性，也提升了用户体验。建议在生产环境中完善权限缓存、审计日志与最小权限原则，持续优化性能与安全。

[本节为总结性内容，不直接分析具体文件]

## 附录
- 最佳实践
  - 最小权限原则：为用户分配完成任务所需的最小权限集合。
  - 角色分层：区分管理员、普通用户、只读用户等角色，明确职责边界。
  - 审计与追踪：记录敏感操作与权限变更，便于问题定位与合规审计。
  - 安全加固：严格校验JWT签名与有效期，防止篡改与重放攻击。
- 扩展建议
  - 资源级权限：在路由或处理器层面细化到资源ID级别的访问控制。
  - 动态策略：引入策略引擎或规则表达式，支持更复杂的权限判定。
  - 多租户隔离：在权限模型中加入租户维度，实现跨租户权限隔离。

[本节为通用指导，不直接分析具体文件]