---
kind: external_dependency
name: Slurm 作业调度系统
slug: slurm
category: external_dependency
category_hints:
    - vendor_identity
    - client_constraint
scope:
    - '**'
---

### Slurm 作业调度系统
- **角色**：本项目的核心外部依赖，后端通过命令行工具与本地 Slurm 集群交互（sbatch/squeue/scontrol/scancel 等）
- **集成点**：`server/internal/pkg/slurm/client.go` 封装所有 Slurm 命令调用；`server/config/config.yaml` 中 `slurm.bin_path` 指定命令路径（默认 `/usr/local/slurm/bin`）
- **约束**：当前仅支持本地模式（同一台机器运行 Slurm），终端模块的 `terminal.local_mode=true` 时通过 PTY 以 su 方式执行命令；若切换为 SSH 远程模式需配置 `terminal.ssh_host`
- **验证**：确认实际环境中 `sinfo`/`squeue`/`sbatch` 等命令可用且 PATH 正确