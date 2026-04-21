import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { getNotifications, markNotificationRead, markAllNotificationsRead } from '@/api'

export const useNotificationsStore = defineStore('notifications', () => {
  const notifications = ref([])

  const unreadCount = computed(() =>
    notifications.value.filter(n => !n.is_read).length
  )

  async function fetchNotifications() {
    try {
      const res = await getNotifications()
      notifications.value = res.data || []
    } catch {
      notifications.value = []
    }
  }

  async function markRead(id) {
    await markNotificationRead(id)
    const notif = notifications.value.find(n => n.id === id)
    if (notif) notif.is_read = true
  }

  async function markAllRead() {
    await markAllNotificationsRead()
    notifications.value.forEach(n => { n.is_read = true })
  }

  function addNotification(notif) {
    notifications.value.unshift(notif)
  }

  return { notifications, unreadCount, fetchNotifications, markRead, markAllRead, addNotification }
})
