<template>
  <div class="moments">
    <header class="moments__header">
      <div class="moments__cover">
        <h1 class="moments__title">朋友圈</h1>
        <el-button class="moments__publish" type="primary" round @click="openComposer">
          <el-icon><EditPen /></el-icon>
          <span>发表动态</span>
        </el-button>
      </div>
    </header>

    <div class="moments__body im-scroll">
      <div class="moments__inner">
        <div v-if="loading && !list.length" class="moments__loading">加载中…</div>

        <EmptyState
          v-else-if="!list.length"
          title="朋友圈还没有内容"
          description="发布第一条动态，或等好友先开口"
        />

        <article v-for="m in list" :key="m.id" class="moment">
          <UserAvatar
            class="moment__avatar"
            :avatar="m.author.avatar"
            :name="m.author.nickname"
            :size="42"
          />
          <div class="moment__main">
            <div class="moment__head">
              <span class="moment__author">{{ m.author.nickname || m.author.username }}</span>
              <span v-if="m.mine" class="moment__self">我</span>
            </div>
            <p v-if="m.content" class="moment__content">{{ m.content }}</p>

            <div v-if="m.media.length" class="moment__media" :class="mediaClass(m.media.length)">
              <el-image
                v-for="(img, idx) in m.media"
                :key="img.hash"
                class="moment__image"
                :src="img.thumbUrl || img.url"
                :preview-src-list="m.media.map((x) => x.url)"
                :initial-index="idx"
                preview-teleported
                fit="cover"
              />
            </div>

            <div class="moment__meta">
              <span class="moment__time">{{ formatListTime(m.createdAt) }}</span>
              <span class="moment__vis">{{ visibilityText(m.visibility) }}</span>
              <span class="moment__actions">
                <button class="moment__action" :class="{ 'is-on': m.liked }" @click="toggleLike(m)">
                  {{ m.liked ? '取消赞' : '赞' }}
                </button>
                <button class="moment__action" @click="startComment(m)">评论</button>
                <button v-if="m.mine" class="moment__action is-danger" @click="removeMoment(m)">
                  删除
                </button>
              </span>
            </div>

            <div v-if="m.likeUsers.length" class="moment__likes">
              <el-icon class="moment__heart"><StarFilled /></el-icon>
              <span>{{ m.likeUsers.map((u) => u.nickname || u.username).join('、') }}</span>
            </div>

            <ul v-if="m.comments.length" class="moment__comments">
              <li v-for="c in m.comments" :key="c.id" class="moment__comment">
                <span class="moment__comment-name">{{ c.user.nickname || c.user.username }}</span>
                <template v-if="c.replyToUser">
                  <span class="moment__reply">回复</span>
                  <span class="moment__comment-name">
                    {{ c.replyToUser.nickname || c.replyToUser.username }}
                  </span>
                </template>
                <span class="moment__comment-text">：{{ c.content }}</span>
                <button class="moment__comment-btn" @click="replyToComment(m, c)">回复</button>
                <button
                  v-if="c.mine"
                  class="moment__comment-btn is-danger"
                  @click="removeComment(m, c)"
                >
                  删除
                </button>
              </li>
            </ul>

            <div v-if="commentTarget === m.id" class="moment__editor">
              <el-input
                v-model="commentText"
                :placeholder="replyTarget ? `回复 ${replyTarget.user.nickname}` : '说点什么…'"
                maxlength="500"
                show-word-limit
                resize="none"
                @keyup.enter="submitComment(m)"
              />
              <div class="moment__editor-actions">
                <el-button text size="small" @click="cancelComment">取消</el-button>
                <el-button type="primary" size="small" :loading="commenting" @click="submitComment(m)">
                  发送
                </el-button>
              </div>
            </div>
          </div>
        </article>

        <div v-if="list.length" class="moments__more">
          <el-button v-if="hasMore" text :loading="loading" @click="loadMore">加载更多</el-button>
          <span v-else class="moments__end">没有更多了</span>
        </div>
      </div>
    </div>

    <!-- 发布动态 -->
    <el-dialog v-model="composerVisible" title="发表动态" width="560px" :close-on-click-modal="false">
      <div class="composer">
        <el-input
          v-model="draftText"
          type="textarea"
          :rows="4"
          maxlength="2000"
          show-word-limit
          resize="none"
          placeholder="这一刻的想法…"
        />
        <div class="composer__media">
          <div v-for="(img, idx) in draftMedia" :key="img.hash" class="composer__thumb">
            <img :src="img.thumbUrl || img.url" :alt="img.hash" />
            <button class="composer__remove" @click="draftMedia.splice(idx, 1)">
              <el-icon><Close /></el-icon>
            </button>
          </div>
          <label v-if="draftMedia.length < 9" class="composer__add" :class="{ 'is-busy': uploading }">
            <el-icon><Plus /></el-icon>
            <input type="file" accept="image/*" multiple hidden @change="onPickImages" />
          </label>
        </div>
        <div class="composer__row">
          <span class="composer__label">谁可以看</span>
          <el-select v-model="draftVisibility" style="width: 160px">
            <el-option :value="0" label="公开（好友可见）" />
            <el-option :value="1" label="私密（仅自己）" />
            <el-option :value="2" label="部分可见" />
            <el-option :value="3" label="不给谁看" />
          </el-select>
          <el-button
            v-if="draftVisibility === 2 || draftVisibility === 3"
            text
            type="primary"
            @click="pickerVisible = true"
          >
            选择联系人（{{ draftVisibleUsers.length }}）
          </el-button>
        </div>
      </div>
      <template #footer>
        <el-button @click="composerVisible = false">取消</el-button>
        <el-button type="primary" :loading="publishing" @click="publish">发表</el-button>
      </template>
    </el-dialog>

    <!-- 可见范围联系人选择 -->
    <el-dialog v-model="pickerVisible" title="选择联系人" width="420px">
      <el-checkbox-group v-model="draftVisibleUsers" class="picker">
        <el-checkbox v-for="f in friendStore.friends" :key="f.uid" :value="f.uid" class="picker__item">
          <UserAvatar :avatar="f.avatar" :name="f.remark || f.nickname" :size="24" />
          <span class="picker__name">{{ f.remark || f.nickname }}</span>
        </el-checkbox>
      </el-checkbox-group>
      <EmptyState v-if="!friendStore.friends.length" title="还没有好友" description="先添加好友才能设置可见范围" />
      <template #footer>
        <el-button type="primary" @click="pickerVisible = false">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Close, EditPen, Plus, StarFilled } from '@element-plus/icons-vue'
import UserAvatar from '@/components/UserAvatar.vue'
import EmptyState from '@/components/EmptyState.vue'
import {
  commentMoment,
  createMoment,
  deleteMoment,
  deleteMomentComment,
  likeMoment,
  listMoments,
  unlikeMoment
} from '@/api/moment'
import { uploadFile } from '@/api/file'
import { useFriendStore } from '@/stores/friend'
import { formatListTime } from '@/utils/format'
import type {
  FileItem,
  MomentCommentItem,
  MomentItem,
  MomentVisibility,
  WsEventLike
} from '@/types'

const PAGE_SIZE = 20

const friendStore = useFriendStore()

const list = ref<MomentItem[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)

const composerVisible = ref(false)
const publishing = ref(false)
const uploading = ref(false)
const draftText = ref('')
const draftMedia = ref<FileItem[]>([])
const draftVisibility = ref<MomentVisibility>(0)
const draftVisibleUsers = ref<string[]>([])
const pickerVisible = ref(false)

const commentTarget = ref<number | null>(null)
const replyTarget = ref<MomentCommentItem | null>(null)
const commentText = ref('')
const commenting = ref(false)

const hasMore = computed(() => list.value.length < total.value)

const visibilityText = (v: MomentVisibility) => {
  switch (v) {
    case 1:
      return '私密'
    case 2:
      return '部分可见'
    case 3:
      return '不给谁看'
    default:
      return ''
  }
}

const mediaClass = (n: number) => (n === 1 ? 'is-one' : n <= 4 ? 'is-two' : 'is-three')

async function load(reset = false) {
  if (loading.value) return
  loading.value = true
  try {
    const target = reset ? 1 : page.value
    const resp = await listMoments({ page: target, pageSize: reset ? Math.max(PAGE_SIZE, list.value.length) : PAGE_SIZE })
    total.value = resp.total
    page.value = target
    list.value = reset ? resp.list : [...list.value, ...resp.list]
  } catch (err) {
    ElMessage.error((err as Error).message || '加载失败')
  } finally {
    loading.value = false
  }
}

async function loadMore() {
  page.value += 1
  await load()
}

function openComposer() {
  draftText.value = ''
  draftMedia.value = []
  draftVisibility.value = 0
  draftVisibleUsers.value = []
  composerVisible.value = true
}

async function onPickImages(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files || [])
  input.value = ''
  if (!files.length) return
  const rest = 9 - draftMedia.value.length
  uploading.value = true
  try {
    for (const file of files.slice(0, rest)) {
      if (!file.type.startsWith('image/')) continue
      const uploaded = await uploadFile(file, 'image')
      if (!draftMedia.value.some((m) => m.hash === uploaded.hash)) {
        draftMedia.value.push(uploaded)
      }
    }
  } catch (err) {
    ElMessage.error((err as Error).message || '图片上传失败')
  } finally {
    uploading.value = false
  }
}

async function publish() {
  const content = draftText.value.trim()
  if (!content && !draftMedia.value.length) {
    ElMessage.warning('写点内容或选张图片吧')
    return
  }
  if ((draftVisibility.value === 2 || draftVisibility.value === 3) && !draftVisibleUsers.value.length) {
    ElMessage.warning('请选择联系人')
    return
  }
  publishing.value = true
  try {
    const created = await createMoment({
      content,
      mediaHashes: draftMedia.value.map((m) => m.hash),
      visibility: draftVisibility.value,
      visibleUsers: draftVisibleUsers.value
    })
    list.value = [created, ...list.value]
    total.value += 1
    composerVisible.value = false
    ElMessage.success('已发表')
  } catch (err) {
    ElMessage.error((err as Error).message || '发表失败')
  } finally {
    publishing.value = false
  }
}

async function toggleLike(m: MomentItem) {
  try {
    const resp = m.liked ? await unlikeMoment(m.id) : await likeMoment(m.id)
    m.liked = resp.liked
    m.likeCount = resp.likeCount
    m.likeUsers = resp.likeUsers
  } catch (err) {
    ElMessage.error((err as Error).message || '操作失败')
  }
}

function startComment(m: MomentItem) {
  commentTarget.value = m.id
  replyTarget.value = null
  commentText.value = ''
}

function replyToComment(m: MomentItem, c: MomentCommentItem) {
  commentTarget.value = m.id
  replyTarget.value = c
  commentText.value = ''
}

function cancelComment() {
  commentTarget.value = null
  replyTarget.value = null
  commentText.value = ''
}

async function submitComment(m: MomentItem) {
  const content = commentText.value.trim()
  if (!content) return
  commenting.value = true
  try {
    const created = await commentMoment(m.id, content, replyTarget.value?.id ?? null)
    m.comments = [...m.comments, created]
    m.commentCount += 1
    cancelComment()
  } catch (err) {
    ElMessage.error((err as Error).message || '评论失败')
  } finally {
    commenting.value = false
  }
}

async function removeMoment(m: MomentItem) {
  try {
    await ElMessageBox.confirm('删除后不可恢复，确定删除这条动态吗？', '删除动态', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning'
    })
  } catch {
    return
  }
  try {
    await deleteMoment(m.id)
    list.value = list.value.filter((x) => x.id !== m.id)
    total.value = Math.max(0, total.value - 1)
  } catch (err) {
    ElMessage.error((err as Error).message || '删除失败')
  }
}

async function removeComment(m: MomentItem, c: MomentCommentItem) {
  try {
    await deleteMomentComment(m.id, c.id)
    m.comments = m.comments.filter((x) => x.id !== c.id)
    m.commentCount = Math.max(0, m.commentCount - 1)
  } catch (err) {
    ElMessage.error((err as Error).message || '删除失败')
  }
}

function onWs(event: Event) {
  const detail = (event as CustomEvent<WsEventLike>).detail
  if (!detail) return
  if (detail.type === 'moment.new' || detail.type === 'moment.like' || detail.type === 'moment.comment') {
    load(true).catch(() => undefined)
  }
}

onMounted(() => {
  load(true).catch(() => undefined)
  if (!friendStore.friends.length) {
    friendStore.loadFriends().catch(() => undefined)
  }
  window.addEventListener('im:ws', onWs)
})

onUnmounted(() => {
  window.removeEventListener('im:ws', onWs)
})
</script>

<style scoped lang="scss">
.moments {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: var(--im-bg-page);

  &__header {
    flex: 0 0 auto;
  }

  &__cover {
    position: relative;
    height: 132px;
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    padding: 0 32px 18px;
    background: linear-gradient(120deg, #3370ff 0%, #6aa1ff 55%, #9ec2ff 100%);
    color: #fff;
  }

  &__title {
    margin: 0;
    font-size: 20px;
    font-weight: 600;
    letter-spacing: 1px;
  }

  &__publish {
    background: rgba(255, 255, 255, 0.22);
    border-color: rgba(255, 255, 255, 0.5);
    color: #fff;

    &:hover {
      background: rgba(255, 255, 255, 0.32);
      border-color: #fff;
    }

    .el-icon {
      margin-right: 6px;
    }
  }

  &__body {
    flex: 1;
    min-height: 0;
  }

  &__inner {
    max-width: 720px;
    margin: 0 auto;
    padding: 20px 24px 48px;
  }

  &__loading {
    padding: 48px 0;
    text-align: center;
    color: var(--im-text-3);
  }

  &__more {
    display: flex;
    justify-content: center;
    padding: 12px 0 0;
  }

  &__end {
    color: var(--im-text-3);
    font-size: 12px;
  }
}

.moment {
  display: flex;
  gap: 12px;
  padding: 18px;
  margin-bottom: 12px;
  border-radius: var(--im-radius-lg);
  background: var(--im-bg-card);
  box-shadow: var(--im-shadow-card);

  &__avatar {
    flex: 0 0 auto;
  }

  &__main {
    flex: 1;
    min-width: 0;
  }

  &__head {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  &__author {
    font-weight: 600;
    color: var(--im-primary);
  }

  &__self {
    font-size: 11px;
    color: var(--im-text-3);
    border: 1px solid var(--im-border);
    border-radius: 4px;
    padding: 0 4px;
  }

  &__content {
    margin: 6px 0 0;
    white-space: pre-wrap;
    word-break: break-word;
    line-height: 1.65;
  }

  &__media {
    display: grid;
    gap: 6px;
    margin-top: 10px;

    &.is-one {
      grid-template-columns: minmax(0, 240px);
    }

    &.is-two {
      grid-template-columns: repeat(2, 132px);
    }

    &.is-three {
      grid-template-columns: repeat(3, 132px);
    }
  }

  &__image {
    width: 100%;
    aspect-ratio: 1;
    border-radius: var(--im-radius-sm);
    overflow: hidden;
    cursor: zoom-in;
    background: var(--im-bg-hover);
  }

  &__meta {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 10px;
    font-size: 12px;
    color: var(--im-text-3);
  }

  &__vis {
    color: var(--im-text-3);
  }

  &__actions {
    margin-left: auto;
    display: flex;
    gap: 4px;
  }

  &__action {
    border: none;
    background: transparent;
    color: var(--im-primary);
    font-size: 12px;
    cursor: pointer;
    padding: 2px 6px;
    border-radius: 4px;

    &:hover {
      background: var(--im-primary-light);
    }

    &.is-on {
      color: var(--im-primary-active);
      font-weight: 600;
    }

    &.is-danger {
      color: var(--im-danger);
    }
  }

  &__likes {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-top: 10px;
    padding: 8px 10px;
    border-radius: var(--im-radius-sm);
    background: var(--im-bg-hover);
    font-size: 12px;
    color: var(--im-text-2);
  }

  &__heart {
    color: var(--im-danger);
  }

  &__comments {
    list-style: none;
    margin: 8px 0 0;
    padding: 8px 10px;
    border-radius: var(--im-radius-sm);
    background: var(--im-bg-hover);
    font-size: 13px;
  }

  &__comment {
    line-height: 1.7;
    word-break: break-word;
  }

  &__comment-name {
    color: var(--im-primary);
  }

  &__reply {
    margin: 0 4px;
    color: var(--im-text-3);
  }

  &__comment-text {
    color: var(--im-text-1);
  }

  &__comment-btn {
    margin-left: 6px;
    border: none;
    background: transparent;
    color: var(--im-text-3);
    font-size: 12px;
    cursor: pointer;

    &:hover {
      color: var(--im-primary);
    }

    &.is-danger:hover {
      color: var(--im-danger);
    }
  }

  &__editor {
    margin-top: 10px;
  }

  &__editor-actions {
    display: flex;
    justify-content: flex-end;
    gap: 6px;
    margin-top: 6px;
  }
}

.composer {
  display: flex;
  flex-direction: column;
  gap: 12px;

  &__media {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  &__thumb {
    position: relative;
    width: 84px;
    height: 84px;
    border-radius: var(--im-radius-sm);
    overflow: hidden;

    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
  }

  &__remove {
    position: absolute;
    top: 2px;
    right: 2px;
    width: 20px;
    height: 20px;
    border: none;
    border-radius: 50%;
    background: rgba(0, 0, 0, 0.55);
    color: #fff;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 12px;
  }

  &__add {
    width: 84px;
    height: 84px;
    border: 1px dashed var(--im-border);
    border-radius: var(--im-radius-sm);
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--im-text-3);
    cursor: pointer;
    font-size: 20px;

    &:hover {
      border-color: var(--im-primary);
      color: var(--im-primary);
    }

    &.is-busy {
      opacity: 0.5;
      pointer-events: none;
    }
  }

  &__row {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  &__label {
    font-size: 13px;
    color: var(--im-text-2);
  }
}

.picker {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 320px;
  overflow-y: auto;

  &__item {
    height: auto;
    margin-right: 0;
    padding: 4px 0;
  }

  &__name {
    margin-left: 8px;
    vertical-align: middle;
  }
}
</style>
