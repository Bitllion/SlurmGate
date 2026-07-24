---
kind: build_system
name: Slurm-Web 构建与发布脚本体系
category: build_system
scope:
    - '**'
source_files:
    - scripts/dev.sh
    - scripts/run.sh
    - scripts/stop.sh
    - server/go.mod
    - web/package.json
---

本仓库采用“前后端双进程 + Bash 脚本编排”的轻量构建方式，未引入 Makefile、Dockerfile 或 CI 流水线。核心构建逻辑集中在 `scripts/` 目录下的三个 Shell 脚本中，分别覆盖开发、生产构建运行和统一停止三种场景。

## 1. 构建系统概览
- **后端（Go）**：模块路径 `slurm-web/server`，使用 `go build -o server ./cmd/server/` 直接编译为单二进制文件，无交叉编译参数，依赖由 `server/go.mod` 管理。
- **前端（Vue3 + Vite）**：模块位于 `web/`，通过 `pnpm vite build` 产出静态资源至 `web/dist/`；开发模式使用 `pnpm vite --host 0.0.0.0 --port 3000` 启动热重载服务。
- **编排层**：`scripts/dev.sh` / `run.sh` / `stop.sh` 负责按顺序触发上述命令、记录 PID 到 `.pids/` 目录并处理优雅关停。

## 2. 关键文件与职责
- `scripts/dev.sh`：开发入口。先清理旧 PID，再并行启动后端（监听 `:8095`）与前端 Vite dev server（监听 `:3000`），支持 Ctrl+C 统一退出。
- `scripts/run.sh`：生产一键启动。可选 `--rebuild` 强制重建前端；默认跳过已存在的 `web/dist`；最终以后台进程形式启动 Go 二进制，写入 `server.pid`。
- `scripts/stop.sh`：安全停止。仅遍历 `.pids/*.pid` 中的进程号，调用 `kill` 并删除 PID 文件，避免误杀其他服务。
- `server/go.mod`：声明 Go 版本 `1.26.5` 及 Gin/GORM/JWT 等依赖，作为后端唯一依赖清单。
- `web/package.json`：声明 Vue3/Vite/ElementPlus 等前端依赖，仅提供空 `test` 脚本，实际构建由外部脚本驱动。

## 3. 架构与约定
- **端口约定**：后端固定 `:8095`，前端开发固定 `:3000`，均绑定 `0.0.0.0` 以便容器或宿主机访问。
- **PID 管理**：所有后台进程 PID 统一写入 `.pids/{server,frontend}.pid`，`stop.sh` 据此精准终止，不扫描全局进程表。
- **构建产物位置**：后端输出 `server/server`，前端输出 `web/dist/`，均由脚本在各自子目录下执行，避免污染根目录。
- **环境模式**：后端通过 `server/config/config.yaml` 的 `Server.Mode` 切换 `debug` / `release`，影响 Gin 日志级别与中间件行为。

## 4. 约束与缺失
- 未发现 `Makefile`、`Dockerfile`、`docker-compose.yml`、`.github/workflows` 等标准化构建/CI 配置，跨平台交叉编译也未在 `go build` 中设置 `-ldflags` 或 `GOOS/GOARCH`。
- 前端 `package.json` 未定义 `dev/build/start` 等标准 npm/pnpm scripts，构建流程完全外置到 `scripts/`，导致 `pnpm run build` 不可用。
- 无自动化测试、lint、覆盖率收集步骤；`web/package.json` 的 `test` 字段仅为占位错误输出。
- 版本号策略仅存在于 `web/package.json` 的 `version: 1.0.0`，Go 侧无 `go version` 注入或 git tag 关联。