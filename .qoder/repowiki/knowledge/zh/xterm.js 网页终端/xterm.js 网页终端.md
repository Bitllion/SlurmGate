---
kind: external_dependency
name: xterm.js 网页终端
slug: xtermjs
category: external_dependency
category_hints:
    - framework_behavior
scope:
    - '**'
---

### xterm.js 网页终端
- **角色**：前端提供浏览器内可交互的终端模拟能力，配合后端 WebSocket 实现远程命令执行
- **集成点**：`@xterm/addon-fit` 和 `@xterm/addon-web-links` 插件用于自适应窗口大小和链接点击；通过 `/terminal/ws` WebSocket 端点与后端通信
- **行为约定**：前端负责渲染和输入转发，后端负责 PTY 会话管理和命令执行，断线需支持自动重连