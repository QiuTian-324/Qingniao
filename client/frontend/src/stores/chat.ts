import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import * as chatApi from '@/api/chat'
import { uploadFile } from '@/api/file'
import type {
  ChatMessage,
  Conversation,
  SendMessagePayload,
  WsEventLike
} from '@/types'

interface PendingMessage {
  conversationId: number
  payload: SendMessagePayload
}

function newClientMsgId(): string {
  const c = globalThis.crypto as Crypto & { randomUUID?: () => string }
  if (c?.randomUUID) return c.randomUUID()
  return `m_${Date.now()}_${Math.random().toString(36).slice(2, 10)}`
}

export const useChatStore = defineStore('chat', () => {
  const conversations = ref<Conversation[]>([])
  const activeId = ref<number | null>(null)
  const messages = ref<Record<number, ChatMessage[]>>({})
  const loaded = ref<Record<number, boolean>>({})
  const loading = ref(false)
  const sending = ref(false)
  const pending = ref<PendingMessage[]>([])

  const activeConversation = computed(
    () => conversations.value.find((c) => c.id === activeId.value) ?? null
  )
  const activeMessages = computed(() =>
    activeId.value === null ? [] : messages.value[activeId.value] ?? []
  )
  const totalUnread = computed(() =>
    conversations.value.reduce((sum, c) => sum + c.unreadCount, 0)
  )

  function reset() {
    conversations.value = []
    activeId.value = null
    messages.value = {}
    loaded.value = {}
    pending.value = []
  }

  function upsertMessage(convId: number, msg: ChatMessage) {
    const list = messages.value[convId] ? [...messages.value[convId]] : []
    const idx = list.findIndex((m) => m.id === msg.id || m.clientMsgId === msg.clientMsgId)
    if (idx >= 0) list[idx] = msg
    else list.push(msg)
    list.sort((a, b) => a.seq - b.seq || a.id - b.id)
    messages.value[convId] = list
    loaded.value[convId] = true
    const conv = conversations.value.find((c) => c.id === convId)
    if (conv) {
      conv.lastMessage = msg
      conv.lastMsgAt = msg.createdAt
      if (convId !== activeId.value && msg.status !== 0) conv.unreadCount += 1
    }
  }

  function replaceConversation(conv: Conversation) {
    const idx = conversations.value.findIndex((c) => c.id === conv.id)
    if (idx >= 0) conversations.value[idx] = conv
    else conversations.value.unshift(conv)
  }

  async function loadConversations() {
    const data = await chatApi.listConversations()
    conversations.value = data.list
  }

  async function loadMessages(id: number, mode: 'latest' | 'older' | 'incremental' = 'latest') {
    loading.value = true
    try {
      const list = messages.value[id] ?? []
      const params: Record<string, number> = { pageSize: 50 }
      if (mode === 'older' && list.length) params.beforeId = list[0].id
      if (mode === 'incremental' && list.length) params.afterSeq = list[list.length - 1].seq
      const data = await chatApi.listMessages(id, params)
      if (mode === 'older') {
        const merged = [...data.list, ...list]
        const seen = new Set<string>()
        messages.value[id] = merged.filter((m) => {
          if (seen.has(m.clientMsgId)) return false
          seen.add(m.clientMsgId)
          return true
        })
      } else if (mode === 'incremental') {
        for (const m of data.list) upsertMessage(id, m)
      } else {
        messages.value[id] = data.list
        loaded.value[id] = true
      }
      return data.list
    } finally {
      loading.value = false
    }
  }

  async function markRead(id: number) {
    const list = messages.value[id] ?? []
    const maxSeq = list.length ? list[list.length - 1].seq : 0
    if (!maxSeq) return
    try {
      await chatApi.markRead(id, maxSeq)
      const conv = conversations.value.find((c) => c.id === id)
      if (conv) {
        conv.unreadCount = 0
        conv.lastReadSeq = Math.max(conv.lastReadSeq, maxSeq)
      }
    } catch {
      // 已读失败不影响阅读，下次进入会重试
    }
  }

  async function openConversation(id: number) {
    activeId.value = id
    const conv = conversations.value.find((c) => c.id === id)
    if (conv) conv.unreadCount = 0
    if (!loaded.value[id]) await loadMessages(id, 'latest')
    await markRead(id)
  }

  async function openDirect(uid: string) {
    let conv = conversations.value.find((c) => c.type === 1 && c.peerUid === uid)
    if (!conv) {
      conv = await chatApi.createDirect(uid)
      replaceConversation(conv)
    }
    await openConversation(conv.id)
    return conv
  }

  async function createGroup(name: string, memberUids: string[]) {
    const conv = await chatApi.createGroup(name, memberUids)
    replaceConversation(conv)
    await openConversation(conv.id)
    return conv
  }

  async function dispatch(payload: SendMessagePayload) {
    const convId = activeId.value
    if (convId === null) throw new Error('请先选择会话')
    sending.value = true
    try {
      const msg = await chatApi.sendMessage(convId, payload)
      upsertMessage(convId, msg)
      const idx = pending.value.findIndex((p) => p.payload.clientMsgId === payload.clientMsgId)
      if (idx >= 0) pending.value.splice(idx, 1)
      return msg
    } catch (err) {
      if (!pending.value.some((p) => p.payload.clientMsgId === payload.clientMsgId)) {
        pending.value.push({ conversationId: convId, payload })
      }
      throw err
    } finally {
      sending.value = false
    }
  }

  async function sendText(content: string, atUids: string[] = [], replyTo?: number) {
    const text = content.trim()
    if (!text) return null
    return dispatch({
      clientMsgId: newClientMsgId(),
      msgType: 1,
      content: text,
      atUids: atUids.length ? atUids : undefined,
      replyTo
    })
  }

  async function sendFile(file: File, kind: 'image' | 'file' | 'voice' = 'file', duration = 0) {
    const stored = await uploadFile(file, kind, duration)
    const msgType = kind === 'image' ? 2 : kind === 'voice' ? 4 : 3
    return dispatch({
      clientMsgId: newClientMsgId(),
      msgType,
      content: stored.hash,
      extra: {
        fileName: file.name,
        size: stored.size,
        mime: stored.mime,
        width: stored.width,
        height: stored.height,
        duration: stored.duration,
        url: stored.url,
        thumbUrl: stored.thumbUrl
      }
    })
  }

  async function retryPending() {
    const queue = [...pending.value]
    for (const item of queue) {
      try {
        const msg = await chatApi.sendMessage(item.conversationId, item.payload)
        upsertMessage(item.conversationId, msg)
        pending.value = pending.value.filter((p) => p.payload.clientMsgId !== item.payload.clientMsgId)
      } catch {
        // 保留在队列里等下次重试
      }
    }
  }

  async function recall(id: number) {
    const msg = activeMessages.value.find((m) => m.id === id)
    if (!msg) return
    await chatApi.recallMessage(id)
    msg.status = 0
  }

  async function deleteMsg(id: number) {
    await chatApi.deleteMessage(id)
    if (activeId.value !== null) {
      messages.value[activeId.value] = (messages.value[activeId.value] ?? []).filter((m) => m.id !== id)
    }
  }

  async function setPinned(id: number, pinned: boolean) {
    const conv = await chatApi.updateConversation(id, { pinned })
    replaceConversation(conv)
  }

  async function setMute(id: number, mute: boolean) {
    const conv = await chatApi.updateConversation(id, { mute })
    replaceConversation(conv)
  }

  async function renameGroup(id: number, name: string) {
    const conv = await chatApi.updateConversation(id, { name })
    replaceConversation(conv)
  }

  async function invite(id: number, uids: string[]) {
    const conv = await chatApi.inviteMembers(id, uids)
    replaceConversation(conv)
  }

  async function removeMember(id: number, uid: string) {
    await chatApi.removeMember(id, uid)
    await loadConversations()
  }

  async function setRole(id: number, uid: string, role: 0 | 1 | 2) {
    await chatApi.updateMemberRole(id, uid, role)
    await loadConversations()
  }

  function handleWsEvent(event: WsEventLike) {
    const data = event.data as Record<string, unknown>
    switch (event.type) {
      case 'message.new': {
        const msg = data?.message as ChatMessage | undefined
        if (!msg) break
        upsertMessage(msg.conversationId, msg)
        if (msg.conversationId === activeId.value) void markRead(msg.conversationId)
        break
      }
      case 'message.read': {
        const conv = conversations.value.find((c) => c.id === Number(data?.conversationId))
        if (conv) conv.lastReadSeq = Math.max(conv.lastReadSeq, Number(data?.lastReadSeq ?? 0))
        break
      }
      case 'message.recalled': {
        const id = Number(data?.messageId)
        const convId = Number(data?.conversationId)
        const msg = (messages.value[convId] ?? []).find((m) => m.id === id)
        if (msg) msg.status = 0
        if (convId === activeId.value) {
          const conv = conversations.value.find((c) => c.id === convId)
          if (conv?.lastMessage?.id === id) conv.lastMessage.content = '消息已撤回'
        }
        break
      }
      case 'conversation.new':
        void loadConversations()
        break
      case 'conversation.updated': {
        const conv = data?.conversation as Conversation | undefined
        if (conv) replaceConversation(conv)
        else void loadConversations()
        break
      }
      case 'connected':
        void retryPending()
        void loadConversations()
        break
      default:
        break
    }
  }

  return {
    conversations, activeId, messages, loaded, loading, sending, pending,
    activeConversation, activeMessages, totalUnread,
    reset, loadConversations, loadMessages, markRead, openConversation, openDirect,
    createGroup, sendText, sendFile, retryPending, recall, deleteMsg,
    setPinned, setMute, renameGroup, invite, removeMember, setRole, handleWsEvent
  }
})
