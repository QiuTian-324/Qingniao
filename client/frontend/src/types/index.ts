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

// ---- 聊天（P1/P2）----

export type ConversationType = 1 | 2
export type MessageType = 1 | 2 | 3 | 4 | 5 | 6
export type MessageStatus = 0 | 1 | 2

export interface ReplyPreview {
  id: number
  senderUid: string
  senderName: string
  msgType: MessageType
  preview: string
}

export interface ChatMessage {
  id: number
  conversationId: number
  senderUid: string
  senderName: string
  senderAvatar: string
  clientMsgId: string
  seq: number
  msgType: MessageType
  content: string
  extra: Record<string, unknown>
  replyTo: number | null
  replyPreview?: ReplyPreview | null
  status: MessageStatus
  createdAt: string
}

export interface Conversation {
  id: number
  type: ConversationType
  name: string
  avatar: string
  ownerUid: string
  peerUid: string
  memberCount: number
  unreadCount: number
  pinned: boolean
  mute: boolean
  draft: string
  lastReadSeq: number
  lastMessage: ChatMessage | null
  lastMsgAt: string | null
  createdAt: string
}

export interface ConversationListResp {
  total: number
  list: Conversation[]
}

export interface MessageListResp {
  total: number
  page: number
  pageSize: number
  list: ChatMessage[]
}

export interface SendMessagePayload {
  clientMsgId: string
  msgType: MessageType
  content: string
  extra?: Record<string, unknown>
  replyTo?: number | null
  atUids?: string[]
}

export interface FileItem {
  hash: string
  url: string
  thumbUrl: string
  size: number
  mime: string
  kind: 1 | 2 | 3
  width: number
  height: number
  duration: number
}

export interface FileCheckResp {
  hit: boolean
  file: FileItem | null
}

export interface ForwardResp {
  successCount: number
  failedIds: number[]
  messages: ChatMessage[]
}

export interface MemberItem {
  uid: string
  username: string
  nickname: string
  avatar: string
  role: 0 | 1 | 2
}

export interface MemberListResp {
  list: MemberItem[]
}

// ---- 朋友圈（P4）----

export type MomentVisibility = 0 | 1 | 2 | 3

export interface MomentUser {
  uid: string
  username: string
  nickname: string
  avatar: string
}

export interface MomentMedia {
  hash: string
  url: string
  thumbUrl: string
  width: number
  height: number
  size: number
  mime: string
}

export interface MomentCommentItem {
  id: number
  user: MomentUser
  content: string
  replyTo: number | null
  replyToUser?: MomentUser | null
  mine: boolean
  createdAt: string
}

export interface MomentItem {
  id: number
  author: MomentUser
  content: string
  media: MomentMedia[]
  visibility: MomentVisibility
  visibleUsers: string[]
  likeCount: number
  liked: boolean
  likeUsers: MomentUser[]
  commentCount: number
  comments: MomentCommentItem[]
  mine: boolean
  createdAt: string
}

export interface MomentListResp {
  total: number
  page: number
  pageSize: number
  list: MomentItem[]
}

export interface MomentLikeResp {
  momentId: number
  liked: boolean
  likeCount: number
  likeUsers: MomentUser[]
}

export interface CreateMomentPayload {
  content: string
  mediaHashes: string[]
  visibility: MomentVisibility
  visibleUsers: string[]
}

// ---------- AI 助手 ----------
export type AIModelCategory = 'chat' | 'image' | 'video' | '3d' | 'other'

export interface AIModelItem {
  id: string
  name: string
  label: string
  category: AIModelCategory
  vision: boolean
  thinking: boolean
  default: boolean
}

export interface AIModelListResp {
  defaultChatModel: string
  defaultImageModel: string
  models: AIModelItem[]
}

export interface AIConversationItem {
  id: number
  title: string
  model: string
  lastMessageAt: string
  createdAt: string
}

export interface AIConversationListResp {
  list: AIConversationItem[]
}

export interface AIImageItem {
  hash: string
  url: string
  thumbUrl?: string
  width?: number
  height?: number
}

export interface AIMessageItem {
  id: number
  conversationId: number
  role: 'user' | 'assistant'
  kind: 'text' | 'image'
  content: string
  reasoning?: string
  model: string
  images: AIImageItem[]
  status: string
  createdAt: string
}

export interface AIConversationDetail {
  conversation: AIConversationItem
  messages: AIMessageItem[]
}

export interface GenerateAIImageResp {
  conversationId: number
  title: string
  model: string
  userMessage: AIMessageItem
  assistantMessage: AIMessageItem
}

export interface AIChatPayload {
  conversationId?: number
  content?: string
  model?: string
  thinking?: boolean | null
  imageHashes?: string[]
  regenerate?: boolean
}

export interface AIChatEvent {
  type: 'conversation' | 'user_message' | 'reasoning' | 'content' | 'done' | 'error'
  conversationId?: number
  title?: string
  model?: string
  delta?: string
  message?: AIMessageItem
  usage?: { promptTokens: number; completionTokens: number }
  error?: string
}
