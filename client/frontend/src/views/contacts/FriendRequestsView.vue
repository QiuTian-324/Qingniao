<template>
  <div class="requests-page">
    <header class="requests-page__head">
      <div>
        <h1>新的朋友</h1>
        <p>处理好友申请，通过后即可开始聊天</p>
      </div>
      <div class="requests-page__actions">
        <el-button :icon="Refresh" circle :loading="friendStore.requestLoading" @click="reload" />
        <el-button
          v-if="tab === 'received' && pendingIds.length > 1"
          type="primary"
          plain
          :loading="batchLoading"
          @click="acceptAll"
        >
          全部同意（{{ pendingIds.length }}）
        </el-button>
      </div>
    </header>

    <div class="requests-page__toolbar">
      <el-tabs v-model="tab" class="requests-page__tabs" @tab-change="onTabChange">
        <el-tab-pane :label="receivedLabel" name="received" />
        <el-tab-pane :label="sentLabel" name="sent" />
      </el-tabs>
      <el-select
        v-model="statusFilter"
        class="requests-page__filter"
        size="default"
        @change="onFilterChange"
      >
        <el-option label="全部" value="" />
        <el-option label="待处理" :value="0" />
        <el-option label="已同意" :value="1" />
        <el-option label="已拒绝" :value="2" />
        <el-option label="已撤销" :value="3" />
        <el-option label="已过期" :value="4" />
      </el-select>
    </div>

    <div class="im-scroll requests-page__list">
      <template v-if="list.length">
        <article v-for="item in list" :key="item.id" class="req-item">
          <UserAvatar
            :avatar="item.user.avatar"
            :name="item.user.nickname"
            :size="44"
            :online="false"
          />

          <div class="req-item__main">
            <div class="req-item__top">
              <span class="req-item__name">{{ item.user.nickname }}</span>
              <span class="req-item__account">@{{ item.user.username }}</span>
              <span class="req-item__time">{{ formatListTime(item.createdAt) }}</span>
            </div>
            <p class="req-item__msg">
              {{ item.message || (tab === 'received' ? '请求添加你为好友' : '你发起了好友申请') }}
            </p>
            <p v-if="item.remark" class="req-item__remark">备注建议：{{ item.remark }}</p>
          </div>

          <div class="req-item__actions">
            <template v-if="tab === 'received'">
              <template v-if="item.status === 0">
                <el-button
                  type="primary"
                  size="small"
                  :loading="acting.has(item.id)"
                  @click="accept(item)"
                >
                  同意
                </el-button>
                <el-button size="small" text @click="reject(item)">拒绝</el-button>
              </template>
              <el-tag v-else-if="item.status === 1" type="success" size="small" effect="light">
                已添加
              </el-tag>
              <el-tag v-else-if="item.status === 2" type="info" size="small" effect="light">
                已拒绝
              </el-tag>
              <el-tag v-else-if="item.status === 4" type="warning" size="small" effect="light">
                已过期
              </el-tag>
              <el-tag v-else size="small" effect="light" type="info">已失效</el-tag>
            </template>

            <template v-else>
              <el-button
                v-if="item.status === 0"
                size="small"
                text
                :loading="acting.has(item.id)"
                @click="cancel(item)"
              >
                撤销
              </el-button>
              <el-tag v-else-if="item.status === 1" type="success" size="small" effect="light">
                对方已通过
              </el-tag>
              <el-tag v-else-if="item.status === 2" type="info" size="small" effect="light">
                对方已拒绝
              </el-tag>
              <el-tag v-else-if="item.status === 4" type="warning" size="small" effect="light">
                已过期
              </el-tag>
              <el-tag v-else size="small" effect="light" type="info">已撤销</el-tag>
            </template>
          </div>
        </article>
        <div v-if="hasMore" class="requests-page__more">
          <el-button text :loading="friendStore.requestLoading" @click="loadMore">
            加载更多
          </el-button>
        </div>
      </template>

      <EmptyState
        v-else
        :title="tab === 'received' ? '暂时没有新的申请' : '你还没有发出过申请'"
        :description="
          tab === 'received'
            ? '当同事向你发起好友申请时，会出现在这里'
            : '去通讯录搜索同事，发一条申请试试'
        "
      >
        <el-button v-if="tab === 'sent'" type="primary" plain @click="router.push('/contacts')">
          去通讯录
        </el-button>
      </EmptyState>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import UserAvatar from '@/components/UserAvatar.vue'
import EmptyState from '@/components/EmptyState.vue'
import { useFriendStore } from '@/stores/friend'
import { formatListTime } from '@/utils/format'
import type { FriendRequestItem, RequestStatus, WsEventLike } from '@/types'

const router = useRouter()
const friendStore = useFriendStore()

const tab = ref<'received' | 'sent'>('received')
const statusFilter = ref<RequestStatus | ''>('')
const batchLoading = ref(false)
const acting = reactive(new Set<number>())

const hasMore = computed(() => friendStore.hasMore(tab.value))

const list = computed<FriendRequestItem[]>(() => {
  const source = tab.value === 'received' ? friendStore.received : friendStore.sent
  // 待处理排在最前面，其余按时间倒序
  return [...source].sort((a, b) => {
    if (a.status === 0 && b.status !== 0) return -1
    if (b.status === 0 && a.status !== 0) return 1
    return new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
  })
})

const pendingIds = computed(() =>
  friendStore.received.filter((r) => r.status === 0).map((r) => r.id)
)

const receivedLabel = computed(() =>
  friendStore.receivedTotal ? `收到的（${friendStore.receivedTotal}）` : '收到的'
)
const sentLabel = computed(() =>
  friendStore.sentTotal ? `我发出的（${friendStore.sentTotal}）` : '我发出的'
)

async function reload() {
  await Promise.all([
    friendStore.loadRequests('received', statusFilter.value),
    friendStore.loadRequests('sent', statusFilter.value),
    friendStore.loadUnread()
  ])
}

function onTabChange() {
  reload()
}

function onFilterChange() {
  reload()
}

function loadMore() {
  return friendStore.loadRequests(tab.value, statusFilter.value, true)
}

async function accept(item: FriendRequestItem) {
  acting.add(item.id)
  try {
    await friendStore.accept(item.id)
    ElMessage.success(`已添加「${item.user.nickname}」为好友`)
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    acting.delete(item.id)
  }
}

async function reject(item: FriendRequestItem) {
  try {
    await ElMessageBox.confirm(`确定拒绝「${item.user.nickname}」的申请吗？`, '拒绝申请', {
      type: 'warning',
      confirmButtonText: '拒绝',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  acting.add(item.id)
  try {
    await friendStore.reject(item.id)
    ElMessage.success('已拒绝该申请')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    acting.delete(item.id)
  }
}

async function cancel(item: FriendRequestItem) {
  acting.add(item.id)
  try {
    await friendStore.cancel(item.id)
    ElMessage.success('已撤销申请')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    acting.delete(item.id)
  }
}

async function acceptAll() {
  if (!pendingIds.value.length) return
  try {
    await ElMessageBox.confirm(
      `将一次性通过 ${pendingIds.value.length} 条申请，确定继续吗？`,
      '全部同意',
      { type: 'info', confirmButtonText: '全部同意', cancelButtonText: '取消' }
    )
  } catch {
    return
  }
  batchLoading.value = true
  try {
    const res = await friendStore.batchAccept(pendingIds.value)
    if (res.failedIds.length) {
      ElMessage.warning(`成功 ${res.successCount} 条，失败 ${res.failedIds.length} 条`)
    } else {
      ElMessage.success(`已通过 ${res.successCount} 条申请`)
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    batchLoading.value = false
  }
}

function onWs(event: Event) {
  const detail = (event as CustomEvent<WsEventLike>).detail
  if (!detail) return
  if (detail.type.startsWith('friend_request') || detail.type.startsWith('friend.')) {
    reload()
  }
}

onMounted(() => {
  reload()
  window.addEventListener('im:ws', onWs)
})

onUnmounted(() => {
  window.removeEventListener('im:ws', onWs)
})
</script>

<style scoped lang="scss">
.requests-page {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 24px 32px 0;
  min-width: 0;

  &__head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
    max-width: 860px;
    width: 100%;
    margin: 0 auto;

    h1 {
      margin: 0;
      font-size: 20px;
      font-weight: 600;
    }

    p {
      margin: 6px 0 0;
      font-size: 13px;
      color: var(--im-text-3);
    }
  }

  &__actions {
    display: flex;
    gap: 8px;
    flex: 0 0 auto;
  }

  &__toolbar {
    display: flex;
    align-items: center;
    gap: 16px;
    max-width: 860px;
    width: 100%;
    margin: 16px auto 0;
  }

  &__tabs {
    flex: 1;
    min-width: 0;

    :deep(.el-tabs__header) {
      margin-bottom: 4px;
    }
  }

  &__filter {
    flex: 0 0 120px;
    margin-top: 4px;
  }

  &__more {
    display: flex;
    justify-content: center;
    padding: 12px 0 24px;
  }

  &__list {
    flex: 1;
    max-width: 860px;
    width: 100%;
    margin: 0 auto;
    padding-bottom: 24px;
  }
}

.req-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 16px;
  border-radius: var(--im-radius-md);
  transition: background 0.15s ease;

  & + & {
    border-top: 1px solid var(--im-divider);
    border-radius: 0;
  }

  &:hover {
    background: var(--im-bg-hover);
  }

  &__main {
    flex: 1;
    min-width: 0;
  }

  &__top {
    display: flex;
    align-items: baseline;
    gap: 8px;
  }

  &__name {
    font-size: 14px;
    font-weight: 500;
    color: var(--im-text-1);
  }

  &__account {
    font-size: 12px;
    color: var(--im-text-3);
  }

  &__time {
    margin-left: auto;
    font-size: 12px;
    color: var(--im-text-3);
    flex: 0 0 auto;
  }

  &__msg {
    margin: 6px 0 0;
    font-size: 13px;
    color: var(--im-text-2);
    line-height: 1.6;
    word-break: break-all;
  }

  &__remark {
    margin: 4px 0 0;
    font-size: 12px;
    color: var(--im-text-3);
  }

  &__actions {
    flex: 0 0 auto;
    display: flex;
    align-items: center;
    gap: 4px;
    padding-top: 2px;
  }
}
</style>
