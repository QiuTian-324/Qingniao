import { ApiError, api, getAccessToken, getRefreshToken, saveTokens } from './request'
import type {
  AIChatEvent,
  AIChatPayload,
  AIConversationDetail,
  AIConversationItem,
  AIConversationListResp,
  AIModelListResp,
  GenerateAIImageResp
} from '@/types'
import http from './request'

const BASE = import.meta.env.VITE_API_BASE || '/api/v1'

export function listAIModels() {
  return api.get<AIModelListResp>('/ai/models')
}

export function listAIConversations() {
  return api.get<AIConversationListResp>('/ai/conversations')
}

export function getAIConversation(id: number) {
  return api.get<AIConversationDetail>(`/ai/conversations/${id}`)
}

export function updateAIConversation(id: number, data: { title?: string; model?: string }) {
  return api.put<AIConversationItem>(`/ai/conversations/${id}`, data)
}

export function deleteAIConversation(id: number) {
  return api.del<{ conversationId: number }>(`/ai/conversations/${id}`)
}

/** 文生图耗时较长，单独放宽超时（后端最长 180s） */
export function generateAIImage(data: { conversationId?: number; prompt: string; model: string; size: string }) {
  return http.post('/ai/images', data, { timeout: 300000 }) as unknown as Promise<GenerateAIImageResp>
}

async function tryRefresh(): Promise<boolean> {
  const rt = getRefreshToken()
  if (!rt) return false
  try {
    const res = await fetch(`${BASE}/auth/refresh`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refreshToken: rt })
    })
    const body = await res.json().catch(() => null)
    if (body?.code === 0 && body.data?.accessToken && body.data?.refreshToken) {
      saveTokens(body.data.accessToken, body.data.refreshToken)
      return true
    }
  } catch {
    /* ignore */
  }
  return false
}

/**
 * 以 fetch + ReadableStream 读取 SSE。EventSource 不能带 Authorization 头，
 * 所以这里自己解析 `data: {...}` 帧。
 */
export async function streamAIChat(
  payload: AIChatPayload,
  onEvent: (ev: AIChatEvent) => void,
  signal?: AbortSignal
): Promise<void> {
  const doFetch = (token: string) =>
    fetch(`${BASE}/ai/chat`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Accept: 'text/event-stream',
        Authorization: `Bearer ${token}`
      },
      body: JSON.stringify(payload),
      signal
    })

  let resp = await doFetch(getAccessToken())
  if (resp.status === 401) {
    const ok = await tryRefresh()
    if (ok) resp = await doFetch(getAccessToken())
  }

  if (!resp.ok) {
    let code = resp.status
    let message = ''
    try {
      const body = await resp.json()
      code = body?.code ?? code
      message = body?.message || ''
    } catch {
      /* ignore */
    }
    throw new ApiError(code, message || `AI 请求失败（${resp.status}）`)
  }

  const ctype = resp.headers.get('content-type') || ''
  if (!resp.body || !ctype.includes('text/event-stream')) {
    const body = await resp.json().catch(() => null)
    if (body?.code === 0) return
    throw new ApiError(body?.code ?? -1, body?.message || 'AI 请求失败')
  }

  const reader = resp.body.getReader()
  const decoder = new TextDecoder('utf-8')
  let buf = ''
  for (;;) {
    const { value, done } = await reader.read()
    if (done) break
    buf += decoder.decode(value, { stream: true })
    let idx: number
    while ((idx = buf.indexOf('\n\n')) >= 0) {
      const block = buf.slice(0, idx)
      buf = buf.slice(idx + 2)
      for (const line of block.split('\n')) {
        const s = line.trim()
        if (!s.startsWith('data:')) continue
        const data = s.slice(5).trim()
        if (!data) continue
        try {
          onEvent(JSON.parse(data) as AIChatEvent)
        } catch {
          /* 忽略无法解析的片段 */
        }
      }
    }
  }
}
