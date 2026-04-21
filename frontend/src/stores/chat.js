import { defineStore } from 'pinia'
import { ref } from 'vue'
import { useNotificationsStore } from './notifications'

export const useChatStore = defineStore('chat', () => {
  const socket = ref(null)
  const connected = ref(false)
  const messages = ref({}) // keyed by conversation partner userId
  const unreadMessages = ref({}) // keyed by userId

  function connect() {
    if (socket.value && socket.value.readyState === WebSocket.OPEN) return

    // In Docker (nginx proxy), use relative ws path; in dev use full URL
    const apiUrl = import.meta.env.VITE_API_URL !== undefined && import.meta.env.VITE_API_URL !== ''
      ? import.meta.env.VITE_API_URL
      : (import.meta.env.DEV ? 'http://localhost:8080' : '')
    const wsBase = apiUrl
      ? apiUrl.replace(/^http/, 'ws')
      : `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}`
    const ws = new WebSocket(`${wsBase}/ws`)

    ws.onopen = () => {
      connected.value = true
      // Start ping interval
      ws._pingInterval = setInterval(() => {
        if (ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({ type: 'ping' }))
        }
      }, 30000)
    }

    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data)
        if (msg.type === 'pong') return

        if (msg.type === 'message') {
          const partnerId = msg.sender_id
          if (!messages.value[partnerId]) {
            messages.value[partnerId] = []
          }
          messages.value[partnerId].push(msg)

          // Track unread
          if (!unreadMessages.value[partnerId]) {
            unreadMessages.value[partnerId] = 0
          }
          unreadMessages.value[partnerId]++
        }

        if (msg.type === 'notification') {
          const notifStore = useNotificationsStore()
          notifStore.addNotification({
            id: Date.now().toString(),
            content: msg.content,
            is_read: false,
            created_at: new Date().toISOString()
          })
        }
      } catch (e) {
        console.error('WS message parse error:', e)
      }
    }

    ws.onclose = () => {
      connected.value = false
      clearInterval(ws._pingInterval)
      // Reconnect after 3s
      setTimeout(() => connect(), 3000)
    }

    ws.onerror = (err) => {
      console.error('WebSocket error:', err)
    }

    socket.value = ws
  }

  function disconnect() {
    if (socket.value) {
      clearInterval(socket.value._pingInterval)
      socket.value.close()
      socket.value = null
      connected.value = false
    }
  }

  function sendMessage(receiverId, content) {
    if (!socket.value || socket.value.readyState !== WebSocket.OPEN) {
      console.warn('WebSocket not connected')
      return false
    }
    const msg = {
      type: 'message',
      receiver_id: receiverId,
      content
    }
    socket.value.send(JSON.stringify(msg))
    return true
  }

  function loadMessages(userId, msgs) {
    messages.value[userId] = msgs
  }

  function appendMessage(userId, msg) {
    if (!messages.value[userId]) {
      messages.value[userId] = []
    }
    messages.value[userId].push(msg)
  }

  function clearUnread(userId) {
    unreadMessages.value[userId] = 0
  }

  return {
    socket, connected, messages, unreadMessages,
    connect, disconnect, sendMessage, loadMessages, appendMessage, clearUnread
  }
})
