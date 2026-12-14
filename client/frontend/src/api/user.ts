import { api } from './request'
import type { SearchUsersResp, UserCard, UserMe } from '@/types'

export interface UpdateProfilePayload {
  nickname?: string
  avatar?: string
  gender?: number
  signature?: string
  region?: string
}

export function updateProfile(payload: UpdateProfilePayload) {
  return api.put<UserMe>('/users/me', payload)
}

export function changePassword(payload: {
  oldPassword: string
  newPassword: string
  confirmPassword: string
}) {
  return api.put<null>('/users/me/password', payload)
}

export function searchUsers(keyword: string, limit = 10) {
  return api.get<SearchUsersResp>('/users/search', { keyword, limit })
}

export function fetchUserCard(uid: string) {
  return api.get<UserCard>(`/users/card/${uid}`)
}
