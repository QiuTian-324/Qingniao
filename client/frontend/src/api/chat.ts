import { api } from './request'
import type {
  ChatMessage,
  Conversation,
  ConversationListResp,
  ForwardResp,
  MemberListResp,
  MessageListResp,
  SendMessagePayload
} from '@/types'

export function createDirect(toUid: string) {
  return api.post<Conversation>('/conversations', { toUid })
}

export function listConversations() {
  return api.get<ConversationListResp>('/conversations')
}

export function getConversation(id: number) {
  return api.get<Conversation>(`/conversations/${id}`)
}

export function updateConversation(id: number, payload: Record<string, unknown>) {
  return api.put<Conversation>(`/conversations/${id}`, payload)
}

export function listMessages(
  id: number,
  params: { afterSeq?: number; beforeId?: number; page?: number; pageSize?: number } = {}
) {
  return api.get<MessageListResp>(`/conversations/${id}/messages`, params)
}

export function sendMessage(id: number, payload: SendMessagePayload) {
  return api.post<ChatMessage>(`/conversations/${id}/messages`, payload)
}

export function markRead(id: number, lastReadSeq: number) {
  return api.post<{ conversationId: number; lastReadSeq: number }>(`/conversations/${id}/read`, {
    lastReadSeq
  })
}

export function recallMessage(id: number) {
  return api.post<{ messageId: number }>(`/messages/${id}/recall`)
}

export function deleteMessage(id: number) {
  return api.del<{ messageId: number }>(`/messages/${id}`)
}

export function searchMessages(params: { keyword: string; conversationId: number; page?: number; pageSize?: number }) {
  return api.get<MessageListResp>('/messages/search', params)
}

export function createGroup(name: string, memberUids: string[]) {
  return api.post<Conversation>('/conversations/group', { name, memberUids })
}

export function listMembers(id: number) {
  return api.get<MemberListResp>(`/conversations/${id}/members`)
}

export function inviteMembers(id: number, memberUids: string[]) {
  return api.post<Conversation>(`/conversations/${id}/members`, { memberUids })
}

export function removeMember(id: number, uid: string) {
  return api.del<{ conversationId: number; uid: string }>(`/conversations/${id}/members/${encodeURIComponent(uid)}`)
}

export function updateMemberRole(id: number, uid: string, role: 0 | 1 | 2) {
  return api.put<{ conversationId: number; uid: string; role: number }>(
    `/conversations/${id}/members/${encodeURIComponent(uid)}`,
    { role }
  )
}

export function forwardMessage(id: number, conversationIds: number[]) {
  return api.post<ForwardResp>(`/messages/${id}/forward`, { conversationIds })
}
