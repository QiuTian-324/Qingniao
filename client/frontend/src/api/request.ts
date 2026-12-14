import axios, { type AxiosRequestConfig } from 'axios'

const ACCESS_KEY = 'im.accessToken'
const REFRESH_KEY = 'im.refreshToken'

const BASE_URL = import.meta.env.VITE_API_BASE || '/api/v1'

export class ApiError extends Error {
  code: number
  constructor(code: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.code = code
  }
}

export function getAccessToken(): string {
  return localStorage.getItem(ACCESS_KEY) || ''
}

export function getRefreshToken(): string {
  return localStorage.getItem(REFRESH_KEY) || ''
}

export function saveTokens(accessToken: string, refreshToken: string): void {
  localStorage.setItem(ACCESS_KEY, accessToken)
  localStorage.setItem(REFRESH_KEY, refreshToken)
}

export function clearTokens(): void {
  localStorage.removeItem(ACCESS_KEY)
  localStorage.removeItem(REFRESH_KEY)
}

let unauthorizedHandler: (() => void) | null = null

/** 由 main.ts 注入跳转逻辑，避免 request 与 router 循环依赖 */
export function onUnauthorized(fn: () => void): void {
  unauthorizedHandler = fn
}

const http = axios.create({
  baseURL: BASE_URL,
  timeout: 15000,
  headers: { 'Content-Type': 'application/json' }
})

http.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 并发 401 时只刷新一次，其余请求复用同一个 Promise
let refreshPromise: Promise<boolean> | null = null

function refreshTokenOnce(): Promise<boolean> {
  if (refreshPromise) return refreshPromise
  const rt = getRefreshToken()
  if (!rt) return Promise.resolve(false)

  refreshPromise = axios
    .post(`${BASE_URL}/auth/refresh`, { refreshToken: rt }, { timeout: 10000 })
    .then((res) => {
      const body = res.data
      if (body?.code === 0 && body.data?.accessToken && body.data?.refreshToken) {
        saveTokens(body.data.accessToken, body.data.refreshToken)
        return true
      }
      return false
    })
    .catch(() => false)
    .finally(() => {
      setTimeout(() => {
        refreshPromise = null
      }, 0)
    })

  return refreshPromise
}

function statusMessage(status: number): string {
  switch (status) {
    case 400:
      return '请求参数有误'
    case 401:
      return '登录已失效，请重新登录'
    case 403:
      return '没有操作权限'
    case 404:
      return '请求的资源不存在'
    case 429:
      return '操作太频繁，请稍后再试'
    case 500:
      return '服务器开小差了，请稍后再试'
    default:
      return `请求失败（${status}）`
  }
}

http.interceptors.response.use(
  (resp) => {
    const body = resp.data
    if (body && typeof body.code === 'number') {
      if (body.code !== 0) {
        return Promise.reject(new ApiError(body.code, body.message || '请求失败'))
      }
      return body.data
    }
    return body
  },
  async (error) => {
    const response = error?.response
    const config = error?.config as (AxiosRequestConfig & { _retried?: boolean }) | undefined

    if (!response) {
      return Promise.reject(new ApiError(-1, '无法连接服务端，请确认后端已启动'))
    }

    const body = response.data
    const code: number = body?.code ?? response.status
    const message: string = body?.message || statusMessage(response.status)

    if (response.status === 401 && config && !config._retried) {
      const ok = await refreshTokenOnce()
      if (ok) {
        config._retried = true
        config.headers = config.headers ?? {}
        ;(config.headers as Record<string, string>).Authorization = `Bearer ${getAccessToken()}`
        return http.request(config)
      }
      clearTokens()
      unauthorizedHandler?.()
    }

    return Promise.reject(new ApiError(code, message))
  }
)

export const api = {
  get<T>(url: string, params?: Record<string, unknown>): Promise<T> {
    return http.get(url, { params }) as unknown as Promise<T>
  },
  post<T>(url: string, data?: unknown): Promise<T> {
    return http.post(url, data) as unknown as Promise<T>
  },
  put<T>(url: string, data?: unknown): Promise<T> {
    return http.put(url, data) as unknown as Promise<T>
  },
  del<T>(url: string): Promise<T> {
    return http.delete(url) as unknown as Promise<T>
  },
  upload<T>(url: string, formData: FormData): Promise<T> {
    return http.post(url, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
      timeout: 120000
    }) as unknown as Promise<T>
  }
}

export default http
