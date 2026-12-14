<template>
  <el-dialog
    v-model="visible"
    title="个人资料"
    width="520px"
    align-center
    :close-on-click-modal="false"
    @closed="onClosed"
  >
    <el-tabs v-model="tab" class="profile-tabs">
      <el-tab-pane label="基本资料" name="profile">
        <div class="profile-head">
          <UserAvatar
            :avatar="profile?.avatar || ''"
            :name="profile?.nickname || ''"
            :size="64"
          />
          <div class="profile-head__info">
            <p class="profile-head__name">{{ profile?.nickname || '-' }}</p>
            <p class="profile-head__uid">
              UID：{{ profile?.uid || '-' }}
              <el-button link type="primary" size="small" @click="copyUid">复制</el-button>
            </p>
          </div>
        </div>

        <el-form label-position="top" class="profile-form">
          <el-form-item label="昵称">
            <el-input v-model="form.nickname" maxlength="20" show-word-limit />
          </el-form-item>
          <el-form-item label="个性签名">
            <el-input
              v-model="form.signature"
              type="textarea"
              :rows="2"
              maxlength="140"
              show-word-limit
              placeholder="一句话介绍自己"
            />
          </el-form-item>
          <div class="profile-form__row">
            <el-form-item label="性别">
              <el-radio-group v-model="form.gender">
                <el-radio :value="0">不展示</el-radio>
                <el-radio :value="1">男</el-radio>
                <el-radio :value="2">女</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item label="地区">
              <el-input v-model="form.region" maxlength="64" placeholder="如：云南 玉溪" />
            </el-form-item>
          </div>
          <div class="profile-meta">
            <span>账号：{{ profile?.username || '-' }}</span>
            <span>注册于 {{ formatDateTime(profile?.createdAt) }}</span>
          </div>
        </el-form>

        <p class="profile-note">头像上传需接入文件服务，将在下一阶段开放。</p>

        <div class="profile-actions">
          <el-button @click="visible = false">关闭</el-button>
          <el-button type="primary" :loading="saving" @click="save">保存修改</el-button>
        </div>
      </el-tab-pane>

      <el-tab-pane label="账号安全" name="security">
        <el-form ref="pwdFormRef" :model="pwdForm" :rules="pwdRules" label-position="top">
          <el-form-item label="当前密码" prop="oldPassword">
            <el-input v-model="pwdForm.oldPassword" type="password" show-password />
          </el-form-item>
          <el-form-item label="新密码" prop="newPassword">
            <el-input v-model="pwdForm.newPassword" type="password" show-password />
          </el-form-item>
          <el-form-item label="确认新密码" prop="confirmPassword">
            <el-input v-model="pwdForm.confirmPassword" type="password" show-password />
          </el-form-item>
        </el-form>
        <p class="profile-note">修改成功后所有设备需重新登录。</p>
        <div class="profile-actions">
          <el-button @click="visible = false">关闭</el-button>
          <el-button type="primary" :loading="changing" @click="submitPassword">修改密码</el-button>
        </div>
      </el-tab-pane>
    </el-tabs>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { useRouter } from 'vue-router'
import UserAvatar from './UserAvatar.vue'
import { useUserStore } from '@/stores/user'
import { formatDateTime } from '@/utils/format'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: boolean): void }>()

const visible = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v)
})

const router = useRouter()
const userStore = useUserStore()
const profile = computed(() => userStore.profile)

const tab = ref<'profile' | 'security'>('profile')
const saving = ref(false)
const changing = ref(false)

const form = reactive({ nickname: '', signature: '', gender: 0, region: '' })
const pwdFormRef = ref<FormInstance>()
const pwdForm = reactive({ oldPassword: '', newPassword: '', confirmPassword: '' })

const pwdRules: FormRules = {
  oldPassword: [{ required: true, message: '请输入当前密码', trigger: 'blur' }],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    {
      validator: (_rule, value: string, callback) => {
        if (!value || value.length < 8 || value.length > 32) {
          callback(new Error('密码长度需为 8-32 位'))
          return
        }
        if (!/[a-zA-Z]/.test(value) || !/\d/.test(value)) {
          callback(new Error('密码需同时包含字母和数字'))
          return
        }
        callback()
      },
      trigger: 'blur'
    }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    {
      validator: (_rule, value: string, callback) => {
        if (value !== pwdForm.newPassword) {
          callback(new Error('两次输入的新密码不一致'))
          return
        }
        callback()
      },
      trigger: 'blur'
    }
  ]
}

watch(
  () => props.modelValue,
  async (v) => {
    if (!v) return
    tab.value = 'profile'
    await userStore.ensureProfile(true)
    resetForm()
  }
)

function resetForm() {
  const p = userStore.profile
  form.nickname = p?.nickname || ''
  form.signature = p?.signature || ''
  form.gender = p?.gender ?? 0
  form.region = p?.region || ''
  pwdForm.oldPassword = ''
  pwdForm.newPassword = ''
  pwdForm.confirmPassword = ''
}

async function copyUid() {
  const uid = profile.value?.uid
  if (!uid) return
  try {
    await navigator.clipboard.writeText(uid)
    ElMessage.success('UID 已复制')
  } catch {
    ElMessage.warning(`请手动复制：${uid}`)
  }
}

async function save() {
  if (!form.nickname.trim()) {
    ElMessage.warning('昵称不能为空')
    return
  }
  saving.value = true
  try {
    await userStore.saveProfile({
      nickname: form.nickname.trim(),
      signature: form.signature.trim(),
      gender: form.gender,
      region: form.region.trim()
    })
    ElMessage.success('资料已更新')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function submitPassword() {
  const formEl = pwdFormRef.value
  if (!formEl) return
  const valid = await formEl.validate().catch(() => false)
  if (!valid) return

  changing.value = true
  try {
    await userStore.changePassword({
      oldPassword: pwdForm.oldPassword,
      newPassword: pwdForm.newPassword,
      confirmPassword: pwdForm.confirmPassword
    })
    ElMessage.success('密码已修改，请重新登录')
    visible.value = false
    await userStore.logout()
    router.replace('/login')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    changing.value = false
  }
}

function onClosed() {
  tab.value = 'profile'
}
</script>

<style scoped lang="scss">
.profile-tabs {
  :deep(.el-tabs__header) {
    margin-bottom: 16px;
  }
}

.profile-head {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;

  &__name {
    margin: 0 0 4px;
    font-size: 16px;
    font-weight: 600;
  }

  &__uid {
    margin: 0;
    font-size: 12px;
    color: var(--im-text-3);
  }
}

.profile-form {
  &__row {
    display: flex;
    gap: 16px;

    > :deep(.el-form-item) {
      flex: 1;
      min-width: 0;
    }
  }

  :deep(.el-form-item) {
    margin-bottom: 12px;
  }
  :deep(.el-form-item__label) {
    font-size: 12px;
    color: var(--im-text-2);
    padding-bottom: 4px;
  }
}

.profile-meta {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--im-text-3);
  padding: 8px 0 0;
}

.profile-note {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--im-text-3);
}

.profile-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 16px;
}
</style>
