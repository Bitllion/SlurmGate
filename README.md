# Slurm-Web

轻量级 Slurm 集群管理门户 — 面向 HPC 用户与管理员的现代化 Web 管理平台。

## 项目定位

覆盖作业调度、资源监控、文件管理与终端操作的全工作流闭环，降低 Slurm 使用门槛，提升运维效率。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端框架 | Go + Gin |
| ORM | GORM |
| SSH/SFTP | crypto/ssh + pkg/sftp |
| 认证 | JWT（双令牌，访问+刷新） |
| 前端框架 | Vue 3 + Vite + TypeScript |
| UI 组件库 | Element Plus |
| 终端模拟 | xterm.js |
| 代码编辑器 | CodeMirror 6 |
| 图表 | ECharts |
| 包管理 | pnpm |

## 目录结构

```
slurm-web/
├── server/                      # Go 后端
│   ├── cmd/server/main.go       # 入口
│   ├── internal/
│   │   ├── config/              # YAML 配置加载
│   │   ├── model/               # GORM 数据模型
│   │   ├── repository/          # 数据库初始化与 AutoMigrate
│   │   ├── handler/             # HTTP + WebSocket 处理器（含终端/SFTP）
│   │   ├── middleware/          # JWT 鉴权 / 审计 / 限流
│   │   ├── router/              # Gin 路由装配
│   │   └── pkg/
│   │       ├── collector/       # 资源指标定时采集
│   │       ├── jwt/             # JWT 签发/校验
│   │       ├── response/        # 统一响应封装
│   │       ├── slurm/           # Slurm CLI 封装
│   │       └── sftp/            # SFTP 客户端封装
│   ├── config/                  # 配置文件目录
│   ├── go.mod
│   └── go.sum
├── web/                         # Vue 3 前端
│   ├── src/
│   │   ├── views/               # 页面组件（终端、作业、看板等）
│   │   ├── components/          # 组件（TerminalFilePanel 文件面板等）
│   │   ├── stores/              # Pinia 状态管理
│   │   ├── api/                 # axios API 封装
│   │   ├── router/              # Vue Router 路由
│   │   └── App.vue              # 根组件
│   ├── vite.config.ts
│   └── package.json
├── scripts/
│   ├── dev.sh                   # 开发模式启动（后端 + Vite 热重载）
│   ├── run.sh                   # 生产模式构建并启动
│   └── stop.sh                  # 安全停止所有进程
├── .gitignore
└── README.md
```

## 快速开始

### 环境要求

- Go ≥ 1.22
- Node.js ≥ 18
- pnpm
- MySQL 8.0+（已创建 `slurm_web` 数据库）
- Slurm 集群（可单节点）

### 开发模式

```bash
# 1. 安装前端依赖
cd web && pnpm install

# 2. 一键启动开发模式
bash scripts/dev.sh
# 后端 → :8095, 前端 Vite → :3000（热重载）

# 3. 停止
bash scripts/stop.sh
```

### 生产部署

```bash
# 构建前端 + 编译后端，单端口服务
bash scripts/run.sh
# 服务 → http://<ip>:8095
```

### 默认账户

| 用户名 | 密码 | 角色 |
|--------|------|------|
| admin | admin123 | 管理员 |

## 功能模块

- **认证系统** — 注册、登录、JWT 双令牌、5 次失败锁定、个人信息管理
- **集群看板** — CPU/内存/GPU 利用率、节点状态、分区列表、24h 趋势图、异常告警
- **作业管理** — 提交（表单+高级模式）、列表/详情、取消、批量操作、输出查看
- **作业模板** — 创建/编辑/删除常用作业配置模板
- **网页终端** — xterm.js + WebSocket，支持每用户独立 SSH 配置持久化
- **终端文件管理** — 集成在终端页面的 SFTP 文件面板（Xftp 风格），与终端目录实时同步
  - 面包屑导航、双栏文件列表、拖拽上传
  - 文件上传/下载/删除（含递归）/重命名/新建目录
  - 右键上下文菜单，暗色主题与终端统一
  - 自动跟随终端 `cd` 命令切换目录
- **后台管理** — 用户审核/启禁、节点 Drain/Resume、审计日志

## API 概览

基础路径：`/api/v1` | 认证：`Authorization: Bearer <token>`

| 模块 | 方法 | 路径 | 权限 |
|------|------|------|------|
| 认证 | POST | /auth/login | 公开 |
| | POST | /auth/register | 公开 |
| | POST | /auth/refresh | 登录 |
| | POST | /auth/logout | 登录 |
| 用户 | GET/PUT | /user/profile | 登录 |
| | PUT | /user/password | 登录 |
| | PUT | /user/ssh-key | 登录 |
| | GET/PUT | /user/terminal-config | 登录 |
| 看板 | GET | /dashboard/overview | 登录 |
| | GET | /dashboard/nodes | 登录 |
| | GET | /dashboard/nodes/:name | 登录 |
| | GET | /dashboard/partitions | 登录 |
| | GET | /dashboard/trends | 登录 |
| 作业 | GET/POST | /jobs | 登录 |
| | GET/DELETE | /jobs/:id | 登录 |
| | POST | /jobs/batch | 登录 |
| | GET | /jobs/:id/output | 登录 |
| 模板 | GET/POST | /job-templates | 登录 |
| | PUT/DELETE | /job-templates/:id | 登录 |
| 文件 | GET | /files/list | 登录 |
| | POST | /files/upload | 登录 |
| | GET | /files/download | 登录 |
| | DELETE | /files/delete | 登录 |
| | PUT | /files/rename | 登录 |
| | POST | /files/mkdir | 登录 |
| | GET | /files/read | 登录 |
| | PUT | /files/write | 登录 |
| 终端 | WS | /terminal/ws | 登录 |
| 终端文件 | GET | /terminal-files/list | 登录 |
| | GET | /terminal-files/read | 登录 |
| | PUT | /terminal-files/write | 登录 |
| | POST | /terminal-files/upload | 登录 |
| | GET | /terminal-files/download | 登录 |
| | DELETE | /terminal-files/delete | 登录 |
| | PUT | /terminal-files/rename | 登录 |
| | POST | /terminal-files/mkdir | 登录 |
| 管理 | GET | /admin/users | admin |
| | PUT | /admin/users/:id | admin |
| | PUT | /admin/users/:id/status | admin |
| | POST | /admin/nodes/:name/drain | admin |
| | POST | /admin/nodes/:name/resume | admin |
| | GET | /admin/audit-logs | admin |

统一响应格式：

```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

## 配置

后端配置文件位于 `server/config/config.yaml`：

```yaml
server:
  port: 8095
  mode: debug

database:
  driver: mysql
  host: 127.0.0.1
  port: 3306
  user: root
  password: ""
  name: slurm_web

jwt:
  secret: change-me-in-production
  access_ttl: 7200     # 2 小时
  refresh_ttl: 604800  # 7 天
```

## 安全特性

- bcrypt 密码加密存储
- JWT 双令牌（2h + 7d）
- 登录限流（10 次/分钟/IP）、普通接口限流（60 次/分钟/用户）
- 连续 5 次登录失败锁定 15 分钟
- RBAC 权限控制（admin / user）
- 审计日志记录关键操作
- SFTP 文件操作通过用户 SSH 凭据连接远程服务器
- WebSocket 支持 URL Query Token 认证

## 浏览器兼容性

Chrome 90+ | Firefox 90+ | Edge 90+
