#!/bin/bash
# Slurm-Web 开发模式启动
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
PID_DIR="$PROJECT_DIR/.pids"

mkdir -p "$PID_DIR"

echo "===== Slurm-Web 开发模式 ====="

# 精确停止旧进程（仅限本项目 PID 文件记录的进程）
stop_old() {
    if [ -f "$PID_DIR/server.pid" ]; then
        OPID=$(cat "$PID_DIR/server.pid")
        if kill -0 "$OPID" 2>/dev/null; then
            kill "$OPID" 2>/dev/null
            echo "已停止旧后端进程 (PID: $OPID)"
        fi
        rm -f "$PID_DIR/server.pid"
    fi
    if [ -f "$PID_DIR/frontend.pid" ]; then
        OPID=$(cat "$PID_DIR/frontend.pid")
        if kill -0 "$OPID" 2>/dev/null; then
            kill "$OPID" 2>/dev/null
            echo "已停止旧前端进程 (PID: $OPID)"
        fi
        rm -f "$PID_DIR/frontend.pid"
    fi
}

# 清理函数
cleanup() {
    echo "正在停止服务..."
    [ -n "$BACKEND_PID" ] && kill "$BACKEND_PID" 2>/dev/null
    [ -n "$FRONTEND_PID" ] && kill "$FRONTEND_PID" 2>/dev/null
    rm -f "$PID_DIR/server.pid" "$PID_DIR/frontend.pid"
    exit
}
trap cleanup INT TERM

stop_old

# 1. Start backend
echo "[后端] 启动在 0.0.0.0:8095"
cd "$PROJECT_DIR/server"
go build -o server ./cmd/server/ 2>/dev/null
./server &
BACKEND_PID=$!
echo $BACKEND_PID > "$PID_DIR/server.pid"

# 2. Start frontend dev server
echo "[前端] 启动在 0.0.0.0:3000"
cd "$PROJECT_DIR/web"
pnpm vite --host 0.0.0.0 --port 3000 &
FRONTEND_PID=$!
echo $FRONTEND_PID > "$PID_DIR/frontend.pid"

echo ""
echo "后端 API: http://localhost:8095/api/v1"
echo "前端页面: http://localhost:3000"
echo "管理员账号: admin / admin123"
echo ""
echo "按 Ctrl+C 停止所有服务"

wait
