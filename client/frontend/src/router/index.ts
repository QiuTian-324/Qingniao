import { createRouter, createWebHashHistory, type RouteRecordRaw } from 'vue-router'
import { useUserStore } from '@/stores/user'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/auth/LoginView.vue'),
    meta: { guest: true }
  },
  {
    path: '/register',
    name: 'register',
    component: () => import('@/views/auth/RegisterView.vue'),
    meta: { guest: true }
  },
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    children: [
      { path: '', redirect: '/chat' },
      {
        path: 'chat',
        name: 'chat',
        component: () => import('@/views/chat/ChatHomeView.vue'),
        meta: { title: '消息' }
      },
      {
        path: 'contacts',
        name: 'contacts',
        component: () => import('@/views/contacts/ContactsView.vue'),
        meta: { title: '通讯录' }
      },
      {
        path: 'requests',
        name: 'requests',
        component: () => import('@/views/contacts/FriendRequestsView.vue'),
        meta: { title: '新的朋友' }
      },
      {
        path: 'moments',
        name: 'moments',
        component: () => import('@/views/moments/MomentsView.vue'),
        meta: { title: '朋友圈' }
      },
      {
        path: 'ai',
        name: 'ai',
        component: () => import('@/views/ai/AiChatView.vue'),
        meta: { title: 'AI 助手' }
      }
    ]
  },
  { path: '/:pathMatch(.*)*', redirect: '/chat' }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

router.beforeEach((to) => {
  const user = useUserStore()
  if (!to.meta.guest && !user.isLoggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (to.meta.guest && user.isLoggedIn) {
    return { path: '/chat' }
  }
  return true
})

export default router
