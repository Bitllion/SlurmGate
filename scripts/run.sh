#!/bin/bash
# Slurm-Web 一键启动脚本
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
PID_DIR="$PROJECT_DIR/.pids"
mkdir -p "$PID_DIR"

echo "===== Slurm-Web 项目启动 ====="

# 1. Build frontend
echo "[1/3] 构建前端..."
cd "$PROJECT_DIR/web"
if [ ! -d "dist" ] || [ "$1" = "--rebuild" ]; then
    pnpm vite build
    echo "前端构建完成"
else
    echo "前端已构建 (使用 --rebuild 强制重建)"
fi

# 2. Build backend
echo "[2/3] 构建后端..."
cd "$PROJECT_DIR/server"
go build -o server ./cmd/server/
echo "后端构建完成"

# 3. Start server
echo "[3/3] 启动服务 (0.0.0.0:8095)..."
cd "$PROJECT_DIR/server"
./server &
SERVER_PID=$!
echo $SERVER_PID > "$PID_DIR/server.pid"

echo ""
echo "服务已启动: http://$(hostname -I 2>/dev/null | awk '{print $1}' || echo 'localhost'):8095"
echo "管理员账号: admin / admin123"
echo ""
echo "停止服务: bash scripts/stop.sh"

# Handle shutdown
trap 'kill $SERVER_PID 2>/dev/null; rm -f "$PID_DIR/server.pid"; exit' INT TERM
wait
