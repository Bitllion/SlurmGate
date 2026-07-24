---
kind: configuration_system
name: Slurm-Web 配置系统（YAML + 环境变量覆盖）
category: configuration_system
scope:
    - '**'
source_files:
    - server/config/config.yaml
    - server/internal/config/config.go
    - server/cmd/server/main.go
---

## 1. 使用的系统与框架
- 配置文件格式：YAML（gopkg.in/yaml.v3）
- 加载方式：程序启动时从文件系统读取，并通过单一环境变量 `CONFIG_PATH` 覆盖默认路径
- 结构体映射：使用 Go struct 的 yaml tag 将 YAML 键直接映射到强类型配置结构

## 2. 核心文件与位置
- `server/config/config.yaml`：应用主配置文件，包含 server、database、jwt、slurm、file、terminal、rate_limit、collector 等全部运行时参数
- `server/internal/config/config.go`：定义所有配置结构体及 `Load(path)` 函数，负责解析 YAML 到内存结构
- `server/cmd/server/main.go`：应用入口，确定配置文件路径并调用 `config.Load`，随后将配置注入数据库初始化、采集器、路由等模块

## 3. 架构与设计约定
- **单文件集中式配置**：所有配置项集中在 `config.yaml` 中，按功能域分组（server / database / jwt / slurm / file / terminal / rate_limit / collector），每个分组对应一个子结构体
- **结构化配置模型**：通过 `Config` 根结构体聚合各子配置，使用 `yaml:"..."` tag 与 YAML 字段一一映射，保证编译期类型安全
- **环境变量覆盖机制**：仅支持 `CONFIG_PATH` 环境变量覆盖配置文件路径；配置值本身不支持环境变量或 .env 覆盖，属于纯文件驱动
- **默认路径策略**：未设置 `CONFIG_PATH` 时默认加载 `config/config.yaml`（相对于可执行文件工作目录）
- **配置即依赖注入**：`main()` 中将 `*Config` 指针直接传递给 `dbpkg.Init`、`collector.StartCollector`、`router.Setup`，由这些模块自行消费所需字段

## 4. 约束与规则
- 配置文件必须为合法 YAML，否则 `config.Load` 返回错误并导致进程退出（`log.Fatalf`）
- 所有配置字段均为必填：struct 中无零值默认处理，缺失字段会导致零值（如端口 0、空字符串等），由下游模块在使用时暴露问题
- 不支持多环境配置合并或优先级覆盖（除 `CONFIG_PATH` 切换文件外），无法在同一进程中叠加多个配置文件
- 前端（Vue3）不直接参与后端配置加载，前后端配置解耦，前端通过 API 访问后端服务

## 5. 已知局限
- 缺少配置校验层（如范围检查、必填验证），依赖运行时代码发现错误
- 敏感信息（如 database.password、jwt.secret）以明文存储在 YAML 文件中，无密钥管理服务集成
- 不支持热重载，修改配置需重启服务生效