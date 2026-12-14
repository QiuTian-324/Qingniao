import { ref } from 'vue'
import { defineStore } from 'pinia'

export const useAppStore = defineStore('app', () => {
  const sidebarCollapsed = ref(false)
  const activeFriendUid = ref('')

  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  function selectFriend(uid: string) {
    activeFriendUid.value = uid
  }

  return { sidebarCollapsed, activeFriendUid, toggleSidebar, selectFriend }
})
