import { api } from './request'
import type {
  CreateMomentPayload,
  MomentCommentItem,
  MomentItem,
  MomentLikeResp,
  MomentListResp
} from '@/types'

export function listMoments(params: { page?: number; pageSize?: number; uid?: string } = {}) {
  return api.get<MomentListResp>('/moments', params)
}

export function getMoment(id: number) {
  return api.get<MomentItem>(`/moments/${id}`)
}

export function createMoment(payload: CreateMomentPayload) {
  return api.post<MomentItem>('/moments', payload)
}

export function deleteMoment(id: number) {
  return api.del<{ momentId: number }>(`/moments/${id}`)
}

export function likeMoment(id: number) {
  return api.post<MomentLikeResp>(`/moments/${id}/like`)
}

export function unlikeMoment(id: number) {
  return api.del<MomentLikeResp>(`/moments/${id}/like`)
}

export function commentMoment(id: number, content: string, replyTo?: number | null) {
  return api.post<MomentCommentItem>(`/moments/${id}/comments`, { content, replyTo: replyTo ?? null })
}

export function deleteMomentComment(id: number, commentId: number) {
  return api.del<{ momentId: number; commentId: number }>(`/moments/${id}/comments/${commentId}`)
}
