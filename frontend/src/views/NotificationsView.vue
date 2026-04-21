<template>
  <div class="page-wrapper">
    <div class="notif-page">
      <div class="notif-header">
        <h1>Notifications</h1>
        <button
          v-if="notifStore.unreadCount > 0"
          class="btn btn-secondary btn-sm"
          @click="notifStore.markAllRead()"
        >Mark all as read</button>
      </div>

      <div v-if="notifStore.notifications.length === 0" class="empty-state card">
        <div class="icon">🔔</div>
        <h3>No notifications yet</h3>
        <p>You'll see notifications here when something happens.</p>
      </div>

      <div class="card" v-else style="padding:0;overflow:hidden">
        <div
          v-for="notif in notifStore.notifications"
          :key="notif.id"
          class="notif-item"
          :class="{ unread: !notif.is_read }"
          @click="handleNotifClick(notif)"
        >
          <div class="notif-icon">
            {{ getNotifIcon(notif.content) }}
          </div>
          <div class="notif-body">
            <p class="notif-content">{{ notif.content }}</p>
            <span class="notif-time">{{ formatTime(notif.created_at) }}</span>
          </div>
          <div v-if="!notif.is_read" class="unread-dot"></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useNotificationsStore } from '@/stores/notifications'

const notifStore = useNotificationsStore()

function formatTime(dateStr) {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  const now = new Date()
  const diff = now - date
  if (diff < 60000) return 'Just now'
  if (diff < 3600000) return `${Math.floor(diff / 60000)}m ago`
  if (diff < 86400000) return `${Math.floor(diff / 3600000)}h ago`
  if (diff < 604800000) return `${Math.floor(diff / 86400000)}d ago`
  return date.toLocaleDateString()
}

function getNotifIcon(content) {
  if (!content) return '🔔'
  const c = content.toLowerCase()
  if (c.includes('follow request')) return '👤'
  if (c.includes('follow')) return '✅'
  if (c.includes('message')) return '💬'
  if (c.includes('group')) return '👥'
  if (c.includes('post')) return '📝'
  return '🔔'
}

async function handleNotifClick(notif) {
  if (!notif.is_read) {
    await notifStore.markRead(notif.id)
  }
}

onMounted(() => {
  notifStore.fetchNotifications()
})
</script>

<style scoped>
.page-wrapper {
  padding-top: 72px;
  max-width: 700px;
  margin: 0 auto;
  padding-left: 16px;
  padding-right: 16px;
  padding-bottom: 32px;
}

.notif-page { }

.notif-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.notif-header h1 { font-size: 24px; font-weight: 800; }

.notif-item {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 14px 20px;
  cursor: pointer;
  transition: background var(--transition);
  border-bottom: 1px solid var(--border);
}

.notif-item:last-child { border-bottom: none; }

.notif-item:hover { background: var(--surface-2); }

.notif-item.unread { background: var(--primary-light); }
.notif-item.unread:hover { background: #d8e9fd; }

.notif-icon { font-size: 28px; flex-shrink: 0; }

.notif-body { flex: 1; }
.notif-content { font-size: 15px; color: var(--text); margin-bottom: 2px; }
.notif-time { font-size: 12px; color: var(--text-secondary); }

.unread-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: var(--primary);
  flex-shrink: 0;
}
</style>
