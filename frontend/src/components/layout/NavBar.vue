<template>
  <nav class="navbar">
    <div class="navbar-inner">
      <router-link to="/feed" class="navbar-brand">
        <span class="brand-icon">&#128101;</span>
        <span class="brand-name hide-mobile">SocialNet</span>
      </router-link>

      <div class="navbar-nav">
        <router-link to="/feed" class="nav-link" title="Feed">
          <span class="nav-icon">&#127968;</span>
          <span class="nav-label hide-mobile">Feed</span>
        </router-link>
        <router-link to="/groups" class="nav-link" title="Groups">
          <span class="nav-icon">&#128101;</span>
          <span class="nav-label hide-mobile">Groups</span>
        </router-link>
        <router-link to="/chat" class="nav-link" title="Chat">
          <span class="nav-icon">&#128172;</span>
          <span class="nav-label hide-mobile">Chat</span>
          <span v-if="totalUnread > 0" class="badge">{{ totalUnread }}</span>
        </router-link>
        <router-link to="/notifications" class="nav-link" title="Notifications">
          <span class="nav-icon">&#128276;</span>
          <span class="nav-label hide-mobile">Notifications</span>
          <span v-if="notifStore.unreadCount > 0" class="badge">{{ notifStore.unreadCount }}</span>
        </router-link>
      </div>

      <div class="navbar-user">
        <router-link to="/profile" class="nav-link user-link">
          <div class="avatar avatar-sm" :style="avatarStyle">
            {{ avatarInitials }}
          </div>
          <span class="hide-mobile" style="margin-left:6px;font-weight:600;">{{ authStore.user?.first_name }}</span>
        </router-link>
        <router-link to="/settings" class="nav-link" title="Settings">
          <span class="nav-icon">&#9881;</span>
        </router-link>
        <button class="nav-link logout-btn" @click="handleLogout" title="Logout">
          <span class="nav-icon">&#128682;</span>
        </button>
      </div>
    </div>
  </nav>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useNotificationsStore } from '@/stores/notifications'
import { useChatStore } from '@/stores/chat'

const authStore = useAuthStore()
const notifStore = useNotificationsStore()
const chatStore = useChatStore()
const router = useRouter()

const avatarInitials = computed(() => {
  const u = authStore.user
  if (!u) return '?'
  return `${u.first_name?.[0] || ''}${u.last_name?.[0] || ''}`.toUpperCase()
})

const avatarStyle = computed(() => {
  if (authStore.user?.avatar) {
    return { backgroundImage: `url(${authStore.user.avatar})`, backgroundSize: 'cover' }
  }
  return {}
})

const totalUnread = computed(() => {
  return Object.values(chatStore.unreadMessages).reduce((a, b) => a + b, 0)
})

async function handleLogout() {
  chatStore.disconnect()
  await authStore.logoutUser()
  router.push('/login')
}
</script>

<style scoped>
.navbar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 1000;
  background: var(--surface);
  box-shadow: var(--shadow);
  height: 56px;
}

.navbar-inner {
  max-width: 1200px;
  margin: 0 auto;
  height: 100%;
  display: flex;
  align-items: center;
  padding: 0 16px;
  gap: 8px;
}

.navbar-brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 20px;
  font-weight: 800;
  color: var(--primary);
  text-decoration: none;
  flex-shrink: 0;
}

.brand-icon { font-size: 24px; }
.brand-name { font-size: 18px; }

.navbar-nav {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
}

.navbar-user {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.nav-link {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 8px 12px;
  border-radius: var(--radius);
  color: var(--text-secondary);
  text-decoration: none;
  font-weight: 500;
  font-size: 14px;
  transition: all var(--transition);
  position: relative;
  background: none;
}

.nav-link:hover, .nav-link.router-link-active {
  background: var(--primary-light);
  color: var(--primary);
  text-decoration: none;
}

.nav-icon { font-size: 20px; line-height: 1; }

.user-link { gap: 6px; }

.logout-btn {
  color: var(--text-secondary);
  padding: 8px 12px;
  border-radius: var(--radius);
}

.logout-btn:hover {
  background: var(--danger-light);
  color: var(--danger);
}

.badge {
  position: absolute;
  top: 2px;
  right: 2px;
  min-width: 16px;
  height: 16px;
  font-size: 10px;
}
</style>
