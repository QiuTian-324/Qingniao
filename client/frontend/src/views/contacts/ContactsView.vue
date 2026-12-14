<template>
  <div class="page-split">
    <aside class="page-split__list">
      <header class="list-head">
        <h1>通讯录</h1>
        <div class="list-head__actions">
          <el-tooltip content="管理分组" placement="bottom">
            <el-button circle :icon="Setting" size="small" @click="groupManageVisible = true" />
          </el-tooltip>
          <el-tooltip content="添加好友" placement="bottom">
            <el-button circle :icon="Plus" size="small" @click="addVisible = true" />
          </el-tooltip>
        </div>
      </header>

      <div class="list-search">
        <el-input
          v-model="keyword"
          placeholder="搜索同事（备注 / 昵称 / 账号）"
          :prefix-icon="Search"
          clearable
        />
      </div>

      <div class="im-scroll list-body">
        <div class="entry-item" @click="router.push('/requests')">
          <div class="entry-item__icon">
            <el-icon :size="18"><UserFilled /></el-icon>
          </div>
          <div class="entry-item__main">
            <span>新的朋友</span>
            <small>查看并处理好友申请</small>
          </div>
          <span v-if="friendStore.pendingCount > 0" class="im-badge">
            {{ friendStore.pendingCount > 99 ? '99+' : friendStore.pendingCount }}
          </span>
        </div>

        <div class="entry-item" @click="openBlocked">
          <div class="entry-item__icon">
            <el-icon :size="18"><Lock /></el-icon>
          </div>
          <div class="entry-item__main">
            <span>黑名单</span>
            <small>管理已拉黑的联系人</small>
          </div>
          <span v-if="friendStore.blocked.length" class="entry-item__count">
            {{ friendStore.blocked.length }}
          </span>
        </div>

        <template v-if="filteredGroups.length">
          <div v-for="group in filteredGroups" :key="group.name" class="group">
            <button class="group__head" @click="toggleGroup(group.name)">
              <el-icon :size="12">
                <component :is="isCollapsed(group.name) ? ArrowRight : ArrowDown" />
              </el-icon>
              <span>{{ group.name }}</span>
              <em>{{ group.list.length }}</em>
            </button>

            <ul v-show="!isCollapsed(group.name)" class="group__list">
              <li
                v-for="f in group.list"
                :key="f.uid"
                class="friend-item"
                :class="{ 'is-active': f.uid === appStore.activeFriendUid }"
                @click="selectFriend(f)"
              >
                <UserAvatar
                  :avatar="f.avatar"
                  :name="displayName(f)"
                  :size="36"
                  :online="f.online"
                />
                <div class="friend-item__main">
                  <div class="friend-item__name">
                    <span class="text-ellipsis">{{ displayName(f) }}</span>
                    <el-icon v-if="f.isStar" :size="12" color="#ff8800"><StarFilled /></el-icon>
                  </div>
                  <p class="friend-item__sign text-ellipsis">
                    {{ f.signature || `@${f.username}` }}
                  </p>
                </div>
              </li>
            </ul>
          </div>
        </template>

        <EmptyState
          v-else
          :title="keyword ? '没有匹配的同事' : '通讯录还是空的'"
          :description="
            keyword ? '换个关键词试试，或直接输入对方 UID' : '添加同事后，就能在这里快速找到他'
          "
        >
          <el-button v-if="!keyword" type="primary" plain @click="addVisible = true">
            添加好友
          </el-button>
        </EmptyState>
      </div>
    </aside>

    <section class="page-split__main">
      <div v-if="activeFriend" class="contact-detail im-scroll">
        <div class="contact-detail__hero">
          <UserAvatar
            :avatar="activeFriend.avatar"
            :name="displayName(activeFriend)"
            :size="72"
            :online="activeFriend.online"
          />
          <h2>{{ displayName(activeFriend) }}</h2>
          <p class="contact-detail__sub">
            {{ activeFriend.nickname }} · @{{ activeFriend.username }}
          </p>
          <el-tag :type="activeFriend.online ? 'success' : 'info'" size="small" effect="light">
            {{ activeFriend.online ? '在线' : '离线' }}
          </el-tag>
        </div>

        <div class="contact-detail__body">
          <el-descriptions :column="1" border size="default">
            <el-descriptions-item label="UID">{{ activeFriend.uid }}</el-descriptions-item>
            <el-descriptions-item label="备注">
              {{ activeFriend.remark || '未设置' }}
            </el-descriptions-item>
            <el-descriptions-item label="分组">
              <el-select
                :model-value="activeFriend.groupName"
                size="small"
                style="width: 180px"
                @change="changeGroup"
              >
                <el-option
                  v-for="g in friendStore.groups"
                  :key="g.name"
                  :label="g.name"
                  :value="g.name"
                />
              </el-select>
            </el-descriptions-item>
            <el-descriptions-item label="个性签名">
              {{ activeFriend.signature || '这个人很懒，什么都没写' }}
            </el-descriptions-item>
            <el-descriptions-item label="添加时间">
              {{ formatDateTime(activeFriend.createdAt) }}
            </el-descriptions-item>
          </el-descriptions>

          <div class="contact-detail__actions">
            <el-button type="primary" @click="startChat">发消息</el-button>
            <el-button @click="editRemark">修改备注</el-button>
            <el-button @click="toggleStar">
              {{ activeFriend.isStar ? '取消星标' : '设为星标' }}
            </el-button>
            <el-button type="danger" plain @click="blockFriend">拉黑</el-button>
            <el-button type="danger" plain @click="removeFriend">删除好友</el-button>
          </div>
        </div>
      </div>

      <EmptyState
        v-else
        title="选择一位同事"
        description="查看资料、修改备注名，或开始聊天"
      />
    </section>

    <AddFriendDialog v-model="addVisible" @picked="goChatWith" />
    <GroupManageDialog v-model="groupManageVisible" />

    <el-dialog v-model="blockedVisible" title="黑名单" width="480px" align-center>
      <div v-if="friendStore.blocked.length" class="blocked-list im-scroll">
        <div v-for="item in friendStore.blocked" :key="item.uid" class="blocked-row">
          <UserAvatar :avatar="item.avatar" :name="item.nickname" :size="36" />
          <div class="blocked-row__main">
            <span>{{ item.nickname }}</span>
            <small>@{{ item.username }} · {{ item.uid }}</small>
          </div>
          <el-button size="small" @click="unblockFriend(item)">解除</el-button>
        </div>
      </div>
      <EmptyState v-else title="黑名单是空的" description="被你拉黑的联系人会出现在这里" />
      <template #footer>
        <el-button @click="blockedVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  ArrowDown,
  ArrowRight,
  Lock,
  Plus,
  Search,
  Setting,
  StarFilled,
  UserFilled
} from '@element-plus/icons-vue'
import UserAvatar from '@/components/UserAvatar.vue'
import EmptyState from '@/components/EmptyState.vue'
import AddFriendDialog from '@/components/AddFriendDialog.vue'
import GroupManageDialog from '@/components/GroupManageDialog.vue'
import { useFriendStore } from '@/stores/friend'
import { useChatStore } from '@/stores/chat'
import { useAppStore } from '@/stores/app'
import { formatDateTime } from '@/utils/format'
import type { BlockedItem, FriendItem } from '@/types'

const router = useRouter()
const friendStore = useFriendStore()
const chatStore = useChatStore()
const appStore = useAppStore()

const keyword = ref('')
const addVisible = ref(false)
const groupManageVisible = ref(false)
const blockedVisible = ref(false)
const collapsedGroups = ref<string[]>([])

onMounted(() => {
  friendStore.loadGroups().catch(() => {})
  friendStore.loadBlocked().catch(() => {})
})

const filteredGroups = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return friendStore.groupedFriends
    .map((g) => ({
      name: g.name,
      list: kw
        ? g.list.filter((f) => {
            const name = `${f.remark}${f.nickname}${f.username}`.toLowerCase()
            return name.includes(kw)
          })
        : g.list
    }))
    .filter((g) => g.list.length > 0)
})

const activeFriend = computed<FriendItem | null>(
  () => friendStore.friends.find((f) => f.uid === appStore.activeFriendUid) || null
)

function displayName(f: FriendItem) {
  return f.remark || f.nickname
}

function isCollapsed(name: string) {
  return collapsedGroups.value.includes(name)
}

function toggleGroup(name: string) {
  if (isCollapsed(name)) {
    collapsedGroups.value = collapsedGroups.value.filter((n) => n !== name)
  } else {
    collapsedGroups.value = [...collapsedGroups.value, name]
  }
}

function selectFriend(f: FriendItem) {
  appStore.selectFriend(f.uid)
}

async function goChatWith(uid: string) {
  try {
    await chatStore.openDirect(uid)
    await router.push('/chat')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function startChat() {
  if (!activeFriend.value) return
  try {
    await chatStore.openDirect(activeFriend.value.uid)
    await router.push('/chat')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function editRemark() {
  if (!activeFriend.value) return
  try {
    const { value } = await ElMessageBox.prompt('留空则显示对方昵称', '修改备注名', {
      inputValue: activeFriend.value.remark,
      inputPlaceholder: '请输入备注名',
      inputValidator: (v: string) => {
        if ((v || '').length > 32) return '最多 32 个字符'
        return true
      },
      confirmButtonText: '保存',
      cancelButtonText: '取消'
    })
    await friendStore.updateFriend(activeFriend.value.uid, { remark: (value || '').trim() })
    ElMessage.success('备注已更新')
  } catch (e) {
    if (e !== 'cancel' && e !== 'close') {
      ElMessage.error((e as Error).message)
    }
  }
}

async function toggleStar() {
  if (!activeFriend.value) return
  try {
    await friendStore.updateFriend(activeFriend.value.uid, {
      isStar: !activeFriend.value.isStar
    })
    ElMessage.success(activeFriend.value.isStar ? '已设为星标' : '已取消星标')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeFriend() {
  if (!activeFriend.value) return
  const name = displayName(activeFriend.value)
  try {
    await ElMessageBox.confirm(
      `删除后将不再显示在通讯录，聊天记录会保留。确定删除「${name}」吗？`,
      '删除好友',
      { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
    )
  } catch {
    return
  }
  try {
    await friendStore.removeFriend(activeFriend.value.uid)
    appStore.selectFriend('')
    ElMessage.success('已删除好友')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function changeGroup(groupName: string) {
  if (!activeFriend.value) return
  try {
    await friendStore.updateFriend(activeFriend.value.uid, { groupName })
    ElMessage.success(`已移动到「${groupName}」`)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function blockFriend() {
  if (!activeFriend.value) return
  const name = displayName(activeFriend.value)
  try {
    await ElMessageBox.confirm(
      `拉黑「${name}」后，双方将无法互发消息或申请好友，并解除好友关系。确定拉黑吗？`,
      '拉黑联系人',
      { type: 'warning', confirmButtonText: '拉黑', cancelButtonText: '取消' }
    )
  } catch {
    return
  }
  try {
    await friendStore.block(activeFriend.value.uid)
    appStore.selectFriend('')
    ElMessage.success('已拉黑该联系人')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function openBlocked() {
  blockedVisible.value = true
  friendStore.loadBlocked().catch(() => {})
}

async function unblockFriend(item: BlockedItem) {
  try {
    await friendStore.unblock(item.uid)
    ElMessage.success(`已解除对「${item.nickname}」的拉黑`)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}
</script>

<style scoped lang="scss">
.list-head {
  &__actions {
    display: flex;
    gap: 8px;
  }
}

.blocked-list {
  max-height: 360px;
}

.blocked-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 4px;

  & + & {
    border-top: 1px solid var(--im-divider);
  }

  &__main {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    line-height: 1.4;

    span {
      font-size: 14px;
      color: var(--im-text-1);
    }

    small {
      font-size: 12px;
      color: var(--im-text-3);
    }
  }
}

.entry-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 56px;
  padding: 0 12px;
  border-radius: var(--im-radius-md);
  cursor: pointer;
  margin-bottom: 8px;

  &:hover {
    background: var(--im-bg-hover);
  }

  &__count {
    flex: 0 0 auto;
    min-width: 18px;
    height: 18px;
    padding: 0 5px;
    border-radius: 9px;
    background: var(--im-text-3);
    color: var(--background);
    font-size: 11px;
    line-height: 18px;
    text-align: center;
  }

  &__icon {
    width: 36px;
    height: 36px;
    border-radius: var(--im-radius-md);
    background: var(--im-primary-light);
    color: var(--im-primary);
    display: flex;
    align-items: center;
    justify-content: center;
    flex: 0 0 auto;
  }

  &__main {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    line-height: 1.4;

    span {
      font-size: 14px;
      color: var(--im-text-1);
    }

    small {
      font-size: 12px;
      color: var(--im-text-3);
    }
  }
}

.group {
  margin-bottom: 4px;

  &__head {
    width: 100%;
    display: flex;
    align-items: center;
    gap: 6px;
    height: 32px;
    padding: 0 8px;
    border: none;
    background: transparent;
    color: var(--im-text-3);
    font-size: 12px;
    cursor: pointer;
    border-radius: var(--im-radius-sm);

    &:hover {
      background: var(--im-bg-hover);
    }

    span {
      flex: 1;
      text-align: left;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    em {
      font-style: normal;
      color: var(--im-text-3);
    }
  }

  &__list {
    list-style: none;
    margin: 0;
    padding: 0;
  }
}

.friend-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 56px;
  padding: 0 12px 0 18px;
  border-radius: var(--im-radius-md);
  cursor: pointer;
  position: relative;

  &:hover {
    background: var(--im-bg-hover);
  }

  &.is-active {
    background: var(--im-bg-active);

    &::before {
      content: '';
      position: absolute;
      left: 4px;
      top: 14px;
      bottom: 14px;
      width: 2px;
      border-radius: 1px;
      background: var(--im-primary);
    }
  }

  &__main {
    flex: 1;
    min-width: 0;
  }

  &__name {
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 14px;
    color: var(--im-text-1);
  }

  &__sign {
    margin: 2px 0 0;
    font-size: 12px;
    color: var(--im-text-3);
  }
}

.contact-detail {
  height: 100%;
  padding: 40px 48px;
  overflow-y: auto;

  &__hero {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding-bottom: 28px;
    border-bottom: 1px solid var(--im-divider);

    h2 {
      margin: 8px 0 0;
      font-size: 20px;
      font-weight: 600;
    }
  }

  &__sub {
    margin: 0;
    font-size: 13px;
    color: var(--im-text-3);
  }

  &__body {
    max-width: 560px;
    margin: 28px auto 0;
  }

  &__actions {
    display: flex;
    gap: 10px;
    margin-top: 24px;
    flex-wrap: wrap;
  }
}
</style>
