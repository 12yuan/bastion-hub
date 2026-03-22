<template>
  <div class="terminal-page">
    <div class="terminal-header">
      <span class="host-info">
        <el-icon><Monitor /></el-icon>
        {{ hostInfo?.name || '加载中...' }} ({{ hostInfo?.host }}:{{ hostInfo?.port }})
      </span>
      <el-button type="danger" size="small" @click="disconnect">
        断开连接
      </el-button>
    </div>
    
    <div ref="terminalRef" class="terminal-container"></div>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Terminal } from 'xterm'
import { FitAddon } from 'xterm-addon-fit'
import { WebLinksAddon } from 'xterm-addon-web-links'
import 'xterm/css/xterm.css'
import { Monitor } from '@element-plus/icons-vue'
import { hostApi } from '@/api/host'

const route = useRoute()
const router = useRouter()

// 主机信息
const hostInfo = ref(null)

// 终端相关
const terminalRef = ref()
let terminal = null
let fitAddon = null
let ws = null

/**
 * 初始化终端
 */
function initTerminal() {
  terminal = new Terminal({
    theme: {
      background: '#1e1e1e',
      foreground: '#d4d4d4',
      cursor: '#d4d4d4',
      selection: 'rgba(255, 255, 255, 0.3)',
      black: '#000000',
      red: '#cd3131',
      green: '#0dbc79',
      yellow: '#e5e510',
      blue: '#2472c8',
      magenta: '#bc3fbc',
      cyan: '#11a8cd',
      white: '#e5e5e5',
      brightBlack: '#666666',
      brightRed: '#f14c4c',
      brightGreen: '#23d18b',
      brightYellow: '#f5f543',
      brightBlue: '#3b8eea',
      brightMagenta: '#d670d6',
      brightCyan: '#29b8db',
      brightWhite: '#e5e5e5'
    },
    fontFamily: 'Consolas, "Courier New", monospace',
    fontSize: 14,
    cursorBlink: true,
    cursorStyle: 'bar'
  })
  
  // 加载插件
  fitAddon = new FitAddon()
  terminal.loadAddon(fitAddon)
  terminal.loadAddon(new WebLinksAddon())
  
  // 挂载到 DOM
  terminal.open(terminalRef.value)
  fitAddon.fit()
  
  // 监听窗口大小变化
  window.addEventListener('resize', () => {
    fitAddon.fit()
  })
  
  // 监听用户输入
  terminal.onData(data => {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type: 'input', data }))
    }
  })
}

/**
 * 连接 WebSocket
 */
function connectWebSocket() {
  const hostId = route.params.hostId
  const token = localStorage.getItem('token')
  const wsUrl = `${location.protocol === 'https:' ? 'wss:' : 'ws:'}//${location.host}/api/ws/ssh/${hostId}?token=${token}`
  
  ws = new WebSocket(wsUrl)
  
  ws.onopen = () => {
    terminal.writeln('\x1b[32m[连接成功]\x1b[0m')
  }
  
  ws.onmessage = event => {
    const data = JSON.parse(event.data)
    if (data.type === 'output') {
      terminal.write(data.data)
    } else if (data.type === 'error') {
      terminal.writeln(`\x1b[31m[错误] ${data.message}\x1b[0m`)
    }
  }
  
  ws.onerror = () => {
    terminal.writeln('\x1b[31m[连接错误]\x1b[0m')
  }
  
  ws.onclose = () => {
    terminal.writeln('\x1b[33m[连接已关闭]\x1b[0m')
  }
}

/**
 * 断开连接
 */
function disconnect() {
  if (ws) {
    ws.close()
  }
  router.push('/hosts')
}

/**
 * 加载主机信息
 */
async function loadHostInfo() {
  try {
    const res = await hostApi.getDetail(route.params.hostId)
    hostInfo.value = res
  } catch (error) {
    ElMessage.error('获取主机信息失败')
  }
}

onMounted(async () => {
  await loadHostInfo()
  initTerminal()
  connectWebSocket()
})

onBeforeUnmount(() => {
  if (ws) {
    ws.close()
  }
  if (terminal) {
    terminal.dispose()
  }
  window.removeEventListener('resize', () => {})
})
</script>

<style scoped>
.terminal-page {
  height: calc(100vh - 140px);
  display: flex;
  flex-direction: column;
  background: #1e1e1e;
  border-radius: 4px;
  overflow: hidden;
}

.terminal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 20px;
  background: #2d2d2d;
  border-bottom: 1px solid #3d3d3d;
}

.host-info {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #e5e5e5;
  font-size: 14px;
}

.terminal-container {
  flex: 1;
  padding: 10px;
}
</style>
