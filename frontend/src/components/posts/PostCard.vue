<template>
  <div class="card post-card">
    <div class="post-header">
      <router-link :to="`/profile/${post.user_id}`" class="post-author">
        <div class="avatar avatar-sm">
          <img v-if="post.avatar" :src="post.avatar" style="width:100%;height:100%;object-fit:cover;border-radius:50%;" />
          <span v-else>{{ authorInitials }}</span>
        </div>
        <div>
          <div class="author-name">{{ post.first_name }} {{ post.last_name }}</div>
          <div class="post-time">{{ formatTime(post.created_at) }}</div>
        </div>
      </router-link>
      <div class="post-meta">
        <span class="privacy-badge" :class="privacyClass">{{ privacyLabel }}</span>
        <button
          v-if="isOwner"
          class="btn btn-ghost btn-sm delete-btn"
          @click="handleDelete"
          title="Delete post"
        >🗑️</button>
      </div>
    </div>

    <div class="post-content">
      <p>{{ post.content }}</p>
      <img v-if="post.image_url" :src="post.image_url" class="post-image" alt="Post image" />
    </div>

    <!-- Actions -->
    <div class="post-actions">
      <button class="action-btn" @click="toggleComments">
        💬 {{ comments.length }} Comment{{ comments.length !== 1 ? 's' : '' }}
      </button>
    </div>

    <!-- Comments Section -->
    <div v-if="showComments" class="comments-section">
      <div v-if="loadingComments" style="padding:8px;text-align:center">
        <span class="spinner" style="width:16px;height:16px;"></span>
      </div>
      <div v-else>
        <div v-if="comments.length === 0" class="no-comments">No comments yet. Be the first!</div>
        <div v-for="comment in comments" :key="comment.id" class="comment-item">
          <div class="avatar" style="width:28px;height:28px;font-size:11px;flex-shrink:0;">
            <span>{{ getCommentInitials(comment) }}</span>
          </div>
          <div class="comment-bubble">
            <span class="comment-author">{{ comment.first_name }} {{ comment.last_name }}</span>
            <span class="comment-text">{{ comment.content }}</span>
          </div>
        </div>
      </div>

      <!-- Add comment -->
      <div class="add-comment">
        <div class="avatar avatar-sm" style="flex-shrink:0">
          <span>{{ currentUserInitials }}</span>
        </div>
        <div class="comment-input-wrap">
          <input
            v-model="commentInput"
            type="text"
            class="comment-input"
            placeholder="Write a comment..."
            @keydown.enter="submitComment"
          />
          <div class="emoji-bar">
            <button v-for="emoji in quickEmojis" :key="emoji" class="emoji-btn" @click="addEmoji(emoji)">{{ emoji }}</button>
          </div>
        </div>
        <button class="btn btn-primary btn-sm" @click="submitComment" :disabled="!commentInput.trim()">Post</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { deletePost, getComments, createComment } from '@/api'
import { useAuthStore } from '@/stores/auth'

const props = defineProps({
  post: { type: Object, required: true },
  currentUserId: { type: String, default: null }
})

const emit = defineEmits(['deleted'])

const authStore = useAuthStore()
const showComments = ref(false)
const comments = ref([])
const loadingComments = ref(false)
const commentInput = ref('')

const quickEmojis = ['😀', '❤️', '👍', '😂', '😮', '😢', '🔥', '🎉']

const isOwner = computed(() => props.post.user_id === props.currentUserId)

const authorInitials = computed(() => {
  return `${props.post.first_name?.[0] || ''}${props.post.last_name?.[0] || ''}`.toUpperCase()
})

const currentUserInitials = computed(() => {
  const u = authStore.user
  if (!u) return '?'
  return `${u.first_name?.[0] || ''}${u.last_name?.[0] || ''}`.toUpperCase()
})

const privacyClass = computed(() => {
  const p = props.post.privacy
  if (p === 'public') return 'privacy-public'
  if (p === 'private') return 'privacy-private'
  return 'privacy-almost_private'
})

const privacyLabel = computed(() => {
  const p = props.post.privacy
  if (p === 'public') return '🌍 Public'
  if (p === 'private') return '🔒 Private'
  return '👥 Friends'
})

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

function getCommentInitials(comment) {
  return `${comment.first_name?.[0] || ''}${comment.last_name?.[0] || ''}`.toUpperCase()
}

function addEmoji(emoji) {
  commentInput.value += emoji
}

async function toggleComments() {
  showComments.value = !showComments.value
  if (showComments.value && comments.value.length === 0) {
    await fetchComments()
  }
}

async function fetchComments() {
  loadingComments.value = true
  try {
    const res = await getComments(props.post.id)
    comments.value = res.data || []
  } catch {
    comments.value = []
  } finally {
    loadingComments.value = false
  }
}

async function submitComment() {
  if (!commentInput.value.trim()) return
  try {
    await createComment({ post_id: props.post.id, content: commentInput.value })
    commentInput.value = ''
    await fetchComments()
  } catch (err) {
    alert(err.response?.data || 'Failed to post comment')
  }
}

async function handleDelete() {
  if (!confirm('Delete this post?')) return
  try {
    await deletePost(props.post.id)
    emit('deleted')
  } catch (err) {
    alert(err.response?.data || 'Failed to delete post')
  }
}
</script>

<style scoped>
.post-card { margin-bottom: 16px; }

.post-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.post-author {
  display: flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;
  color: inherit;
}

.author-name { font-weight: 700; font-size: 15px; color: var(--text); }
.post-time { font-size: 12px; color: var(--text-secondary); }

.post-meta {
  display: flex;
  align-items: center;
  gap: 8px;
}

.delete-btn { color: var(--danger); }
.delete-btn:hover { background: var(--danger-light); }

.post-content p {
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}

.post-image {
  width: 100%;
  border-radius: var(--radius);
  margin-top: 12px;
  max-height: 500px;
  object-fit: cover;
}

.post-actions {
  display: flex;
  gap: 8px;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--border);
}

.action-btn {
  background: none;
  color: var(--text-secondary);
  font-size: 14px;
  font-weight: 600;
  padding: 6px 12px;
  border-radius: var(--radius);
  transition: all var(--transition);
}

.action-btn:hover {
  background: var(--surface-2);
  color: var(--text);
}

.comments-section {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--border);
}

.no-comments {
  font-size: 13px;
  color: var(--text-secondary);
  padding: 8px 0;
}

.comment-item {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
  align-items: flex-start;
}

.comment-bubble {
  background: var(--surface-2);
  border-radius: 18px;
  padding: 8px 12px;
  flex: 1;
}

.comment-author {
  font-weight: 700;
  font-size: 13px;
  margin-right: 6px;
}

.comment-text {
  font-size: 14px;
  color: var(--text);
}

.add-comment {
  display: flex;
  gap: 8px;
  align-items: flex-start;
  margin-top: 8px;
}

.comment-input-wrap {
  flex: 1;
}

.comment-input {
  width: 100%;
  padding: 8px 14px;
  border: 1.5px solid var(--border);
  border-radius: 24px;
  background: var(--surface-2);
  font-size: 14px;
  transition: border-color var(--transition);
}

.comment-input:focus {
  border-color: var(--primary);
  outline: none;
}

.emoji-bar {
  display: flex;
  gap: 4px;
  padding: 4px 0;
}

.emoji-btn {
  background: none;
  font-size: 16px;
  padding: 2px 4px;
  border-radius: 4px;
  transition: background var(--transition);
}

.emoji-btn:hover {
  background: var(--surface-2);
}
</style>
