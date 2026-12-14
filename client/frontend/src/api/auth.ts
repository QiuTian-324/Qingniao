import { api } from './request'
import type { AuthResp, CaptchaResp, TokenPair, UserMe } from '@/types'

export interface RegisterPayload {
  username: string
  nickname: string
  password: string
  confirmPassword: string
  email?: string
}

export interface LoginPayload {
  account: string
  password: string
  captchaId?: string
  captchaCode?: string
  rememberMe?: boolean
}

export function fetchCaptcha() {
  return api.get<CaptchaResp>('/auth/captcha')
}

export function register(payload: RegisterPayload) {
  return api.post<AuthResp>('/auth/register', payload)
}

export function login(payload: LoginPayload) {
  return api.post<AuthResp>('/auth/login', payload)
}

export function refreshToken(refreshToken: string) {
  return api.post<TokenPair>('/auth/refresh', { refreshToken })
}

export function logout() {
  return api.post<null>('/auth/logout')
}

export function checkUsername(username: string) {
  return api.get<{ available: boolean; reason: string }>('/auth/username-available', { username })
}

export function fetchMe() {
  return api.get<UserMe>('/users/me')
}
