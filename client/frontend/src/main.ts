import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import 'element-plus/dist/index.css'
import './styles/index.scss'

import App from './App.vue'
import router from './router'
import { onUnauthorized } from './api/request'
import { useUserStore } from './stores/user'
import { useFriendStore } from './stores/friend'
import { useChatStore } from './stores/chat'

const seen = new Set<string>()

// 桌面端没有控制台，把致命错误直接渲染到页面上，便于定位与反馈
function showFatal(tag: string, err: unknown) {
  const text = (err as Error)?.stack || (err as Error)?.message || String(err)
  if (seen.has(text)) return
  seen.add(text)

  const box = document.createElement('div')
  box.style.cssText =
    'position:fixed;left:0;right:0;bottom:0;max-height:45%;overflow:auto;background:#fff2f0;' +
    'color:#c0392b;font:12px/1.6 monospace;padding:10px 14px;z-index:99999;white-space:pre-wrap;' +
    'border-top:1px solid #ffccc7'
  box.textContent = `[${tag}] ${text}`
  document.body.appendChild(box)
}

const app = createApp(App)

app.config.errorHandler = (err, _instance, info) => {
  showFatal(`Vue:${info}`, err)
}

window.addEventListener('error', (e) => {
  showFatal('window.error', e.error || e.message)
})

window.addEventListener('unhandledrejection', (e) => {
  showFatal('unhandledrejection', e.reason)
})

for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component as never)
}

const pinia = createPinia()
app.use(pinia)
app.use(router)
app.use(ElementPlus, { locale: zhCn })

router.onError((err) => {
  showFatal('router', err)
})

const userStore = useUserStore(pinia)
const friendStore = useFriendStore(pinia)
const chatStore = useChatStore(pinia)

onUnauthorized(() => {
  userStore.reset()
  friendStore.reset()
  chatStore.reset()
  const current = router.currentRoute.value
  if (current.path !== '/login') {
    router.replace({ path: '/login', query: { redirect: current.fullPath } })
  }
})

app.mount('#app')
