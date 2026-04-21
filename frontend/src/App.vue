<template>
  <div id="app">
    <NavBar v-if="authStore.isAuthenticated" />
    <router-view />
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useNotificationsStore } from '@/stores/notifications'
import { useChatStore } from '@/stores/chat'
import NavBar from '@/components/layout/NavBar.vue'

const authStore = useAuthStore()
const notifStore = useNotificationsStore()
const chatStore = useChatStore()

onMounted(async () => {
  await authStore.fetchCurrentUser()
  if (authStore.isAuthenticated) {
    notifStore.fetchNotifications()
    chatStore.connect()
  }
})
</script>
