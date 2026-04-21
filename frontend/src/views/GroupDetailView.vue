<template>
  <div class="page-wrapper">
    <div v-if="loading" class="card" style="text-align:center;padding:48px">
      <span class="spinner"></span>
    </div>

    <div v-else-if="error" class="alert alert-error">{{ error }}</div>

    <template v-else-if="group">
      <!-- Group Header -->
      <div class="card group-header">
        <div class="group-cover"></div>
        <div class="group-info">
          <div class="group-icon-lg">👥</div>
          <div class="group-details">
            <h1>{{ group.title }}</h1>
            <p v-if="group.description" class="group-desc">{{ group.description }}</p>
            <div class="group-meta">
              <span class="meta-item">👤 {{ members.length }} members</span>
              <span class="meta-item">📅 Created {{ formatDate(group.created_at) }}</span>
            </div>
          </div>
          <div class="group-actions">
            <button
              v-if="!isMember"
              class="btn btn-primary"
              @click="handleJoin"
            >Join Group</button>
            <button
              v-else-if="!isAdmin"
              class="btn btn-secondary"
              @click="handleLeave"
            >Leave Group</button>
            <span v-else class="privacy-badge privacy-public">Admin</span>
          </div>
        </div>
      </div>

      <!-- Tabs -->
      <div class="profile-tabs card" style="padding:0;margin-bottom:16px">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          class="tab-btn"
          :class="{ active: activeTab === tab.id }"
          @click="activeTab = tab.id"
        >{{ tab.label }}</button>
      </div>

      <!-- Posts Tab -->
      <div v-if="activeTab === 'posts'">
        <!-- Create post in group (members only) -->
        <div v-if="isMember" class="card create-post">
          <button class="create-post-btn" @click="showCreatePost = true">
            Share something with the group...
          </button>
        </div>

        <div v-if="groupPosts.length === 0" class="empty-state card">
          <div class="icon">📝</div>
          <h3>No posts yet</h3>
          <p v-if="isMember">Be the first to post in this group!</p>
        </div>
        <PostCard
          v-for="post in groupPosts"
          :key="post.id"
          :post="post"
          :currentUserId="authStore.user?.id"
          @deleted="fetchGroupPosts"
        />
      </div>

      <!-- Members Tab -->
      <div v-if="activeTab === 'members'" class="card">
        <h3 style="margin-bottom:16px">Members ({{ members.length }})</h3>
        <div v-if="isAdmin" style="margin-bottom:16px">
          <button class="btn btn-primary btn-sm" @click="showInviteModal = true">+ Invite Members</button>
        </div>
        <div v-for="member in members" :key="member.id" class="user-item">
          <router-link :to="`/profile/${member.id}`" class="avatar avatar-sm" style="text-decoration:none">
            <img v-if="member.avatar" :src="member.avatar" style="width:100%;height:100%;object-fit:cover;border-radius:50%;" />
            <span v-else>{{ getInitials(member) }}</span>
          </router-link>
          <div class="user-item-info">
            <router-link :to="`/profile/${member.id}`" class="user-item-name">
              {{ member.first_name }} {{ member.last_name }}
            </router-link>
            <div v-if="member.id === group.admin_id" class="user-item-sub">Admin</div>
          </div>
        </div>
      </div>

      <!-- Events Tab -->
      <div v-if="activeTab === 'events'">
        <div v-if="isAdmin" class="card" style="margin-bottom:16px">
          <button class="btn btn-primary" @click="showCreateEvent = true">+ Create Event</button>
        </div>

        <div v-if="events.length === 0" class="empty-state card">
          <div class="icon">📅</div>
          <h3>No events yet</h3>
        </div>

        <div v-for="event in events" :key="event.id" class="card event-card">
          <div class="event-date-badge">
            <span class="event-month">{{ formatEventMonth(event.event_date) }}</span>
            <span class="event-day">{{ formatEventDay(event.event_date) }}</span>
          </div>
          <div class="event-info">
            <h3>{{ event.name }}</h3>
            <p v-if="event.description">{{ event.description }}</p>
            <span class="meta-item">🕐 {{ formatEventTime(event.event_date) }}</span>
          </div>
          <div class="event-rsvp">
            <button
              class="btn btn-sm"
              :class="event.my_rsvp === 'going' ? 'btn-success' : 'btn-secondary'"
              @click="handleRsvp(event.id, 'going')"
            >✅ Going</button>
            <button
              class="btn btn-sm"
              :class="event.my_rsvp === 'not_going' ? 'btn-danger' : 'btn-secondary'"
              @click="handleRsvp(event.id, 'not_going')"
            >❌ Not Going</button>
            <button
              v-if="isAdmin"
              class="btn btn-danger btn-sm"
              @click="handleDeleteEvent(event.id)"
            >🗑️</button>
          </div>
        </div>
      </div>

      <!-- Chat Tab -->
      <div v-if="activeTab === 'chat'" class="card group-chat">
        <div v-if="!isMember" class="empty-state">
          <div class="icon">🔒</div>
          <h3>Members only</h3>
          <p>Join the group to participate in chat.</p>
        </div>
        <template v-else>
          <div class="chat-messages" ref="chatContainer">
            <div v-if="chatMessages.length === 0" class="empty-state" style="padding:24px 0">
              <p>No messages yet. Start the conversation!</p>
            </div>
            <div
              v-for="msg in chatMessages"
              :key="msg.id"
              class="chat-message"
              :class="{ 'own-message': msg.sender_id === authStore.user?.id }"
            >
              <div class="avatar avatar-sm">
                <span>{{ msg.sender_id?.[0]?.toUpperCase() }}</span>
              </div>
              <div class="message-bubble">
                <div class="message-content">{{ msg.content }}</div>
                <div class="message-time">{{ formatTime(msg.created_at) }}</div>
              </div>
            </div>
          </div>
          <div class="chat-input-area">
            <input
              v-model="chatInput"
              type="text"
              class="form-input"
              placeholder="Type a message..."
              @keydown.enter="sendGroupMessage"
            />
            <button class="btn btn-primary" @click="sendGroupMessage">Send</button>
          </div>
        </template>
      </div>
    </template>

    <!-- Create Post Modal -->
    <div v-if="showCreatePost" class="modal-overlay" @click.self="showCreatePost = false">
      <div class="modal card">
        <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:16px">
          <h3>Post in {{ group?.title }}</h3>
          <button class="btn btn-ghost btn-sm" @click="showCreatePost = false">✕</button>
        </div>
        <div v-if="postError" class="alert alert-error">{{ postError }}</div>
        <form @submit.prevent="handleCreatePost">
          <div class="form-group">
            <textarea v-model="postForm.content" class="form-input" placeholder="Share something..." rows="4" required></textarea>
          </div>
          <div class="form-group">
            <label class="form-label">Image URL (optional)</label>
            <input v-model="postForm.image_url" type="url" class="form-input" placeholder="https://..." />
          </div>
          <div style="display:flex;gap:8px;justify-content:flex-end">
            <button type="button" class="btn btn-secondary" @click="showCreatePost = false">Cancel</button>
            <button type="submit" class="btn btn-primary" :disabled="postLoading">
              <span v-if="postLoading" class="spinner"></span>
              <span v-else>Post</span>
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Invite Members Modal -->
    <div v-if="showInviteModal" class="modal-overlay" @click.self="showInviteModal = false">
      <div class="modal card">
        <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:16px">
          <h3>Invite Members</h3>
          <button class="btn btn-ghost btn-sm" @click="showInviteModal = false">✕</button>
        </div>
        <div v-if="inviteError" class="alert alert-error">{{ inviteError }}</div>
        <div v-if="inviteSuccess" class="alert alert-success">{{ inviteSuccess }}</div>
        <div class="form-group">
          <label class="form-label">User ID to Invite</label>
          <input v-model="inviteUserId" type="text" class="form-input" placeholder="Enter user ID" />
        </div>
        <div style="display:flex;gap:8px;justify-content:flex-end">
          <button type="button" class="btn btn-secondary" @click="showInviteModal = false">Cancel</button>
          <button class="btn btn-primary" @click="handleInvite" :disabled="!inviteUserId.trim()">Send Invite</button>
        </div>
      </div>
    </div>

    <!-- Create Event Modal -->
    <div v-if="showCreateEvent" class="modal-overlay" @click.self="showCreateEvent = false">
      <div class="modal card">
        <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:16px">
          <h3>Create Event</h3>
          <button class="btn btn-ghost btn-sm" @click="showCreateEvent = false">✕</button>
        </div>
        <div v-if="eventError" class="alert alert-error">{{ eventError }}</div>
        <form @submit.prevent="handleCreateEvent">
          <div class="form-group">
            <label class="form-label">Event Name *</label>
            <input v-model="eventForm.name" type="text" class="form-input" required />
          </div>
          <div class="form-group">
            <label class="form-label">Description</label>
            <textarea v-model="eventForm.description" class="form-input" rows="2"></textarea>
          </div>
          <div class="form-group">
            <label class="form-label">Date & Time *</label>
            <input v-model="eventForm.event_date" type="datetime-local" class="form-input" required />
          </div>
          <div style="display:flex;gap:8px;justify-content:flex-end">
            <button type="button" class="btn btn-secondary" @click="showCreateEvent = false">Cancel</button>
            <button type="submit" class="btn btn-primary" :disabled="eventLoading">
              <span v-if="eventLoading" class="spinner"></span>
              <span v-else>Create</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import {
  getGroupDetails, getGroupMembers, joinGroup, leaveGroup,
  createPost, getGroupEvents, createEvent, deleteEvent,
  getMessages, sendMessage, rsvpEvent, inviteToGroup
} from '@/api'
import PostCard from '@/components/posts/PostCard.vue'

const route = useRoute()
const authStore = useAuthStore()
const groupId = computed(() => route.params.id)

const group = ref(null)
const members = ref([])
const groupPosts = ref([])
const events = ref([])
const chatMessages = ref([])
const loading = ref(true)
const error = ref('')
const activeTab = ref('posts')
const chatInput = ref('')
const chatContainer = ref(null)

const showCreatePost = ref(false)
const postError = ref('')
const postLoading = ref(false)
const postForm = ref({ content: '', image_url: '' })

const showCreateEvent = ref(false)
const eventError = ref('')
const eventLoading = ref(false)
const eventForm = ref({ name: '', description: '', event_date: '' })

const showInviteModal = ref(false)
const inviteUserId = ref('')
const inviteError = ref('')
const inviteSuccess = ref('')

const tabs = [
  { id: 'posts', label: '📝 Posts' },
  { id: 'members', label: '👥 Members' },
  { id: 'events', label: '📅 Events' },
  { id: 'chat', label: '💬 Chat' }
]

const isMember = computed(() => {
  if (!group.value || !authStore.user) return false
  return members.value.some(m => m.id === authStore.user.id)
})

const isAdmin = computed(() => {
  return group.value?.admin_id === authStore.user?.id
})

function getInitials(user) {
  return `${user.first_name?.[0] || ''}${user.last_name?.[0] || ''}`.toUpperCase()
}

function formatDate(dateStr) {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleDateString()
}

function formatEventMonth(dateStr) {
  return new Date(dateStr).toLocaleString('default', { month: 'short' }).toUpperCase()
}

function formatEventDay(dateStr) {
  return new Date(dateStr).getDate()
}

function formatEventTime(dateStr) {
  return new Date(dateStr).toLocaleString()
}

function formatTime(dateStr) {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  const now = new Date()
  const diff = now - date
  if (diff < 60000) return 'Just now'
  if (diff < 3600000) return `${Math.floor(diff / 60000)}m ago`
  if (diff < 86400000) return `${Math.floor(diff / 3600000)}h ago`
  return date.toLocaleDateString()
}

async function fetchGroupDetails() {
  loading.value = true
  error.value = ''
  try {
    const [groupRes, membersRes] = await Promise.all([
      getGroupDetails(groupId.value),
      getGroupMembers(groupId.value)
    ])
    group.value = groupRes.data.group || groupRes.data
    members.value = membersRes.data || []
    groupPosts.value = groupRes.data.posts || []
  } catch (err) {
    error.value = err.response?.data || 'Failed to load group'
  } finally {
    loading.value = false
  }
}

async function fetchGroupPosts() {
  try {
    const res = await getGroupDetails(groupId.value)
    groupPosts.value = res.data.posts || []
  } catch { }
}

async function fetchEvents() {
  try {
    const res = await getGroupEvents(groupId.value)
    events.value = res.data || []
  } catch {
    events.value = []
  }
}

async function fetchChatMessages() {
  try {
    const res = await getMessages(groupId.value)
    chatMessages.value = res.data || []
    await nextTick()
    scrollToBottom()
  } catch {
    chatMessages.value = []
  }
}

function scrollToBottom() {
  if (chatContainer.value) {
    chatContainer.value.scrollTop = chatContainer.value.scrollHeight
  }
}

async function handleJoin() {
  try {
    await joinGroup(groupId.value)
    await fetchGroupDetails()
  } catch (err) {
    alert(err.response?.data || 'Failed to join group')
  }
}

async function handleLeave() {
  if (!confirm('Leave this group?')) return
  try {
    await leaveGroup(groupId.value)
    await fetchGroupDetails()
  } catch (err) {
    alert(err.response?.data || 'Failed to leave group')
  }
}

async function handleCreatePost() {
  postError.value = ''
  postLoading.value = true
  try {
    const payload = {
      content: postForm.value.content,
      privacy: 'public',
      group_id: groupId.value
    }
    if (postForm.value.image_url) payload.image_url = postForm.value.image_url
    await createPost(payload)
    postForm.value = { content: '', image_url: '' }
    showCreatePost.value = false
    await fetchGroupPosts()
  } catch (err) {
    postError.value = err.response?.data || 'Failed to create post'
  } finally {
    postLoading.value = false
  }
}

async function handleCreateEvent() {
  eventError.value = ''
  eventLoading.value = true
  try {
    const payload = {
      group_id: groupId.value,
      name: eventForm.value.name,
      description: eventForm.value.description,
      event_date: eventForm.value.event_date.replace('T', ' ') + ':00'
    }
    await createEvent(payload)
    eventForm.value = { name: '', description: '', event_date: '' }
    showCreateEvent.value = false
    await fetchEvents()
  } catch (err) {
    eventError.value = err.response?.data || 'Failed to create event'
  } finally {
    eventLoading.value = false
  }
}

async function handleRsvp(eventId, status) {
  try {
    await rsvpEvent(eventId, status)
    // Update local state
    const event = events.value.find(e => e.id === eventId)
    if (event) event.my_rsvp = status
  } catch (err) {
    alert(err.response?.data || 'Failed to RSVP')
  }
}

async function handleInvite() {
  inviteError.value = ''
  inviteSuccess.value = ''
  try {
    await inviteToGroup({ group_id: groupId.value, user_id: inviteUserId.value })
    inviteSuccess.value = 'Invitation sent!'
    inviteUserId.value = ''
    setTimeout(() => { showInviteModal.value = false; inviteSuccess.value = '' }, 1500)
  } catch (err) {
    inviteError.value = err.response?.data || 'Failed to send invitation'
  }
}

async function handleDeleteEvent(eventId) {
  if (!confirm('Delete this event?')) return
  try {
    await deleteEvent(eventId)
    await fetchEvents()
  } catch (err) {
    alert(err.response?.data || 'Failed to delete event')
  }
}

async function sendGroupMessage() {
  if (!chatInput.value.trim()) return
  try {
    await sendMessage({ receiver_id: groupId.value, content: chatInput.value })
    chatInput.value = ''
    await fetchChatMessages()
  } catch (err) {
    alert(err.response?.data || 'Failed to send message')
  }
}

onMounted(async () => {
  await fetchGroupDetails()
  await Promise.all([fetchEvents(), fetchChatMessages()])
})
</script>

<style scoped>
.page-wrapper {
  padding-top: 72px;
  max-width: 900px;
  margin: 0 auto;
  padding-left: 16px;
  padding-right: 16px;
  padding-bottom: 32px;
}

.group-header { padding: 0; overflow: hidden; }

.group-cover {
  height: 160px;
  background: linear-gradient(135deg, #42b883 0%, var(--primary) 100%);
}

.group-info {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 16px 24px 20px;
  flex-wrap: wrap;
}

.group-icon-lg { font-size: 56px; margin-top: -28px; }
.group-details { flex: 1; min-width: 200px; }
.group-details h1 { font-size: 22px; font-weight: 800; margin-bottom: 4px; }
.group-desc { color: var(--text-secondary); font-size: 14px; margin-bottom: 8px; }
.group-meta { display: flex; gap: 12px; flex-wrap: wrap; }
.meta-item { font-size: 13px; color: var(--text-secondary); }
.group-actions { display: flex; gap: 8px; align-items: center; padding-top: 8px; }

.profile-tabs {
  display: flex;
  border-radius: var(--radius-lg);
  overflow: hidden;
}

.tab-btn {
  flex: 1;
  padding: 14px;
  background: none;
  font-weight: 600;
  font-size: 14px;
  color: var(--text-secondary);
  border-bottom: 3px solid transparent;
  transition: all var(--transition);
}

.tab-btn:hover { background: var(--surface-2); color: var(--text); }
.tab-btn.active { color: var(--primary); border-bottom-color: var(--primary); }

.create-post { margin-bottom: 16px; }
.create-post-btn {
  width: 100%;
  text-align: left;
  padding: 10px 16px;
  background: var(--surface-2);
  border: 1.5px solid var(--border);
  border-radius: 24px;
  color: var(--text-secondary);
  font-size: 15px;
  transition: all var(--transition);
}
.create-post-btn:hover { background: var(--border); }

.event-card { display: flex; align-items: center; gap: 16px; }
.event-date-badge {
  display: flex;
  flex-direction: column;
  align-items: center;
  background: var(--primary-light);
  border-radius: var(--radius);
  padding: 8px 14px;
  flex-shrink: 0;
}
.event-month { font-size: 11px; font-weight: 700; color: var(--primary); text-transform: uppercase; }
.event-day { font-size: 24px; font-weight: 800; color: var(--primary); line-height: 1; }
.event-info { flex: 1; }
.event-info h3 { font-size: 16px; font-weight: 700; margin-bottom: 4px; }
.event-info p { font-size: 14px; color: var(--text-secondary); margin-bottom: 4px; }
.event-rsvp { display: flex; gap: 6px; align-items: center; flex-shrink: 0; }

.group-chat { display: flex; flex-direction: column; height: 500px; padding: 0; }
.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.chat-message {
  display: flex;
  gap: 8px;
  align-items: flex-end;
}

.chat-message.own-message {
  flex-direction: row-reverse;
}

.message-bubble {
  max-width: 70%;
}

.message-content {
  background: var(--surface-2);
  border-radius: 18px;
  padding: 8px 14px;
  font-size: 14px;
  word-break: break-word;
}

.own-message .message-content {
  background: var(--primary);
  color: white;
}

.message-time {
  font-size: 11px;
  color: var(--text-light);
  margin-top: 2px;
  padding: 0 4px;
}

.own-message .message-time {
  text-align: right;
}

.chat-input-area {
  display: flex;
  gap: 8px;
  padding: 12px 16px;
  border-top: 1px solid var(--border);
}

.chat-input-area .form-input {
  flex: 1;
  border-radius: 24px;
}

.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 2000;
  padding: 16px;
}

.modal {
  width: 100%;
  max-width: 480px;
}

.modal h3 { font-size: 20px; font-weight: 700; }
</style>
