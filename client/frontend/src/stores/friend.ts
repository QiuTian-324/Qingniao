import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import * as friendApi from '@/api/friend'
import type {
  BlockedItem,
  FriendGroup,
  FriendItem,
  FriendRequestItem,
  RequestStatus
} from '@/types'

const PAGE_SIZE = 20
const DEFAULT_GROUP = '我的好友'

export const useFriendStore = defineStore('friend', () => {
  const friends = ref<FriendItem[]>([])
  const groups = ref<FriendGroup[]>([])
  const total = ref(0)
  const loading = ref(false)

  const pendingCount = ref(0)

  const received = ref<FriendRequestItem[]>([])
  const sent = ref<FriendRequestItem[]>([])
  const receivedTotal = ref(0)
  const sentTotal = ref(0)
  const requestLoading = ref(false)
  const receivedPage = ref(1)
  const sentPage = ref(1)

  const blocked = ref<BlockedItem[]>([])
  const blockedLoading = ref(false)

  const groupedFriends = computed(() => {
    const map = new Map<string, FriendItem[]>()
    for (const f of friends.value) {
      const key = f.groupName || DEFAULT_GROUP
      if (!map.has(key)) map.set(key, [])
      map.get(key)!.push(f)
    }
    return Array.from(map.entries()).map(([name, list]) => ({ name, list }))
  })

  async function loadFriends() {
    loading.value = true
    try {
      const data = await friendApi.fetchFriends()
      friends.value = data.list
      groups.value = data.groups
      total.value = data.total
    } finally {
      loading.value = false
    }
  }

  async function loadUnread() {
    try {
      const data = await friendApi.fetchUnread()
      pendingCount.value = data.pendingReceived
    } catch {
      // 静默失败，红点不影响主流程
    }
  }

  // 加载申请列表：不传 append 时从第 1 页重载；append=true 时追加下一页。
  async function loadRequests(
    type: 'received' | 'sent',
    status: RequestStatus | '' = '',
    append = false
  ) {
    requestLoading.value = true
    try {
      const currentPage = type === 'received' ? receivedPage.value : sentPage.value
      const page = append ? currentPage + 1 : 1
      const data = await friendApi.fetchFriendRequests({
        type,
        status: status === '' ? undefined : String(status),
        page,
        pageSize: PAGE_SIZE
      })
      if (type === 'received') {
        received.value = append ? [...received.value, ...data.list] : data.list
        receivedTotal.value = data.total
        receivedPage.value = page
      } else {
        sent.value = append ? [...sent.value, ...data.list] : data.list
        sentTotal.value = data.total
        sentPage.value = page
      }
      return data
    } finally {
      requestLoading.value = false
    }
  }

  function hasMore(type: 'received' | 'sent') {
    return type === 'received'
      ? received.value.length < receivedTotal.value
      : sent.value.length < sentTotal.value
  }

  async function sendRequest(payload: { toUid: string; message?: string; remark?: string }) {
    const res = await friendApi.sendFriendRequest(payload)
    await loadRequests('sent')
    return res
  }

  async function accept(id: number, remark?: string, groupName?: string) {
    await friendApi.acceptFriendRequest(id, { remark, groupName })
    await Promise.all([loadFriends(), loadRequests('received'), loadUnread()])
  }

  async function reject(id: number) {
    await friendApi.rejectFriendRequest(id)
    await Promise.all([loadRequests('received'), loadUnread()])
  }

  async function cancel(id: number) {
    await friendApi.cancelFriendRequest(id)
    await loadRequests('sent')
  }

  async function batchAccept(ids: number[]) {
    const res = await friendApi.batchAcceptFriendRequests(ids)
    await Promise.all([loadFriends(), loadRequests('received'), loadUnread()])
    return res
  }

  async function removeFriend(uid: string) {
    await friendApi.deleteFriend(uid)
    await loadFriends()
  }

  async function updateFriend(
    uid: string,
    payload: { remark?: string; groupName?: string; isStar?: boolean }
  ) {
    await friendApi.updateFriend(uid, payload)
    await loadFriends()
  }

  // ---- 分组 ----

  async function loadGroups() {
    const data = await friendApi.fetchGroups()
    groups.value = data.groups
    return data
  }

  async function addGroup(name: string) {
    await friendApi.createGroup(name)
    await Promise.all([loadGroups(), loadFriends()])
  }

  async function editGroup(oldName: string, newName: string) {
    await friendApi.renameGroup(oldName, newName)
    await Promise.all([loadGroups(), loadFriends()])
  }

  async function removeGroup(name: string) {
    await friendApi.deleteGroup(name)
    await Promise.all([loadGroups(), loadFriends()])
  }

  async function moveFriends(uids: string[], groupName: string) {
    const res = await friendApi.moveFriends(uids, groupName)
    await loadFriends()
    return res
  }

  // ---- 黑名单 ----

  async function loadBlocked() {
    blockedLoading.value = true
    try {
      const data = await friendApi.fetchBlocked()
      blocked.value = data.list
      return data
    } finally {
      blockedLoading.value = false
    }
  }

  async function block(uid: string) {
    await friendApi.blockFriend(uid)
    await Promise.all([loadFriends(), loadBlocked()])
  }

  async function unblock(uid: string) {
    await friendApi.unblockFriend(uid)
    await Promise.all([loadBlocked()])
  }

  function reset() {
    friends.value = []
    groups.value = []
    total.value = 0
    pendingCount.value = 0
    received.value = []
    sent.value = []
    receivedTotal.value = 0
    sentTotal.value = 0
    receivedPage.value = 1
    sentPage.value = 1
    blocked.value = []
  }

  return {
    friends,
    groups,
    total,
    loading,
    pendingCount,
    received,
    sent,
    receivedTotal,
    sentTotal,
    requestLoading,
    receivedPage,
    sentPage,
    blocked,
    blockedLoading,
    groupedFriends,
    loadFriends,
    loadUnread,
    loadRequests,
    hasMore,
    sendRequest,
    accept,
    reject,
    cancel,
    batchAccept,
    removeFriend,
    updateFriend,
    loadGroups,
    addGroup,
    editGroup,
    removeGroup,
    moveFriends,
    loadBlocked,
    block,
    unblock,
    reset
  }
})
