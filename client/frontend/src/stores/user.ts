import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import * as authApi from '@/api/auth'
import type { LoginPayload, RegisterPayload } from '@/api/auth'
import { clearTokens, getAccessToken } from '@/api/request'
import * as userApi from '@/api/user'
import type { UpdateProfilePayload } from '@/api/user'
import { saveTokens } from '@/api/request'
import type { AuthResp, UserMe } from '@/types'

export const useUserStore = defineStore('user', () => {
  const accessToken = ref(getAccessToken())
  const profile = ref<UserMe | null>(null)
  const loadingProfile = ref(false)

  const isLoggedIn = computed(() => !!accessToken.value)
  const displayName = computed(() => profile.value?.nickname || profile.value?.username || '')
  const uid = computed(() => profile.value?.uid || '')

  function applyAuth(data: AuthResp) {
    accessToken.value = data.accessToken
    saveTokens(data.accessToken, data.refreshToken)
    profile.value = data.user
  }

  async function login(payload: LoginPayload) {
    const data = await authApi.login(payload)
    applyAuth(data)
    return data
  }

  async function register(payload: RegisterPayload) {
    const data = await authApi.register(payload)
    applyAuth(data)
    return data
  }

  async function ensureProfile(force = false) {
    if (!accessToken.value) return null
    if (profile.value && !force) return profile.value
    loadingProfile.value = true
    try {
      profile.value = await authApi.fetchMe()
      return profile.value
    } finally {
      loadingProfile.value = false
    }
  }

  async function saveProfile(payload: UpdateProfilePayload) {
    profile.value = await userApi.updateProfile(payload)
    return profile.value
  }

  async function changePassword(payload: {
    oldPassword: string
    newPassword: string
    confirmPassword: string
  }) {
    await userApi.changePassword(payload)
  }

  function reset() {
    clearTokens()
    accessToken.value = ''
    profile.value = null
  }

  async function logout() {
    try {
      await authApi.logout()
    } catch {
      // 服务端不可达也要让本地退出
    } finally {
      reset()
    }
  }

  return {
    accessToken,
    profile,
    loadingProfile,
    isLoggedIn,
    displayName,
    uid,
    login,
    register,
    ensureProfile,
    saveProfile,
    changePassword,
    reset,
    logout
  }
})
