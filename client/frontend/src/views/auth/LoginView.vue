<template>
  <div class="auth-page">
    <AuthBrand />

    <section class="auth-panel">
      <div class="auth-panel__box">
        <header class="auth-panel__head">
          <h2>登录</h2>
          <p>使用你的工作账号继续</p>
        </header>

        <el-form
          ref="formRef"
          :model="form"
          :rules="rules"
          label-position="top"
          size="large"
          @submit.prevent="submit"
        >
          <el-form-item label="账号" prop="account">
            <el-input
              v-model="form.account"
              placeholder="用户名 / 邮箱 / 手机号"
              :prefix-icon="User"
              autocomplete="username"
              clearable
            />
          </el-form-item>

          <el-form-item label="密码" prop="password">
            <el-input
              v-model="form.password"
              type="password"
              placeholder="请输入密码"
              :prefix-icon="Lock"
              show-password
              autocomplete="current-password"
              @keyup.enter="submit"
            />
          </el-form-item>

          <el-form-item v-if="captcha.required" label="验证码" prop="captchaCode">
            <div class="captcha-row">
              <el-input
                v-model="form.captchaCode"
                placeholder="请输入右侧验证码"
                maxlength="6"
                @keyup.enter="submit"
              />
              <button type="button" class="captcha-img" @click="loadCaptcha">
                <img v-if="captcha.image" :src="captcha.image" alt="验证码" />
                <span v-else>加载中…</span>
              </button>
            </div>
          </el-form-item>

          <div class="auth-panel__row">
            <el-checkbox v-model="rememberMe">记住账号</el-checkbox>
            <el-button link type="primary" @click="captcha.required = !captcha.required">
              登录遇到问题？
            </el-button>
          </div>

          <el-button
            type="primary"
            class="auth-panel__submit"
            :loading="loading"
            native-type="submit"
            @click="submit"
          >
            登录
          </el-button>
        </el-form>

        <p class="auth-panel__switch">
          还没有账号？
          <router-link to="/register">立即注册</router-link>
        </p>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Lock, User } from '@element-plus/icons-vue'
import AuthBrand from '@/components/AuthBrand.vue'
import { useUserStore } from '@/stores/user'
import { fetchCaptcha } from '@/api/auth'
import { ApiError } from '@/api/request'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const REMEMBER_KEY = 'im.rememberAccount'

const formRef = ref<FormInstance>()
const loading = ref(false)
const rememberMe = ref(false)

const form = reactive({
  account: '',
  password: '',
  captchaCode: ''
})

const captcha = reactive({
  required: false,
  id: '',
  image: ''
})

const rules: FormRules = {
  account: [{ required: true, message: '请输入账号', trigger: 'change' }],
  password: [{ required: true, message: '请输入密码', trigger: 'change' }],
  captchaCode: [
    {
      validator: (_r, value: string, cb) => {
        if (captcha.required && !value) {
          cb(new Error('请输入验证码'))
          return
        }
        cb()
      },
      trigger: 'change'
    }
  ]
}

async function loadCaptcha() {
  try {
    const data = await fetchCaptcha()
    captcha.id = data.captchaId
    captcha.image = data.image
    form.captchaCode = ''
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function submit() {
  if (loading.value) return
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    await userStore.login({
      account: form.account.trim(),
      password: form.password,
      captchaId: captcha.required ? captcha.id : '',
      captchaCode: captcha.required ? form.captchaCode : '',
      rememberMe: rememberMe.value
    })

    if (rememberMe.value) {
      localStorage.setItem(REMEMBER_KEY, form.account.trim())
    } else {
      localStorage.removeItem(REMEMBER_KEY)
    }

    ElMessage.success('欢迎回来')
    const redirect = (route.query.redirect as string) || '/chat'
    router.replace(redirect)
  } catch (e) {
    const err = e as ApiError
    // 触发验证码或已被锁定时，自动把验证码拉出来
    if (err.code === 20005 || err.code === 20004) {
      captcha.required = true
      await loadCaptcha()
    }
    ElMessage.error(err.message || '登录失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  const saved = localStorage.getItem(REMEMBER_KEY)
  if (saved) {
    form.account = saved
    rememberMe.value = true
  }
})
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
  padding: 40px;

  &__box {
    width: 100%;
    max-width: 360px;
  }

  &__head {
    margin-bottom: 28px;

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

  &__row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin: 4px 0 20px;
  }

  &__submit {
    width: 100%;
    height: 44px;
    font-size: 15px;
  }

  &__switch {
    margin: 20px 0 0;
    text-align: center;
    font-size: 13px;
    color: var(--im-text-3);
  }

  :deep(.el-form-item__label) {
    font-size: 13px;
    color: var(--im-text-2);
    padding-bottom: 6px;
  }

  :deep(.el-form-item) {
    margin-bottom: 16px;
  }

  :deep(.el-input__wrapper) {
    padding: 2px 12px;
  }
}

.captcha-row {
  display: flex;
  gap: 10px;
  width: 100%;
}

.captcha-img {
  flex: 0 0 120px;
  height: 40px;
  padding: 0;
  border: 1px solid var(--im-border);
  border-radius: var(--im-radius-sm);
  background: var(--im-bg-hover);
  cursor: pointer;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }

  span {
    font-size: 12px;
    color: var(--im-text-3);
  }
}
</style>
