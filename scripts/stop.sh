#!/bin/bash
# Slurm-Web 停止脚本（仅停止本项目 PID 文件记录的进程，不误杀其他服务）

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
PID_DIR="$PROJECT_DIR/.pids"

stopped=0
for f in "$PID_DIR"/*.pid; do
    [ -f "$f" ] || continue
    PID=$(cat "$f")
    if kill -0 "$PID" 2>/dev/null; then
        kill "$PID" 2>/dev/null
        echo "已停止进程 PID: $PID ($(basename "$f"))"
        stopped=$((stopped + 1))
    fi
    rm -f "$f"
done

if [ $stopped -eq 0 ]; then
    echo "没有运行中的 Slurm-Web 进程"
fi
