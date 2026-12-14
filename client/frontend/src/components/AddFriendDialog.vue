<template>
  <el-dialog
    v-model="visible"
    title="添加好友"
    width="480px"
    align-center
    :close-on-click-modal="false"
    @closed="onClosed"
  >
    <div class="add-friend">
      <el-input
        v-model="keyword"
        placeholder="输入用户名 / UID / 昵称"
        clearable
        :prefix-icon="Search"
        @keyup.enter="doSearch"
      >
        <template #append>
          <el-button :loading="searching" @click="doSearch">搜索</el-button>
        </template>
      </el-input>

      <p class="add-friend__tip">
        对方在「通讯录」里能找到自己的 UID；也可以直接粘贴对方分享的 UID，如
        <code>u_7k2qf9</code>
      </p>

      <div class="add-friend__results im-scroll">
        <div v-if="searching" class="add-friend__loading">
          <el-skeleton :rows="3" animated />
        </div>

        <template v-else-if="results.length">
          <UserSearchCard
            v-for="item in results"
            :key="item.uid"
            :user="item"
            :selected="selected?.uid === item.uid"
            :loading="sendingUid === item.uid"
            @add="pick"
            @handle="goRequests"
          />
        </template>

        <EmptyState
          v-else-if="searched"
          title="没有找到匹配的用户"
          description="试试完整的用户名或 UID，注意区分空格与大小写"
        />

        <EmptyState
          v-else
          title="搜索同事，发个好友申请"
          description="支持用户名、UID、昵称前缀匹配"
        />
      </div>

      <transition name="fade">
        <div v-if="selected" class="add-friend__form">
          <div class="add-friend__target">
            <UserAvatar :avatar="selected.avatar" :name="selected.nickname" :size="28" />
            <span>将添加 <b>{{ selected.nickname }}</b></span>
          </div>

          <el-form label-position="top" size="default">
            <el-form-item label="验证消息">
              <el-input
                v-model="message"
                type="textarea"
                :rows="2"
                maxlength="140"
                show-word-limit
                placeholder="介绍一下自己，更容易通过"
              />
            </el-form-item>
            <el-form-item label="备注名（可选）">
              <el-input v-model="remark" maxlength="32" placeholder="通过后你会看到这个名字" />
            </el-form-item>
          </el-form>
        </div>
      </transition>
    </div>

    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button
        v-if="selected?.relation === 'friend'"
        type="primary"
        @click="startChat"
      >
        发消息
      </el-button>
      <el-button v-else type="primary" :disabled="!selected" :loading="sending" @click="submit">
        发送申请
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import UserAvatar from './UserAvatar.vue'
import UserSearchCard from './UserSearchCard.vue'
import EmptyState from './EmptyState.vue'
import { searchUsers } from '@/api/user'
import { useFriendStore } from '@/stores/friend'
import { useUserStore } from '@/stores/user'
import type { UserCard } from '@/types'
import { useRouter } from 'vue-router'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'picked', uid: string): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v)
})

const router = useRouter()
const friendStore = useFriendStore()
const userStore = useUserStore()

const keyword = ref('')
const searching = ref(false)
const searched = ref(false)
const results = ref<UserCard[]>([])
const selected = ref<UserCard | null>(null)
const message = ref('')
const remark = ref('')
const sending = ref(false)
const sendingUid = ref('')

async function doSearch() {
  const kw = keyword.value.trim()
  if (!kw) {
    ElMessage.warning('请输入用户名、UID 或昵称')
    return
  }
  searching.value = true
  selected.value = null
  try {
    const data = await searchUsers(kw, 10)
    results.value = data.list
    searched.value = true
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    searching.value = false
  }
}

function pick(user: UserCard) {
  selected.value = user
  message.value = `我是 ${userStore.displayName || '同事'}`
  remark.value = ''
}

function goRequests() {
  visible.value = false
  router.push('/requests')
}

function startChat() {
  if (!selected.value) return
  const uid = selected.value.uid
  visible.value = false
  emit('picked', uid)
}

async function submit() {
  if (!selected.value) return
  sending.value = true
  sendingUid.value = selected.value.uid
  try {
    await friendStore.sendRequest({
      toUid: selected.value.uid,
      message: message.value.trim(),
      remark: remark.value.trim()
    })
    ElMessage.success('申请已发送，等待对方通过')
    const target = results.value.find((u) => u.uid === selected.value?.uid)
    if (target) target.relation = 'pending_sent'
    selected.value = null
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    sending.value = false
    sendingUid.value = ''
  }
}

function onClosed() {
  keyword.value = ''
  results.value = []
  searched.value = false
  selected.value = null
  message.value = ''
  remark.value = ''
}
</script>

<style scoped lang="scss">
.add-friend {
  &__tip {
    margin: 10px 0 8px;
    font-size: 12px;
    color: var(--im-text-3);
    line-height: 1.6;

    code {
      padding: 1px 4px;
      border-radius: 4px;
      background: var(--im-bg-hover);
      font-size: 11px;
    }
  }

  &__results {
    max-height: 240px;
    min-height: 120px;
    margin: 0 -6px;
  }

  &__loading {
    padding: 12px;
  }

  &__form {
    margin-top: 12px;
    padding-top: 12px;
    border-top: 1px solid var(--im-divider);
  }

  &__target {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 8px;
    font-size: 13px;
    color: var(--im-text-2);

    b {
      color: var(--im-text-1);
    }
  }

  :deep(.el-form-item) {
    margin-bottom: 10px;
  }
  :deep(.el-form-item__label) {
    font-size: 12px;
    color: var(--im-text-2);
    padding-bottom: 4px;
  }
}
</style>
