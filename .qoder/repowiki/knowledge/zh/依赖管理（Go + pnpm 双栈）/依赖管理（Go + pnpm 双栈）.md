---
kind: dependency_management
name: 依赖管理（Go + pnpm 双栈）
category: dependency_management
scope:
    - '**'
source_files:
    - server/go.mod
    - server/go.sum
    - web/package.json
    - web/pnpm-lock.yaml
---

本项目采用 Go 与 Node.js 双栈，各自使用官方生态的依赖管理方案：后端 Go 模块通过 go.mod/go.sum 声明与锁定，前端 Vue3 应用通过 package.json + pnpm-lock.yaml 管理。

### 后端（Go）
- 模块路径为 `slurm-web/server`，Go 版本固定为 1.26.5
- 所有第三方库在 `require` 中显式声明版本号（如 gin v1.12.0、gorm v1.31.2），间接依赖由 `go mod tidy` 生成并写入 `go.sum`
- 未使用 vendor 目录，也未配置 GOPRIVATE 或私有代理，默认走公共 Go 模块代理

### 前端（Vue3）
- 使用 pnpm（lockfileVersion 9.0），依赖以 `^` 语义化版本范围声明于 `package.json`
- 实际解析后的精确版本与完整性校验哈希记录在 `pnpm-lock.yaml` 中
- 项目未配置 .npmrc/.pnpmrc 中的私有 registry，亦无 overrides/resolutions 覆盖策略

### 约定与约束
- Go 依赖版本在 server/go.mod 中显式 pin 到具体小版本，变更需同步更新 go.sum
- 前端依赖使用 ^ 前缀允许次版本升级，构建可重现性由 web/pnpm-lock.yaml 保证
- 仓库未包含任何 vendoring（无 vendor/ 目录）、无私有镜像或代理配置、无依赖更新自动化脚本