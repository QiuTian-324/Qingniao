// 与后端 dto 一一对应的类型定义

export type Relation = 'none' | 'friend' | 'pending_sent' | 'pending_received' | 'self' | 'blocked'

export type RequestStatus = 0 | 1 | 2 | 3 | 4

export interface UserMe {
  uid: string
  username: string
  nickname: string
  avatar: string
  email: string
  phone: string
  gender: number
  signature: string
  region: string
  createdAt: string
  lastLoginAt: string | null
}

export interface UserBrief {
  uid: string
  username: string
  nickname: string
  avatar: string
  signature: string
}

export interface UserCard extends UserBrief {
  gender: number
  region: string
  relation: Relation
  remark?: string
  groupName?: string
}

export interface FriendItem {
  uid: string
  username: string
  nickname: string
  remark: string
  avatar: string
  signature: string
  groupName: string
  isStar: boolean
  online: boolean
  createdAt: string
}

export interface FriendGroup {
  name: string
  count: number
  sort: number
}

export interface FriendListResp {
  total: number
  groups: FriendGroup[]
  list: FriendItem[]
}

export interface GroupListResp {
  groups: FriendGroup[]
}

export interface CreateGroupResp {
  name: string
  count: number
  sort: number
}

export interface MoveFriendsResp {
  successCount: number
  failedUids: string[]
}

export interface BlockedItem {
  uid: string
  username: string
  nickname: string
  avatar: string
  blockedAt: string
}

export interface BlockedListResp {
  total: number
  list: BlockedItem[]
}

export interface FriendRequestItem {
  id: number
  direction: 'received' | 'sent'
  status: RequestStatus
  message: string
  remark: string
  createdAt: string
  user: UserBrief
}

export interface FriendRequestListResp {
  total: number
  page: number
  pageSize: number
  list: FriendRequestItem[]
}

export interface TokenPair {
  accessToken: string
  refreshToken: string
  expiresIn: number
}

export interface AuthResp extends TokenPair {
  user: UserMe
}

export interface CaptchaResp {
  captchaId: string
  image: string
  enabled: boolean
}

export interface SearchUsersResp {
  list: UserCard[]
}

export interface PageResult<T> {
  list: T[]
  total: number
  page: number
  pageSize: number
}

export interface BatchAcceptResp {
  successCount: number
  failedIds: number[]
  friends: FriendItem[]
}

export interface UnreadResp {
  pendingReceived: number
}

/** WebSocket 推送帧（页面侧只关心 type） */
export interface WsEventLike {
  type: string
  data: unknown
  ts: number
}
