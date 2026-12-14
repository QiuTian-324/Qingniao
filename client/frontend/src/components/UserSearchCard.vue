<template>
  <div class="user-card" :class="{ 'is-active': selected }">
    <UserAvatar :avatar="user.avatar" :name="user.nickname" :size="40" />
    <div class="user-card__main">
      <div class="user-card__name">
        <span class="text-ellipsis">{{ user.nickname }}</span>
        <span class="user-card__account">@{{ user.username }}</span>
      </div>
      <p class="user-card__sign text-ellipsis">
        {{ user.signature || (user.region ? user.region : '这个人很懒，什么都没写') }}
      </p>
    </div>
    <div class="user-card__action">
      <el-button
        v-if="user.relation === 'none'"
        type="primary"
        size="small"
        plain
        :loading="loading"
        @click.stop="$emit('add', user)"
      >
        添加
      </el-button>
      <el-button
        v-else-if="user.relation === 'pending_received'"
        type="primary"
        size="small"
        @click.stop="$emit('handle', user)"
      >
        去处理
      </el-button>
      <span v-else class="user-card__hint">{{ relationText }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import UserAvatar from './UserAvatar.vue'
import type { UserCard } from '@/types'

const props = defineProps<{
  user: UserCard
  loading?: boolean
  selected?: boolean
}>()

defineEmits<{
  (e: 'add', user: UserCard): void
  (e: 'handle', user: UserCard): void
}>()

const relationText = computed(() => {
  switch (props.user.relation) {
    case 'friend':
      return '已是好友'
    case 'pending_sent':
      return '等待验证'
    case 'pending_received':
      return '待你处理'
    case 'self':
      return '这是你自己'
    case 'blocked':
      return '已拉黑'
    default:
      return ''
  }
})
</script>

<style scoped lang="scss">
.user-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  border-radius: var(--im-radius-md);
  transition: background 0.15s ease;

  &:hover {
    background: var(--im-bg-hover);
  }

  &.is-active {
    background: var(--im-primary-light);
  }

  &__main {
    flex: 1;
    min-width: 0;
  }

  &__name {
    display: flex;
    align-items: baseline;
    gap: 6px;
    font-size: 14px;
    color: var(--im-text-1);
    font-weight: 500;
  }

  &__account {
    font-size: 12px;
    color: var(--im-text-3);
    font-weight: 400;
  }

  &__sign {
    margin: 2px 0 0;
    font-size: 12px;
    color: var(--im-text-3);
  }

  &__action {
    flex: 0 0 auto;
  }

  &__hint {
    font-size: 12px;
    color: var(--im-text-3);
  }
}
</style>
