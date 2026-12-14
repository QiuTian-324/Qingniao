<template>
  <div class="auth-page">
    <AuthBrand />

    <section class="auth-panel">
      <div class="auth-panel__box">
        <header class="auth-panel__head">
          <h2>创建账号</h2>
          <p>注册后即可添加同事为好友</p>
        </header>

        <el-form
          ref="formRef"
          :model="form"
          :rules="rules"
          label-position="top"
          size="large"
          @submit.prevent="submit"
        >
          <el-form-item label="用户名" prop="username">
            <el-input
              v-model="form.username"
              placeholder="4-20 位字母、数字或下划线"
              :prefix-icon="User"
              maxlength="20"
              @blur="checkUsername"
            >
              <template #suffix>
                <el-icon v-if="usernameState.checking" class="is-loading"><Loading /></el-icon>
                <el-icon v-else-if="usernameState.available === true" color="#34c724">
                  <CircleCheck />
                </el-icon>
                <el-icon v-else-if="usernameState.available === false" color="#f54a45">
                  <CircleClose />
                </el-icon>
              </template>
            </el-input>
            <p v-if="usernameState.available === false" class="field-hint is-error">
              {{ usernameState.reason }}
            </p>
          </el-form-item>

          <el-form-item label="昵称" prop="nickname">
            <el-input v-model="form.nickname" placeholder="同事看到的名字" maxlength="20" />
          </el-form-item>

          <el-form-item label="密码" prop="password">
            <el-input
              v-model="form.password"
              type="password"
              placeholder="8-32 位，需含字母和数字"
              :prefix-icon="Lock"
              show-password
            />
            <div v-if="form.password" class="strength">
              <span
                v-for="i in 3"
                :key="i"
                class="strength__bar"
                :class="[`is-level-${strength.level}`, { 'is-on': i <= strength.level }]"
              />
              <span class="strength__text">{{ strength.text }}</span>
            </div>
          </el-form-item>

          <el-form-item label="确认密码" prop="confirmPassword">
            <el-input
              v-model="form.confirmPassword"
              type="password"
              placeholder="再次输入密码"
              :prefix-icon="Lock"
              show-password
            />
          </el-form-item>

          <el-form-item label="邮箱（可选）" prop="email">
            <el-input
              v-model="form.email"
              placeholder="用于找回账号"
              :prefix-icon="Message"
              maxlength="128"
            />
          </el-form-item>

          <el-checkbox v-model="agree" class="auth-panel__agree">
            我已阅读并同意《内部通讯工具使用规范》
          </el-checkbox>

          <el-button
            type="primary"
            class="auth-panel__submit"
            :loading="loading"
            :disabled="!agree"
            native-type="submit"
            @click="submit"
          >
            注册并进入
          </el-button>
        </el-form>

        <p class="auth-panel__switch">
          已有账号？
          <router-link to="/login">返回登录</router-link>
        </p>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { CircleCheck, CircleClose, Loading, Lock, Message, User } from '@element-plus/icons-vue'
import AuthBrand from '@/components/AuthBrand.vue'
import { useUserStore } from '@/stores/user'
import { checkUsername as checkUsernameApi } from '@/api/auth'
import { passwordStrength } from '@/utils/format'

const router = useRouter()
const userStore = useUserStore()

const formRef = ref<FormInstance>()
const loading = ref(false)
const agree = ref(false)

const form = reactive({
  username: '',
  nickname: '',
  password: '',
  confirmPassword: '',
  email: ''
})

const usernameState = reactive({
  checking: false,
  available: null as boolean | null,
  reason: ''
})

const strength = computed(() => passwordStrength(form.password))

const rules: FormRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    {
      pattern: /^[a-zA-Z0-9_]{4,20}$/,
      message: '需 4-20 位字母、数字或下划线',
      trigger: 'blur'
    }
  ],
  nickname: [
    { required: true, message: '请输入昵称', trigger: 'blur' },
    { min: 1, max: 20, message: '昵称需为 1-20 个字符', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请设置密码', trigger: 'blur' },
    {
      validator: (_r, value: string, cb) => {
        if (!value || value.length < 8 || value.length > 32) {
          cb(new Error('密码长度需为 8-32 位'))
          return
        }
        if (!/[a-zA-Z]/.test(value) || !/\d/.test(value)) {
          cb(new Error('密码需同时包含字母和数字'))
          return
        }
        cb()
      },
      trigger: 'blur'
    }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入密码', trigger: 'blur' },
    {
      validator: (_r, value: string, cb) => {
        if (value !== form.password) {
          cb(new Error('两次输入的密码不一致'))
          return
        }
        cb()
      },
      trigger: 'blur'
    }
  ],
  email: [{ type: 'email', message: '邮箱格式不正确', trigger: 'blur' }]
}

async function checkUsername() {
  const value = form.username.trim()
  usernameState.available = null
  usernameState.reason = ''
  if (!/^[a-zA-Z0-9_]{4,20}$/.test(value)) return

  usernameState.checking = true
  try {
    const res = await checkUsernameApi(value)
    usernameState.available = res.available
    usernameState.reason = res.reason
  } catch {
    usernameState.available = null
  } finally {
    usernameState.checking = false
  }
}

async function submit() {
  if (loading.value || !agree.value) return
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  if (usernameState.available === false) {
    ElMessage.error('用户名已被占用，换一个吧')
    return
  }

  loading.value = true
  try {
    await userStore.register({
      username: form.username.trim(),
      nickname: form.nickname.trim(),
      password: form.password,
      confirmPassword: form.confirmPassword,
      email: form.email.trim() || undefined
    })
    ElMessage.success('注册成功，开始办公吧')
    router.replace('/chat')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped lang="scss">
.auth-page {
  display: flex;
  height: 100vh;
  background: var(--im-bg-card);
}

.auth-panel {
  flex: 1 1 50%;
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32px 40px;
  overflow-y: auto;

  &__box {
    width: 100%;
    max-width: 380px;
  }

  &__head {
    margin-bottom: 20px;

    h2 {
      margin: 0;
      font-size: 24px;
      font-weight: 600;
      color: var(--im-text-1);
    }

    p {
      margin: 8px 0 0;
      font-size: 13px;
      color: var(--im-text-3);
    }
  }

  &__agree {
    margin: 4px 0 16px;
    font-size: 13px;

    :deep(.el-checkbox__label) {
      font-size: 13px;
      color: var(--im-text-2);
    }
  }

  &__submit {
    width: 100%;
    height: 44px;
    font-size: 15px;
  }

  &__switch {
    margin: 16px 0 0;
    text-align: center;
    font-size: 13px;
    color: var(--im-text-3);
  }

  :deep(.el-form-item__label) {
    font-size: 13px;
    color: var(--im-text-2);
    padding-bottom: 4px;
  }

  :deep(.el-form-item) {
    margin-bottom: 14px;
  }
}

.field-hint {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--im-text-3);

  &.is-error {
    color: var(--im-danger);
  }
}

.strength {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 6px;
  width: 100%;

  &__bar {
    flex: 1;
    height: 4px;
    border-radius: 2px;
    background: var(--im-divider);
    transition: background 0.2s ease;

    &.is-on.is-level-1 {
      background: var(--im-danger);
    }
    &.is-on.is-level-2 {
      background: var(--im-warning);
    }
    &.is-on.is-level-3 {
      background: var(--im-success);
    }
  }

  &__text {
    flex: 0 0 auto;
    font-size: 12px;
    color: var(--im-text-3);
    margin-left: 4px;
  }
}
</style>
