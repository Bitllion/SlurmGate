<template>
  <div class="terminal-page">
    <!-- Connection Settings Panel -->
    <div class="config-panel" v-if="showConfig">
      <div class="config-header">
        <strong>SSH 连接配置</strong>
        <el-button link size="small" @click="showConfig = false" v-if="wsConnected">隐藏</el-button>
      </div>
      <el-form label-width="70px" size="small" @submit.prevent="handleConnect">
        <el-form-item label="主机地址">
          <el-input v-model="config.host" placeholder="192.168.1.100" />
        </el-form-item>
        <el-form-item label="端口">
          <el-input-number v-model="config.port" :min="1" :max="65535" style="width:100%" />
        </el-form-item>
        <el-form-item label="用户名">
          <el-input v-model="config.username" placeholder="root" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="config.password" type="password" show-password placeholder="SSH 密码" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleConnect" :loading="connecting" style="width:100%">
            {{ wsConnected ? '重新连接' : '连接终端' }}
          </el-button>
          <el-button v-if="!config.host" @click="useLocalTerminal" size="small" style="margin-top:4px;width:100%">
            或使用本地终端
          </el-button>
        </el-form-item>
      </el-form>
      <div class="conn-status" v-if="connStatus">
        <el-tag :type="connStatus.type" size="small">{{ connStatus.text }}</el-tag>
      </div>
    </div>

    <!-- Terminal Container -->
    <div class="term-main">
      <div class="term-toolbar">
        <el-button size="small" @click="showConfig = !showConfig">
          <el-icon><Setting /></el-icon> {{ showConfig ? '收起' : '配置' }}
        </el-button>
        <el-button size="small" @click="handleDisconnect" v-if="wsConnected" type="danger" plain>断开</el-button>
        <div class="status-right">
          <span :class="['dot', wsConnected ? 'green' : 'red']"></span>
          {{ wsConnected ? '已连接' : '未连接' }}
        </div>
      </div>
      <div ref="terminalEl" class="terminal"></div>
    </div>

    <!-- Quick Commands -->
    <div class="quick-commands">
      <strong>常用命令</strong>
      <div v-for="cmd in quickCommands" :key="cmd.cmd" class="cmd-item" @click="sendCommand(cmd.cmd)">
        <code>{{ cmd.cmd }}</code>
        <span>{{ cmd.desc }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted, nextTick } from 'vue'
import { Terminal } from 'xterm'
import { FitAddon } from '@xterm/addon-fit'
import { WebLinksAddon } from '@xterm/addon-web-links'
import 'xterm/css/xterm.css'
import { ElMessage } from 'element-plus'
import api from '@/api'

const terminalEl = ref<HTMLElement>()
let term: Terminal | null = null
let ws: WebSocket | null = null
let fitAddon: FitAddon | null = null

const showConfig = ref(true)
const connecting = ref(false)
const wsConnected = ref(false)
const connStatus = ref<{ type: string; text: string } | null>(null)

const config = reactive({
  host: '',
  port: 22,
  username: '',
  password: '',
})

const quickCommands = [
  { cmd: 'sinfo', desc: '查看分区状态' },
  { cmd: 'squeue', desc: '查看作业队列' },
  { cmd: 'squeue -u $USER', desc: '查看我的作业' },
  { cmd: 'scontrol show node', desc: '查看节点详情' },
  { cmd: 'sacct', desc: '查看作业记录' },
  { cmd: 'scancel <job-id>', desc: '取消作业' },
  { cmd: 'ls -la', desc: '文件列表' },
  { cmd: 'df -h', desc: '磁盘使用' },
  { cmd: 'free -h', desc: '内存使用' },
  { cmd: 'top -bn1 | head -20', desc: '系统负载' },
]

function updateStatus(type: string, text: string) {
  connStatus.value = { type, text }
}

async function loadConfig() {
  try {
    const res = await api.get('/user/terminal-config')
    const d = res.data
    if (d.host) {
      config.host = d.host
      config.port = d.port || 22
      config.username = d.username || ''
    }
  } catch { /* ignore */ }
}

async function saveConfig() {
  try {
    await api.put('/user/terminal-config', {
      host: config.host,
      port: config.port,
      username: config.username,
      password: config.password,
    })
  } catch { /* ignore */ }
}

function disconnect() {
  if (ws) {
    ws.onclose = null // prevent reconnect trigger
    ws.close()
    ws = null
  }
  wsConnected.value = false
  updateStatus('info', '已断开连接')
}

async function handleConnect() {
  if (!config.host) {
    useLocalTerminal()
    return
  }
  connecting.value = true
  disconnect()
  await saveConfig()
  updateStatus('info', '正在连接...')

  // Build WS URL with token for auth
  const token = localStorage.getItem('access_token') || ''
  const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = `${protocol}//${location.host}/api/v1/terminal/ws?token=${token}`

  ws = new WebSocket(wsUrl)
  ws.onopen = () => {
    connecting.value = false
    wsConnected.value = true
    updateStatus('success', `已连接 ${config.host}:${config.port}`)
    showConfig.value = false
    if (term) {
      term.reset()
      term.focus()
    }
  }
  ws.onmessage = (event) => {
    if (term) term.write(event.data)
  }
  ws.onclose = () => {
    wsConnected.value = false
    connecting.value = false
    updateStatus('danger', '连接已断开')
    if (term) term.write('\r\n\x1b[31m[连接已断开]\x1b[0m\r\n')
    ws = null
  }
  ws.onerror = () => {
    connecting.value = false
    updateStatus('danger', '连接失败')
    wsConnected.value = false
  }
}

function useLocalTerminal() {
  disconnect()
  updateStatus('info', '正在启动本地终端...')
  connecting.value = true

  const token = localStorage.getItem('access_token') || ''
  const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = `${protocol}//${location.host}/api/v1/terminal/ws?token=${token}`

  ws = new WebSocket(wsUrl)
  ws.onopen = () => {
    connecting.value = false
    wsConnected.value = true
    updateStatus('success', '已连接 (本地终端)')
    showConfig.value = false
    if (term) {
      term.reset()
      term.focus()
    }
  }
  ws.onmessage = (event) => {
    if (term) term.write(event.data)
  }
  ws.onclose = () => {
    wsConnected.value = false
    connecting.value = false
    updateStatus('danger', '连接已断开')
    if (term) term.write('\r\n\x1b[31m[连接已断开]\x1b[0m\r\n')
    ws = null
  }
  ws.onerror = () => {
    connecting.value = false
    updateStatus('danger', '连接失败')
    wsConnected.value = false
  }
}

function handleDisconnect() {
  disconnect()
  updateStatus('info', '已断开')
  showConfig.value = true
}

function sendCommand(cmd: string) {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(cmd + '\n')
  } else {
    ElMessage.warning('请先连接终端')
  }
}

onMounted(async () => {
  await nextTick()
  if (!terminalEl.value) return

  term = new Terminal({
    cursorBlink: true,
    fontSize: 14,
    fontFamily: 'Menlo, Monaco, "Courier New", monospace',
    theme: { background: '#1e1e1e', foreground: '#d4d4d4' },
    allowProposedApi: true,
  })

  fitAddon = new FitAddon()
  term.loadAddon(fitAddon)
  term.loadAddon(new WebLinksAddon())
  term.open(terminalEl.value)
  fitAddon.fit()

  term.onData((data) => {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(data)
    }
  })

  // Load saved config
  await loadConfig()

  // Handle resize
  const onResize = () => {
    fitAddon?.fit()
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        cols: term?.cols || 80,
        rows: term?.rows || 24,
      }))
    }
  }
  window.addEventListener('resize', onResize)

  // Clean up on unmount
  onUnmounted(() => {
    window.removeEventListener('resize', onResize)
    disconnect()
    term?.dispose()
  })
})

onUnmounted(() => {
  disconnect()
  term?.dispose()
})
</script>

<style scoped>
.terminal-page {
  background: #1e1e1e;
  border-radius: 4px;
  overflow: hidden;
  display: flex;
  height: calc(100vh - 100px);
}

/* Config panel */
.config-panel {
  width: 260px;
  background: #252526;
  padding: 12px;
  border-right: 1px solid #333;
  overflow-y: auto;
  flex-shrink: 0;
}
.config-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  color: #ccc;
  margin-bottom: 10px;
  font-size: 13px;
}
.config-panel :deep(.el-form-item) {
  margin-bottom: 10px;
}
.config-panel :deep(.el-form-item__label) {
  color: #999;
}
.conn-status {
  margin-top: 8px;
  text-align: center;
}

/* Terminal main area */
.term-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.term-toolbar {
  background: #2d2d2d;
  padding: 4px 12px;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}
.status-right {
  margin-left: auto;
  color: #999;
  font-size: 12px;
  display: flex;
  align-items: center;
  gap: 6px;
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  display: inline-block;
}
.dot.green { background: #4caf50; }
.dot.red { background: #f44336; }

.terminal {
  flex: 1;
  padding: 4px;
}

/* Quick commands */
.quick-commands {
  width: 180px;
  background: #252526;
  padding: 12px;
  overflow-y: auto;
  flex-shrink: 0;
  border-left: 1px solid #333;
}
.quick-commands strong {
  color: #ccc;
  font-size: 13px;
  display: block;
  margin-bottom: 8px;
}
.cmd-item {
  padding: 5px 8px;
  cursor: pointer;
  border-radius: 4px;
  margin-bottom: 2px;
}
.cmd-item:hover { background: #333; }
.cmd-item code {
  color: #4ec9b0;
  font-size: 11px;
  display: block;
}
.cmd-item span {
  color: #888;
  font-size: 10px;
}
</style>
