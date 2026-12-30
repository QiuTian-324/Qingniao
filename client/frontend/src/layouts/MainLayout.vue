<template>
  <div class="main-layout">
    <aside class="sidebar">
      <div class="sidebar__me" @click="profileVisible = true">
        <UserAvatar
          :avatar="userStore.profile?.avatar || ''"
          :name="userStore.displayName"
          :size="40"
          :online="true"
        />
      </div>

      <nav class="sidebar__nav">
        <el-tooltip
          v-for="item in navs"
          :key="item.name"
          :content="item.label"
          placement="right"
          :show-after="400"
        >
          <button
            class="sidebar__item"
            :class="{ 'is-active': route.name === item.name }"
            @click="router.push(item.path)"
          >
            <el-icon :size="20"><component :is="item.icon" /></el-icon>
            <span class="sidebar__text">{{ item.short }}</span>
            <span v-if="item.name === 'requests' && friendStore.pendingCount > 0" class="im-badge">
              {{ friendStore.pendingCount > 99 ? '99+' : friendStore.pendingCount }}
            </span>
          </button>
        </el-tooltip>
      </nav>

      <div class="sidebar__bottom">
        <el-tooltip content="设置" placement="right" :show-after="400">
          <button class="sidebar__icon-btn" @click="profileVisible = true">
            <el-icon :size="18"><Setting /></el-icon>
          </button>
        </el-tooltip>
        <el-tooltip content="退出登录" placement="right" :show-after="400">
          <button class="sidebar__icon-btn" @click="handleLogout">
            <el-icon :size="18"><SwitchButton /></el-icon>
          </button>
        </el-tooltip>
      </div>
    </aside>

    <main class="main-layout__body">
      <router-view v-slot="{ Component }">
        <transition name="fade" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </main>

    <ProfileDialog v-model="profileVisible" />
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ChatDotRound, MagicStick, Picture, Setting, SwitchButton, User, UserFilled } from '@element-plus/icons-vue'
import UserAvatar from '@/components/UserAvatar.vue'
import ProfileDialog from '@/components/ProfileDialog.vue'
import { useUserStore } from '@/stores/user'
import { useFriendStore } from '@/stores/friend'
import { useChatStore } from '@/stores/chat'
import { connectWS, disconnectWS, type WsEvent } from '@/utils/ws'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const friendStore = useFriendStore()
const chatStore = useChatStore()

const profileVisible = ref(false)

const navs = [
  { name: 'chat', path: '/chat', label: '消息', short: '消息', icon: ChatDotRound },
  { name: 'contacts', path: '/contacts', label: '通讯录', short: '通讯录', icon: UserFilled },
  { name: 'moments', path: '/moments', label: '朋友圈', short: '朋友圈', icon: Picture },
  { name: 'ai', path: '/ai', label: 'AI 助手', short: 'AI', icon: MagicStick },
  { name: 'requests', path: '/requests', label: '新的朋友', short: '新朋友', icon: User }
]

function onWsEvent(event: WsEvent) {
  chatStore.handleWsEvent(event)
  switch (event.type) {
    case 'friend_request.new':
      friendStore.loadUnread()
      ElMessage.info('收到一条新的好友申请')
      break
    case 'friend.added':
    case 'friend_request.accepted':
      friendStore.loadFriends()
      break
    case 'friend.removed':
      friendStore.loadFriends()
      break
    case 'moment.new':
      ElMessage.info('好友发布了新动态')
      break
    default:
      break
  }
  // 页面自行监听，按需刷新列表
  window.dispatchEvent(new CustomEvent<WsEvent>('im:ws', { detail: event }))
}

async function handleLogout() {
  try {
    await ElMessageBox.confirm('退出后需要重新登录，确定退出吗？', '退出登录', {
      confirmButtonText: '退出',
      cancelButtonText: '取消',
      type: 'warning'
    })
  } catch {
    return
  }
  await userStore.logout()
  friendStore.reset()
  chatStore.reset()
  disconnectWS()
  router.replace('/login')
}

onMounted(async () => {
  await userStore.ensureProfile()
  await Promise.all([
    friendStore.loadUnread(),
    friendStore.loadFriends(),
    chatStore.loadConversations().catch(() => undefined)
  ])
  connectWS(onWsEvent)
})

onUnmounted(() => {
  disconnectWS()
})
</script>

<style scoped lang="scss">
.main-layout {
  display: flex;
  height: 100vh;
  background: var(--im-bg-card);

  &__body {
    flex: 1;
    min-width: 0;
    display: flex;
    overflow: hidden;
  }
}

.sidebar {
  width: var(--im-sidebar-w);
  flex: 0 0 var(--im-sidebar-w);
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16px 0 12px;
  background: var(--im-bg-sidebar);
  border-right: 1px solid var(--im-divider);

  &__me {
    cursor: pointer;
    margin-bottom: 16px;
    transition: transform 0.15s ease;

    &:hover {
      transform: scale(1.04);
    }
  }

  &__nav {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 6px;
    width: 100%;
    align-items: center;
  }

  &__item {
    position: relative;
    width: 56px;
    height: 52px;
    border: none;
    border-radius: var(--im-radius-md);
    background: transparent;
    color: var(--im-text-2);
    cursor: pointer;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 3px;
    transition: background 0.15s ease, color 0.15s ease;

    &:hover {
      background: rgba(31, 35, 41, 0.05);
    }

    &.is-active {
      background: var(--im-bg-card);
      color: var(--im-primary);
      box-shadow: var(--im-shadow-card);
    }

    .im-badge {
      position: absolute;
      top: 4px;
      right: 6px;
    }
  }

  &__text {
    font-size: 11px;
    line-height: 1;
  }

  &__bottom {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding-top: 8px;
    border-top: 1px solid rgba(31, 35, 41, 0.06);
    width: 40px;
    align-items: center;
  }

  &__icon-btn {
    width: 36px;
    height: 36px;
    border: none;
    border-radius: var(--im-radius-md);
    background: transparent;
    color: var(--im-text-3);
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;

    &:hover {
      background: rgba(31, 35, 41, 0.06);
      color: var(--im-text-1);
    }
  }
}
</style>
