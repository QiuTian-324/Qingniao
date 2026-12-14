import { getAccessToken } from '@/api/request'

export interface WsEvent {
  type: string
  data: unknown
  ts: number
}

type Handler = (event: WsEvent) => void

const WS_URL = import.meta.env.VITE_WS_BASE || 'ws://127.0.0.1:8080/api/v1/ws'
const HEARTBEAT_INTERVAL = 30_000
const MAX_BACKOFF = 30_000

let socket: WebSocket | null = null
let handler: Handler | null = null
let reconnectTimer: number | null = null
let heartbeatTimer: number | null = null
let retryCount = 0
let closedByUser = false

export function connectWS(onEvent: Handler): void {
  handler = onEvent
  closedByUser = false
  retryCount = 0
  open()
}

export function disconnectWS(): void {
  closedByUser = true
  clearTimers()
  detach(socket)
  socket?.close()
  socket = null
}

function clearTimers(): void {
  if (reconnectTimer !== null) {
    window.clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
  if (heartbeatTimer !== null) {
    window.clearInterval(heartbeatTimer)
    heartbeatTimer = null
  }
}

function detach(ws: WebSocket | null): void {
  if (!ws) return
  ws.onopen = null
  ws.onmessage = null
  ws.onclose = null
  ws.onerror = null
}

function open(): void {
  const token = getAccessToken()
  if (!token) return

  clearTimers()
  detach(socket)
  if (socket && socket.readyState === WebSocket.OPEN) {
    socket.close()
  }

  try {
    socket = new WebSocket(`${WS_URL}?token=${encodeURIComponent(token)}`)
  } catch {
    scheduleReconnect()
    return
  }

  socket.onopen = () => {
    retryCount = 0
    startHeartbeat()
  }

  socket.onmessage = (ev: MessageEvent) => {
    try {
      const payload = JSON.parse(ev.data as string) as WsEvent
      if (payload.type === 'pong') return
      handler?.(payload)
    } catch {
      // 忽略无法解析的帧
    }
  }

  socket.onclose = () => {
    clearTimers()
    if (!closedByUser) scheduleReconnect()
  }

  socket.onerror = () => {
    socket?.close()
  }
}

function startHeartbeat(): void {
  if (heartbeatTimer !== null) window.clearInterval(heartbeatTimer)
  heartbeatTimer = window.setInterval(() => {
    if (socket?.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({ type: 'ping' }))
    }
  }, HEARTBEAT_INTERVAL)
}

function scheduleReconnect(): void {
  if (closedByUser) return
  const delay = Math.min(1000 * 2 ** retryCount, MAX_BACKOFF)
  retryCount += 1
  reconnectTimer = window.setTimeout(() => open(), delay)
}
