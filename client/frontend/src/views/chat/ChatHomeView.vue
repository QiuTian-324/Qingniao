<template>
  <div class="page-split">
    <aside class="page-split__list">
      <header class="list-head">
        <h1>消息</h1>
        <div class="list-head__actions">
          <el-tooltip content="发起单聊" placement="bottom">
            <el-button circle :icon="Plus" size="small" @click="addVisible = true" />
          </el-tooltip>
          <el-tooltip content="创建群聊" placement="bottom">
            <el-button circle :icon="UserFilled" size="small" @click="openCreateGroup" />
          </el-tooltip>
        </div>
      </header>

      <div class="list-search">
        <el-input v-model="keyword" placeholder="搜索会话" :prefix-icon="Search" size="default" />
      </div>

      <div class="im-scroll list-body">
        <div
          v-for="conv in filteredConversations"
          :key="conv.id"
          class="conv-item"
          :class="{ 'conv-item--active': conv.id === chatStore.activeId }"
          @click="open(conv)"
        >
          <UserAvatar :avatar="conv.avatar" :name="conv.name" :size="42" />
          <div class="conv-item__body">
            <div class="conv-item__row">
              <span class="conv-item__name text-ellipsis">{{ conv.name }}</span>
              <span v-if="conv.pinned" class="conv-item__flag">置顶</span>
              <time class="conv-item__time">{{ formatTime(conv.lastMsgAt) }}</time>
            </div>
            <div class="conv-item__row">
              <span class="conv-item__preview text-ellipsis">{{ preview(conv.lastMessage) }}</span>
              <el-badge v-if="conv.unreadCount" :value="conv.unreadCount" :max="99" type="danger" />
              <el-icon v-else-if="conv.mute" class="conv-item__mute"><Bell /></el-icon>
            </div>
          </div>
        </div>

        <EmptyState
          v-if="!filteredConversations.length"
          title="还没有会话"
          description="添加同事后即可开始聊天，会话会出现在这里"
        >
          <el-button type="primary" plain @click="addVisible = true">添加好友</el-button>
        </EmptyState>
      </div>
    </aside>

    <section v-if="!chatStore.activeConversation" class="chat-welcome">
      <div class="chat-welcome__logo">青</div>
      <h2>青鸟 · 消息</h2>
      <p>选择左侧会话开始聊天，或从通讯录发起单聊、创建群聊</p>
      <div class="chat-welcome__actions">
        <el-button type="primary" @click="addVisible = true">发起单聊</el-button>
        <el-button @click="openCreateGroup">创建群聊</el-button>
      </div>
    </section>

    <section v-else class="chat-panel">
      <header class="chat-head">
        <div class="chat-head__info">
          <strong>{{ chatStore.activeConversation.name }}</strong>
          <span v-if="chatStore.activeConversation.type === 2">
            {{ chatStore.activeConversation.memberCount }} 人
          </span>
        </div>
        <el-dropdown trigger="click" @command="onCommand">
          <el-button :icon="MoreFilled" circle size="small" />
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="pin">
                {{ chatStore.activeConversation.pinned ? '取消置顶' : '置顶会话' }}
              </el-dropdown-item>
              <el-dropdown-item command="mute">
                {{ chatStore.activeConversation.mute ? '关闭免打扰' : '消息免打扰' }}
              </el-dropdown-item>
              <el-dropdown-item command="search">搜索聊天记录</el-dropdown-item>
              <el-dropdown-item v-if="chatStore.activeConversation.type === 2" command="group">
                群聊管理
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </header>

      <div ref="listRef" class="im-scroll message-list" @scroll="onScroll">
        <div v-if="chatStore.activeMessages.length >= 50" class="message-list__more">
          <el-button link :loading="chatStore.loading" @click="loadOlder">加载更早的消息</el-button>
        </div>

        <div
          v-for="m in chatStore.activeMessages"
          :key="m.clientMsgId"
          class="msg-row"
          :class="{ 'msg-row--mine': m.senderUid === meUid }"
        >
          <UserAvatar :avatar="m.senderAvatar" :name="m.senderName" :size="34" />
          <div class="msg-row__body">
            <div class="msg-row__meta">
              <span>{{ m.senderName }}</span>
              <time>{{ formatTime(m.createdAt) }}</time>
            </div>
            <div class="bubble" :class="{ 'bubble--mine': m.senderUid === meUid }">
              <div v-if="m.replyPreview" class="bubble__quote">
                <span class="bubble__quote-name">{{ m.replyPreview.senderName }}</span>
                <span class="bubble__quote-text">{{ m.replyPreview.preview }}</span>
              </div>
              <template v-if="m.status === 0">消息已撤回</template>
              <template v-else-if="m.msgType === 1">{{ m.content }}</template>
              <template v-else-if="m.msgType === 2">
                <img class="bubble__image" :src="imageUrl(m)" @click="previewImage(m)" />
              </template>
              <template v-else-if="m.msgType === 3">
                <a class="bubble__file" :href="fileUrl(m)" target="_blank">
                  <el-icon><Document /></el-icon>
                  <span>{{ String(m.extra?.fileName || '文件') }}</span>
                  <small>{{ formatSize(Number(m.extra?.size || m.content.length)) }}</small>
                </a>
              </template>
              <template v-else-if="m.msgType === 4">
                <div class="bubble__voice">
                  <audio controls :src="fileUrl(m)" />
                  <span>{{ Number(m.extra?.duration || 0) }}″</span>
                </div>
              </template>
              <template v-else>{{ m.content }}</template>
            </div>
            <div class="msg-row__actions">
              <el-button v-if="m.status !== 0" link size="small" @click="startReply(m)">引用</el-button>
              <template v-if="m.senderUid === meUid && m.status !== 0">
                <el-button v-if="canRecall(m)" link size="small" @click="recall(m)">撤回</el-button>
                <el-button link size="small" @click="deleteOne(m)">删除</el-button>
                <el-button link size="small" @click="openForward(m)">转发</el-button>
              </template>
            </div>
          </div>
        </div>
      </div>

      <footer class="composer">
        <div class="composer__tools">
          <el-tooltip content="发送图片" placement="top">
            <el-button :icon="Picture" circle size="small" @click="imageInput?.click()" />
          </el-tooltip>
          <el-tooltip content="发送文件" placement="top">
            <el-button :icon="Paperclip" circle size="small" @click="fileInput?.click()" />
          </el-tooltip>
          <el-tooltip :content="recording ? '停止录音并发送' : '录一段语音'" placement="top">
            <el-button
              :icon="Microphone"
              circle
              size="small"
              :type="recording ? 'danger' : 'default'"
              @click="toggleRecord"
            />
          </el-tooltip>
          <span v-if="recording" class="composer__recording">正在录音… {{ recordSeconds }}s</span>
          <el-tooltip content="表情" placement="top">
            <el-button circle size="small" @click="toggleEmoji">😊</el-button>
          </el-tooltip>
          <el-tooltip v-if="isGroup" content="提及成员" placement="top">
            <el-button circle size="small" @click="toggleMention">@</el-button>
          </el-tooltip>
        </div>
        <div v-if="replyTarget" class="composer__quote">
          <div class="composer__quote-body">
            <strong>{{ replyTarget.senderName }}</strong>
            <span>{{ preview(replyTarget) }}</span>
          </div>
          <el-button link size="small" @click="cancelReply">取消</el-button>
        </div>
        <div v-if="emojiVisible" class="composer__emoji">
          <button v-for="e in EMOJIS" :key="e" type="button" @click="appendEmoji(e)">{{ e }}</button>
        </div>
        <div v-if="mentionVisible" class="composer__mention">
          <div
            v-for="mem in mentionCandidates"
            :key="mem.uid"
            class="composer__mention-item"
            @click="insertMention(mem)"
          >
            {{ mem.nickname || mem.username }}
          </div>
          <div v-if="!mentionCandidates.length" class="composer__mention-empty">没有可提及的成员</div>
        </div>
        <el-input
          v-model="draft"
          type="textarea"
          :rows="3"
          resize="none"
          placeholder="输入消息，Enter 发送，Shift+Enter 换行"
          @keydown="onKeydown"
          @input="onDraftInput"
        />
        <div class="composer__footer">
          <span class="composer__hint">Enter 发送 · Shift+Enter 换行</span>
          <el-button type="primary" :loading="chatStore.sending" @click="send">发送</el-button>
        </div>
        <input ref="fileInput" type="file" hidden @change="onFileChange" />
        <input ref="imageInput" type="file" accept="image/*" hidden @change="onImageChange" />
      </footer>
    </section>

    <AddFriendDialog v-model="addVisible" @picked="onFriendPicked" />

    <!-- 创建群聊 -->
    <el-dialog v-model="createGroupVisible" title="创建群聊" width="420px">
      <el-form label-position="top">
        <el-form-item label="群名称">
          <el-input v-model="newGroupName" maxlength="64" placeholder="给群聊起个名字" />
        </el-form-item>
        <el-form-item label="选择成员（至少 1 人）">
          <el-select v-model="newGroupMembers" multiple filterable placeholder="搜索并选择好友" style="width: 100%">
            <el-option
              v-for="f in friendStore.friends"
              :key="f.uid"
              :label="f.remark || f.nickname"
              :value="f.uid"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createGroupVisible = false">取消</el-button>
        <el-button type="primary" :loading="creatingGroup" @click="submitGroup">创建</el-button>
      </template>
    </el-dialog>

    <!-- 群聊管理 -->
    <el-dialog v-model="groupVisible" title="群聊管理" width="520px">
      <div v-if="isGroupOwner || isGroupAdmin" class="group-edit">
        <el-input v-model="groupNameDraft" maxlength="64" placeholder="群名称" />
        <el-button size="small" type="primary" @click="saveGroupName">保存</el-button>
      </div>
      <el-divider content-position="left">成员（{{ members.length }}）</el-divider>
      <div v-for="m in members" :key="m.uid" class="member-row">
        <UserAvatar :avatar="m.avatar" :name="m.nickname || m.username" :size="30" />
        <span class="member-row__name text-ellipsis">{{ m.nickname || m.username }}</span>
        <el-tag v-if="m.role === 1" size="small" type="warning">群主</el-tag>
        <el-tag v-else-if="m.role === 2" size="small">管理员</el-tag>
        <template v-if="isGroupOwner && m.uid !== meUid">
          <el-button link size="small" @click="setRole(m, m.role === 2 ? 0 : 2)">
            {{ m.role === 2 ? '撤销管理' : '设管理员' }}
          </el-button>
          <el-button link size="small" @click="setRole(m, 1)">转让群主</el-button>
        </template>
        <el-button
          v-if="m.uid !== meUid && (isGroupOwner || (isGroupAdmin && m.role === 0))"
          link
          size="small"
          type="danger"
          @click="removeMember(m)"
        >
          移除
        </el-button>
        <el-button v-else-if="m.uid === meUid" link size="small" type="danger" @click="leaveGroup">退出群聊</el-button>
      </div>
      <div class="group-invite">
        <el-input v-model="inviteUid" placeholder="输入好友 UID 邀请入群" />
        <el-button @click="invite">邀请</el-button>
      </div>
    </el-dialog>

    <!-- 搜索聊天记录 -->
    <el-dialog v-model="searchVisible" title="搜索聊天记录" width="560px">
      <el-input v-model="searchKeyword" placeholder="输入关键词" @keyup.enter="doSearch">
        <template #append><el-button @click="doSearch">搜索</el-button></template>
      </el-input>
      <div class="search-results">
        <div v-for="m in searchResults" :key="m.id" class="search-result">
          <span>{{ m.senderName }} · {{ formatTime(m.createdAt) }}</span>
          <p>{{ m.content }}</p>
        </div>
        <el-empty v-if="searched && !searchResults.length" description="没有找到相关消息" />
      </div>
    </el-dialog>

    <!-- 转发 -->
    <el-dialog v-model="forwardVisible" title="转发消息" width="420px">
      <el-checkbox-group v-model="forwardTargets" class="forward-list">
        <el-checkbox v-for="c in chatStore.conversations" :key="c.id" :value="c.id">
          {{ c.name }}
        </el-checkbox>
      </el-checkbox-group>
      <template #footer>
        <el-button @click="forwardVisible = false">取消</el-button>
        <el-button type="primary" :disabled="!forwardTargets.length" @click="submitForward">转发</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Bell,
  Document,
  Microphone,
  MoreFilled,
  Paperclip,
  Picture,
  Plus,
  Search,
  UserFilled
} from '@element-plus/icons-vue'
import EmptyState from '@/components/EmptyState.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import AddFriendDialog from '@/components/AddFriendDialog.vue'
import { useChatStore } from '@/stores/chat'
import { useFriendStore } from '@/stores/friend'
import { useUserStore } from '@/stores/user'
import * as chatApi from '@/api/chat'
import { formatListTime } from '@/utils/format'
import type { ChatMessage, Conversation, MemberItem } from '@/types'

const chatStore = useChatStore()
const friendStore = useFriendStore()
const userStore = useUserStore()

const meUid = computed(() => userStore.profile?.uid || '')
const keyword = ref('')
const addVisible = ref(false)
const draft = ref('')
const listRef = ref<HTMLElement | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)
const imageInput = ref<HTMLInputElement | null>(null)

const filteredConversations = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return chatStore.conversations
  return chatStore.conversations.filter((c) =>
    c.name.toLowerCase().includes(kw) || (c.lastMessage?.content || '').toLowerCase().includes(kw)
  )
})

const createGroupVisible = ref(false)
const newGroupName = ref('')
const newGroupMembers = ref<string[]>([])
const creatingGroup = ref(false)

const groupVisible = ref(false)
const members = ref<MemberItem[]>([])
const groupNameDraft = ref('')
const inviteUid = ref('')
const isGroupOwner = computed(() => chatStore.activeConversation?.ownerUid === meUid.value)
const isGroupAdmin = computed(() =>
  members.value.some((m) => m.uid === meUid.value && m.role === 2)
)

const searchVisible = ref(false)
const searchKeyword = ref('')
const searchResults = ref<ChatMessage[]>([])
const searched = ref(false)

const forwardVisible = ref(false)
const forwardTargets = ref<number[]>([])
let forwardMessageId = 0

// ---- 引用回复 / 表情 / @提及 ----
const EMOJIS = [
  '😀', '😁', '😂', '🤣', '😊', '😍', '😘', '😎', '🤔', '😴', '😭', '😡',
  '👍', '👎', '👏', '🙏', '💪', '🤝', '🎉', '❤️', '🔥', '✅', '❌', '👌'
]
const replyTarget = ref<ChatMessage | null>(null)
const emojiVisible = ref(false)
const mentionVisible = ref(false)
const mentionKeyword = ref('')
const atUids = ref<string[]>([])

const isGroup = computed(() => chatStore.activeConversation?.type === 2)
const mentionCandidates = computed(() => {
  if (!isGroup.value) return []
  const kw = mentionKeyword.value.trim().toLowerCase()
  return members.value
    .filter((m) => m.uid !== meUid.value)
    .filter((m) => !kw || (m.nickname || m.username).toLowerCase().includes(kw))
})

const recording = ref(false)
const recordSeconds = ref(0)
let recorder: MediaRecorder | null = null
let recordTimer: number | null = null
let recordStartedAt = 0

function formatTime(value: string | null | undefined) {
  return formatListTime(value ?? null)
}

function formatSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

function preview(msg: ChatMessage | null) {
  if (!msg) return '暂无消息'
  if (msg.status === 0) return '消息已撤回'
  switch (msg.msgType) {
    case 1: return msg.content
    case 2: return '[图片]'
    case 3: return `[文件] ${String(msg.extra?.fileName || '')}`
    case 4: return '[语音消息]'
    case 5: return msg.content
    default: return msg.content
  }
}

function canRecall(msg: ChatMessage) {
  return Date.now() - new Date(msg.createdAt).getTime() < 2 * 60 * 1000
}

function fileUrl(msg: ChatMessage) {
  return `/api/v1/files/${msg.content}`
}

function imageUrl(msg: ChatMessage) {
  return String(msg.extra?.thumbUrl || `/api/v1/files/${msg.content}/thumb`)
}

function previewImage(msg: ChatMessage) {
  window.open(`/api/v1/files/${msg.content}`, '_blank')
}

async function open(conv: Conversation) {
  await chatStore.openConversation(conv.id)
  await nextTick()
  scrollToBottom()
}

function scrollToBottom() {
  const el = listRef.value
  if (el) el.scrollTop = el.scrollHeight
}

async function loadOlder() {
  const el = listRef.value
  const before = el?.scrollHeight ?? 0
  await chatStore.loadMessages(chatStore.activeId!, 'older')
  await nextTick()
  if (el) el.scrollTop = el.scrollHeight - before
}

function onScroll() {
  const el = listRef.value
  if (el && el.scrollTop < 40 && !chatStore.loading && chatStore.activeMessages.length >= 50) {
    loadOlder()
  }
}

async function send() {
  const text = draft.value.trim()
  if (!text) return
  const replyTo = replyTarget.value?.id
  const ats = [...atUids.value]
  draft.value = ''
  replyTarget.value = null
  atUids.value = []
  emojiVisible.value = false
  mentionVisible.value = false
  try {
    await chatStore.sendText(text, ats, replyTo)
    await nextTick()
    scrollToBottom()
  } catch (e) {
    draft.value = text
    if (replyTo) replyTarget.value = chatStore.activeMessages.find((m) => m.id === replyTo) || null
    atUids.value = ats
    ElMessage.error((e as Error).message)
  }
}

function startReply(msg: ChatMessage) {
  replyTarget.value = msg
  emojiVisible.value = false
  mentionVisible.value = false
}

function cancelReply() {
  replyTarget.value = null
}

function toggleEmoji() {
  emojiVisible.value = !emojiVisible.value
  mentionVisible.value = false
}

function appendEmoji(emoji: string) {
  draft.value += emoji
}

async function toggleMention() {
  mentionVisible.value = !mentionVisible.value
  emojiVisible.value = false
  mentionKeyword.value = ''
  if (mentionVisible.value && !members.value.length) await ensureMembers()
}

function insertMention(member: MemberItem) {
  const label = member.nickname || member.username
  const idx = draft.value.lastIndexOf('@')
  const head = idx >= 0 ? draft.value.slice(0, idx) : draft.value
  draft.value = `${head}@${label} `
  if (!atUids.value.includes(member.uid)) atUids.value.push(member.uid)
  mentionVisible.value = false
  mentionKeyword.value = ''
}

function onDraftInput() {
  if (!isGroup.value) return
  if (draft.value.endsWith('@')) {
    mentionVisible.value = true
    mentionKeyword.value = ''
    void ensureMembers()
  }
}

async function ensureMembers() {
  const conv = chatStore.activeConversation
  if (!conv || conv.type !== 2) {
    members.value = []
    return
  }
  try {
    members.value = (await chatApi.listMembers(conv.id)).list
  } catch {
    // 成员加载失败不阻塞聊天
  }
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    send()
  }
}

async function onFileChange(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  try {
    await chatStore.sendFile(file, 'file')
    await nextTick()
    scrollToBottom()
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

async function onImageChange(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  try {
    await chatStore.sendFile(file, 'image')
    await nextTick()
    scrollToBottom()
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

async function toggleRecord() {
  if (recording.value) {
    recorder?.stop()
    return
  }
  if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
    ElMessage.error('当前环境不支持录音')
    return
  }
  try {
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    const mime = MediaRecorder.isTypeSupported('audio/webm;codecs=opus')
      ? 'audio/webm;codecs=opus'
      : 'audio/webm'
    recorder = new MediaRecorder(stream, { mimeType: mime })
    const chunks: Blob[] = []
    recorder.ondataavailable = (e) => { if (e.data.size) chunks.push(e.data) }
    recorder.onstop = async () => {
      stream.getTracks().forEach((t) => t.stop())
      if (recordTimer !== null) window.clearInterval(recordTimer)
      recording.value = false
      const duration = Math.max(1, Math.round((Date.now() - recordStartedAt) / 1000))
      if (!chunks.length) return
      const blob = new Blob(chunks, { type: 'audio/webm' })
      const file = new File([blob], `voice-${Date.now()}.webm`, { type: 'audio/webm' })
      try {
        await chatStore.sendFile(file, 'voice', duration)
        await nextTick()
        scrollToBottom()
      } catch (err) {
        ElMessage.error((err as Error).message)
      }
    }
    recordStartedAt = Date.now()
    recordSeconds.value = 0
    recorder.start()
    recording.value = true
    recordTimer = window.setInterval(() => {
      recordSeconds.value = Math.round((Date.now() - recordStartedAt) / 1000)
    }, 1000)
  } catch {
    ElMessage.error('无法访问麦克风，请检查权限')
  }
}

async function recall(msg: ChatMessage) {
  try {
    await chatStore.recall(msg.id)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function deleteOne(msg: ChatMessage) {
  try {
    await chatStore.deleteMsg(msg.id)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function openForward(msg: ChatMessage) {
  forwardMessageId = msg.id
  forwardTargets.value = chatStore.conversations
    .filter((c) => c.id !== chatStore.activeId)
    .map((c) => c.id)
  forwardVisible.value = true
}

async function submitForward() {
  try {
    const res = await chatApi.forwardMessage(forwardMessageId, forwardTargets.value)
    ElMessage.success(`已转发到 ${res.successCount} 个会话`)
    forwardVisible.value = false
    await chatStore.loadConversations()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function onCommand(command: string) {
  const id = chatStore.activeId
  if (!id) return
  if (command === 'pin') await chatStore.setPinned(id, !chatStore.activeConversation?.pinned)
  if (command === 'mute') await chatStore.setMute(id, !chatStore.activeConversation?.mute)
  if (command === 'search') {
    searchKeyword.value = ''
    searchResults.value = []
    searched.value = false
    searchVisible.value = true
  }
  if (command === 'group') await openGroupDialog()
}

function openCreateGroup() {
  newGroupName.value = ''
  newGroupMembers.value = []
  createGroupVisible.value = true
}

async function submitGroup() {
  if (!newGroupName.value.trim() || !newGroupMembers.value.length) {
    ElMessage.warning('请填写群名并选择至少一位成员')
    return
  }
  creatingGroup.value = true
  try {
    await chatStore.createGroup(newGroupName.value.trim(), newGroupMembers.value)
    createGroupVisible.value = false
    ElMessage.success('群聊已创建')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    creatingGroup.value = false
  }
}

async function openGroupDialog() {
  if (!chatStore.activeId) return
  try {
    const data = await chatApi.listMembers(chatStore.activeId)
    members.value = data.list
    groupNameDraft.value = chatStore.activeConversation?.name || ''
    groupVisible.value = true
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function saveGroupName() {
  if (!chatStore.activeId || !groupNameDraft.value.trim()) return
  try {
    await chatStore.renameGroup(chatStore.activeId, groupNameDraft.value.trim())
    ElMessage.success('群名已更新')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function invite() {
  if (!chatStore.activeId || !inviteUid.value.trim()) return
  try {
    await chatStore.invite(chatStore.activeId, [inviteUid.value.trim()])
    members.value = (await chatApi.listMembers(chatStore.activeId)).list
    inviteUid.value = ''
    ElMessage.success('已邀请成员')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function setRole(m: MemberItem, role: 0 | 1 | 2) {
  if (!chatStore.activeId) return
  try {
    await chatApi.updateMemberRole(chatStore.activeId, m.uid, role)
    members.value = (await chatApi.listMembers(chatStore.activeId)).list
    await chatStore.loadConversations()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeMember(m: MemberItem) {
  if (!chatStore.activeId) return
  try {
    await chatApi.removeMember(chatStore.activeId, m.uid)
    members.value = (await chatApi.listMembers(chatStore.activeId)).list
    await chatStore.loadConversations()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function leaveGroup() {
  if (!chatStore.activeId) return
  try {
    await ElMessageBox.confirm('退出后需要重新邀请才能加入，确定退出吗？', '退出群聊', { type: 'warning' })
    await chatApi.removeMember(chatStore.activeId, meUid.value)
    groupVisible.value = false
    chatStore.activeId = null
    await chatStore.loadConversations()
  } catch {
    // 用户取消
  }
}

async function doSearch() {
  if (!chatStore.activeId || !searchKeyword.value.trim()) return
  try {
    const res = await chatApi.searchMessages({
      conversationId: chatStore.activeId,
      keyword: searchKeyword.value.trim(),
      pageSize: 100
    })
    searchResults.value = res.list
    searched.value = true
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function onFriendPicked(uid: string) {
  addVisible.value = false
  chatStore.openDirect(uid)
}

watch(
  () => chatStore.activeConversation?.id,
  () => {
    replyTarget.value = null
    emojiVisible.value = false
    mentionVisible.value = false
    mentionKeyword.value = ''
    atUids.value = []
    void ensureMembers()
  }
)

watch(
  () => chatStore.activeMessages.length,
  async () => {
    await nextTick()
    scrollToBottom()
  }
)

onMounted(async () => {
  await chatStore.loadConversations().catch(() => undefined)
})

onUnmounted(() => {
  if (recordTimer !== null) window.clearInterval(recordTimer)
  recorder?.stop()
})
</script>

<style scoped lang="scss">
.list-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 16px;

  &__actions {
    display: flex;
    gap: 8px;
  }
}

.conv-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  border-radius: var(--im-radius-md);
  cursor: pointer;

  &:hover { background: var(--im-bg-hover); }
  &--active { background: var(--im-bg-active, var(--im-bg-hover)); }

  &__body { flex: 1; min-width: 0; }
  &__row { display: flex; align-items: center; gap: 6px; min-height: 20px; }
  &__name { flex: 1; font-size: 14px; font-weight: 500; }
  &__time { font-size: 11px; color: var(--im-text-3); flex: 0 0 auto; }
  &__flag { font-size: 10px; color: var(--im-primary); border: 1px solid currentColor; border-radius: 4px; padding: 0 3px; }
  &__preview { flex: 1; font-size: 12px; color: var(--im-text-3); }
  &__mute { color: var(--im-text-3); font-size: 12px; }
}

.chat-welcome {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  color: var(--im-text-2);

  &__logo {
    width: 64px; height: 64px; border-radius: 18px;
    background: linear-gradient(140deg, #3370ff, #4e83fd);
    color: #fff; display: flex; align-items: center; justify-content: center;
    font-size: 26px; font-weight: 700;
  }
  h2 { margin: 8px 0 0; color: var(--im-text-1); }
  p { margin: 0; font-size: 13px; color: var(--im-text-3); }
  &__actions { display: flex; gap: 12px; margin-top: 16px; }
}

.chat-panel { flex: 1; min-width: 0; display: flex; flex-direction: column; }

.chat-head {
  height: 56px; flex: 0 0 56px;
  display: flex; align-items: center; justify-content: space-between;
  padding: 0 20px; border-bottom: 1px solid var(--im-border);

  &__info { display: flex; align-items: baseline; gap: 10px; }
  span { font-size: 12px; color: var(--im-text-3); }
}

.message-list { flex: 1; padding: 16px 20px; overflow-y: auto; }

.message-list__more { text-align: center; margin-bottom: 12px; }

.msg-row {
  display: flex; gap: 10px; margin-bottom: 18px; align-items: flex-start;
  &--mine { flex-direction: row-reverse; }

  &__body { max-width: min(70%, 680px); min-width: 0; }
  &__meta { display: flex; gap: 8px; align-items: center; font-size: 11px; color: var(--im-text-3); margin-bottom: 4px; }
  &--mine &__meta { flex-direction: row-reverse; }
  &__actions { text-align: right; margin-top: 2px; }
  &--mine &__actions { text-align: right; }
  &:not(&--mine) &__actions { text-align: left; }
}

.bubble {
  display: inline-block;
  padding: 9px 12px;
  border-radius: 10px;
  background: var(--im-bg-hover);
  line-height: 1.6;
  font-size: 14px;
  word-break: break-word;

  &--mine { background: var(--im-primary); color: #fff; }

  &__quote {
    display: flex;
    flex-direction: column;
    gap: 1px;
    max-width: 340px;
    padding: 5px 8px;
    margin-bottom: 6px;
    border-left: 3px solid var(--im-primary);
    border-radius: 4px;
    background: rgba(0, 0, 0, 0.06);
    font-size: 12px;
    line-height: 1.4;
  }
  &--mine &__quote {
    border-left-color: rgba(255, 255, 255, 0.75);
    background: rgba(255, 255, 255, 0.16);
  }
  &__quote-name { font-weight: 600; opacity: 0.9; }
  &__quote-text {
    opacity: 0.82;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  &__image { max-width: 240px; max-height: 200px; border-radius: 6px; cursor: zoom-in; display: block; }
  &__file { display: flex; align-items: center; gap: 8px; color: inherit; text-decoration: none; }
  &__voice { display: flex; align-items: center; gap: 8px; audio { max-width: 240px; } }
}

.composer {
  border-top: 1px solid var(--im-border);
  padding: 10px 16px 12px;

  &__tools { display: flex; align-items: center; gap: 8px; margin-bottom: 8px; }
  &__recording { font-size: 12px; color: #f56c6c; }
  &__footer { display: flex; justify-content: space-between; align-items: center; margin-top: 8px; }
  &__hint { font-size: 11px; color: var(--im-text-3); }

  &__quote {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 10px;
    margin-bottom: 8px;
    border-left: 3px solid var(--im-primary);
    border-radius: 6px;
    background: var(--im-bg-hover);
    font-size: 12px;
  }
  &__quote-body {
    flex: 1;
    min-width: 0;
    display: flex;
    gap: 6px;

    strong { flex: 0 0 auto; }
    span {
      color: var(--im-text-3);
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  &__emoji {
    display: grid;
    grid-template-columns: repeat(12, 1fr);
    gap: 2px;
    padding: 8px;
    margin-bottom: 8px;
    border: 1px solid var(--im-border);
    border-radius: 8px;

    button {
      border: none;
      background: transparent;
      font-size: 18px;
      line-height: 1.7;
      cursor: pointer;
      border-radius: 4px;

      &:hover { background: var(--im-bg-hover); }
    }
  }

  &__mention {
    max-height: 180px;
    overflow-y: auto;
    margin-bottom: 8px;
    border: 1px solid var(--im-border);
    border-radius: 8px;
  }
  &__mention-item {
    padding: 6px 10px;
    font-size: 13px;
    cursor: pointer;

    &:hover { background: var(--im-bg-hover); }
  }
  &__mention-empty { padding: 8px 10px; font-size: 12px; color: var(--im-text-3); }
}

.group-edit { display: flex; gap: 8px; }
.member-row { display: flex; align-items: center; gap: 8px; padding: 6px 0; }
.member-row__name { flex: 1; }
.group-invite { display: flex; gap: 8px; margin-top: 14px; }

.search-results { max-height: 360px; overflow-y: auto; margin-top: 12px; }
.search-result { padding: 8px 0; border-bottom: 1px solid var(--im-border); span { font-size: 11px; color: var(--im-text-3); } p { margin: 4px 0 0; } }
.forward-list { display: flex; flex-direction: column; gap: 8px; max-height: 300px; overflow-y: auto; }
</style>
