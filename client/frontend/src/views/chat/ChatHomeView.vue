<template>
  <div class="page-split">
    <aside class="page-split__list">
      <header class="list-head">
        <h1>消息</h1>
        <el-tooltip content="添加好友" placement="bottom">
          <el-button circle :icon="Plus" size="small" @click="addVisible = true" />
        </el-tooltip>
      </header>

      <div class="list-search">
        <el-input v-model="keyword" placeholder="搜索会话" :prefix-icon="Search" size="default" />
      </div>

      <div class="im-scroll list-body">
        <EmptyState
          title="还没有会话"
          description="添加同事后即可开始聊天，会话会出现在这里"
        >
          <el-button type="primary" plain @click="addVisible = true">添加好友</el-button>
        </EmptyState>
      </div>
    </aside>

    <section class="page-split__main">
      <div class="welcome">
        <div class="welcome__logo">IM</div>
        <h2>IM Office</h2>
        <p>桌面端协作通讯，从这里开始</p>

        <div class="welcome__actions">
          <el-button type="primary" size="large" @click="addVisible = true">添加好友</el-button>
          <el-button size="large" @click="router.push('/contacts')">打开通讯录</el-button>
        </div>

        <ul class="welcome__tips">
          <li>好友申请会实时提醒，通过后自动出现在通讯录</li>
          <li>单聊与群聊能力将在下个阶段开放</li>
        </ul>

        <div v-if="friendStore.total > 0" class="welcome__friends">
          <p class="welcome__friends-title">最近添加的同事</p>
          <div class="welcome__friends-list">
            <div
              v-for="f in recentFriends"
              :key="f.uid"
              class="welcome__friend"
              @click="goFriend(f.uid)"
            >
              <UserAvatar :avatar="f.avatar" :name="friendName(f)" :size="36" :online="f.online" />
              <span class="text-ellipsis">{{ friendName(f) }}</span>
            </div>
          </div>
        </div>
      </div>

      <AddFriendDialog v-model="addVisible" />
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Plus, Search } from '@element-plus/icons-vue'
import EmptyState from '@/components/EmptyState.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import AddFriendDialog from '@/components/AddFriendDialog.vue'
import { useFriendStore } from '@/stores/friend'
import { useAppStore } from '@/stores/app'
import type { FriendItem } from '@/types'

const router = useRouter()
const friendStore = useFriendStore()
const appStore = useAppStore()

const keyword = ref('')
const addVisible = ref(false)

const recentFriends = computed(() => friendStore.friends.slice(0, 8))

function friendName(f: FriendItem) {
  return f.remark || f.nickname
}

function goFriend(uid: string) {
  appStore.selectFriend(uid)
  router.push('/contacts')
}
</script>

<style scoped lang="scss">
.welcome {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px;
  text-align: center;

  &__logo {
    width: 64px;
    height: 64px;
    border-radius: 18px;
    background: linear-gradient(140deg, #3370ff, #4e83fd);
    color: #fff;
    font-size: 22px;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    letter-spacing: 1px;
    box-shadow: 0 10px 24px rgba(51, 112, 255, 0.28);
  }

  h2 {
    margin: 20px 0 6px;
    font-size: 20px;
    font-weight: 600;
  }

  p {
    margin: 0;
    font-size: 13px;
    color: var(--im-text-3);
  }

  &__actions {
    display: flex;
    gap: 12px;
    margin-top: 24px;
  }

  &__tips {
    list-style: none;
    padding: 0;
    margin: 28px 0 0;
    font-size: 12px;
    color: var(--im-text-3);
    line-height: 2;
  }

  &__friends {
    margin-top: 32px;
    width: 100%;
    max-width: 420px;
  }

  &__friends-title {
    font-size: 12px;
    color: var(--im-text-3);
    margin-bottom: 12px;
  }

  &__friends-list {
    display: flex;
    flex-wrap: wrap;
    gap: 16px;
    justify-content: center;
  }

  &__friend {
    width: 64px;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    cursor: pointer;
    font-size: 12px;
    color: var(--im-text-2);
    max-width: 64px;

    &:hover {
      color: var(--im-primary);
    }

    span {
      max-width: 64px;
    }
  }
}
</style>
