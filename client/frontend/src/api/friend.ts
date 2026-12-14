import { api } from './request'
import type {
  BatchAcceptResp,
  BlockedListResp,
  CreateGroupResp,
  FriendItem,
  FriendListResp,
  FriendRequestListResp,
  GroupListResp,
  MoveFriendsResp,
  UnreadResp
} from '@/types'

export function fetchFriends() {
  return api.get<FriendListResp>('/friends')
}

export function updateFriend(
  uid: string,
  payload: { remark?: string; groupName?: string; isStar?: boolean }
) {
  return api.put<null>(`/friends/${uid}`, payload)
}

export function deleteFriend(uid: string) {
  return api.del<null>(`/friends/${uid}`)
}

export function sendFriendRequest(payload: { toUid: string; message?: string; remark?: string }) {
  return api.post<{ requestId: number; status: number; createdAt: string }>(
    '/friend-requests',
    payload
  )
}

export function fetchFriendRequests(params: {
  type: 'received' | 'sent'
  status?: string
  page?: number
  pageSize?: number
}) {
  return api.get<FriendRequestListResp>('/friend-requests', params)
}

export function fetchUnread() {
  return api.get<UnreadResp>('/friend-requests/unread')
}

export function acceptFriendRequest(id: number, payload?: { remark?: string; groupName?: string }) {
  return api.post<{ friend: FriendItem }>(`/friend-requests/${id}/accept`, payload ?? {})
}

export function rejectFriendRequest(id: number) {
  return api.post<null>(`/friend-requests/${id}/reject`)
}

export function cancelFriendRequest(id: number) {
  return api.post<null>(`/friend-requests/${id}/cancel`)
}

export function batchAcceptFriendRequests(ids: number[]) {
  return api.post<BatchAcceptResp>('/friends/batch-accept', { ids })
}

// ---- 分组 ----

export function fetchGroups() {
  return api.get<GroupListResp>('/friend-groups')
}

export function createGroup(name: string) {
  return api.post<CreateGroupResp>('/friend-groups', { name })
}

export function renameGroup(oldName: string, newName: string) {
  return api.put<null>(`/friend-groups/${encodeURIComponent(oldName)}`, { newName })
}

export function deleteGroup(name: string) {
  return api.del<null>(`/friend-groups/${encodeURIComponent(name)}`)
}

export function moveFriends(uids: string[], groupName: string) {
  return api.put<MoveFriendsResp>('/friends/group', { uids, groupName })
}

// ---- 黑名单 ----

export function fetchBlocked() {
  return api.get<BlockedListResp>('/friends/blocks')
}

export function blockFriend(uid: string) {
  return api.post<null>(`/friends/${uid}/block`)
}

export function unblockFriend(uid: string) {
  return api.post<null>(`/friends/${uid}/unblock`)
}
