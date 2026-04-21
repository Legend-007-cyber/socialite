<template>
  <div class="page-wrapper">
    <div class="profile-page">
      <!-- Loading -->
      <div v-if="loading" class="card" style="text-align:center;padding:48px">
        <span class="spinner"></span>
      </div>

      <!-- Error -->
      <div v-else-if="error" class="alert alert-error">{{ error }}</div>

      <!-- Profile Content -->
      <template v-else-if="profile">
        <!-- Cover / Header -->
        <div class="profile-header card">
          <div class="profile-cover"></div>
          <div class="profile-info">
            <div class="avatar avatar-xl profile-avatar">
              <img v-if="profile.avatar" :src="profile.avatar" :alt="fullName" style="width:100%;height:100%;object-fit:cover;border-radius:50%;" />
              <span v-else>{{ initials }}</span>
            </div>
            <div class="profile-details">
              <h1 class="profile-name">{{ fullName }}</h1>
              <p v-if="profile.nickname" class="profile-nickname">@{{ profile.nickname }}</p>
              <div class="profile-meta">
                <span class="privacy-badge" :class="profile.is_public ? 'privacy-public' : 'privacy-private'">
                  {{ profile.is_public ? '🌍 Public' : '🔒 Private' }}
                </span>
                <span v-if="profile.date_of_birth" class="meta-item">🎂 {{ formatDate(profile.date_of_birth) }}</span>
              </div>
              <p v-if="profile.about_me" class="profile-bio">{{ profile.about_me }}</p>
            </div>
            <div class="profile-actions">
              <!-- Own profile -->
              <template v-if="isOwnProfile">
                <button class="btn btn-secondary" @click="showEditModal = true">✏️ Edit Profile</button>
              </template>
              <!-- Other user profile -->
              <template v-else>
                <button v-if="!isFollowing && !hasPendingRequest" class="btn btn-primary" @click="handleFollow">
                  ➕ Follow
                </button>
                <button v-else-if="hasPendingRequest" class="btn btn-secondary" disabled>
                  ⏳ Request Sent
                </button>
                <button v-else class="btn btn-secondary" @click="handleUnfollow">
                  ✓ Following
                </button>
                <router-link :to="`/chat/${profile.id}`" class="btn btn-secondary">
                  💬 Message
                </router-link>
              </template>
            </div>
          </div>

          <!-- Stats -->
          <div class="profile-stats">
            <div class="stat-item" @click="activeTab = 'followers'" style="cursor:pointer">
              <span class="stat-count">{{ followers.length }}</span>
              <span class="stat-label">Followers</span>
            </div>
            <div class="stat-item" @click="activeTab = 'following'" style="cursor:pointer">
              <span class="stat-count">{{ following.length }}</span>
              <span class="stat-label">Following</span>
            </div>
          </div>
        </div>

        <!-- Tabs -->
        <div class="profile-tabs card" style="padding:0">
          <button
            v-for="tab in tabs"
            :key="tab.id"
            class="tab-btn"
            :class="{ active: activeTab === tab.id }"
            @click="activeTab = tab.id"
          >
            {{ tab.label }}
          </button>
        </div>

        <!-- Tab Content -->
        <div v-if="activeTab === 'posts'">
          <div v-if="!canViewPosts" class="card empty-state">
            <div class="icon">🔒</div>
            <h3>Private Profile</h3>
            <p>Follow this user to see their posts.</p>
          </div>
          <template v-else>
            <div v-if="posts.length === 0" class="empty-state">
              <div class="icon">📝</div>
              <h3>No posts yet</h3>
            </div>
            <PostCard
              v-for="post in posts"
              :key="post.id"
              :post="post"
              :currentUserId="authStore.user?.id"
              @deleted="fetchPosts"
            />
          </template>
        </div>

        <div v-if="activeTab === 'followers'" class="card">
          <h3 style="margin-bottom:16px">Followers</h3>
          <div v-if="followers.length === 0" class="empty-state" style="padding:24px 0">
            <p>No followers yet.</p>
          </div>
          <div v-for="user in followers" :key="user.id" class="user-item">
            <router-link :to="`/profile/${user.id}`" class="avatar avatar-sm" style="text-decoration:none">
              <img v-if="user.avatar" :src="user.avatar" style="width:100%;height:100%;object-fit:cover;border-radius:50%;" />
              <span v-else>{{ getInitials(user) }}</span>
            </router-link>
            <div class="user-item-info">
              <router-link :to="`/profile/${user.id}`" class="user-item-name">
                {{ user.first_name }} {{ user.last_name }}
              </router-link>
            </div>
            <!-- Follow request responses (own profile) -->
            <template v-if="isOwnProfile && pendingRequests.find(r => r.sender_id === user.id)">
              <button class="btn btn-success btn-sm" @click="respondRequest(pendingRequests.find(r => r.sender_id === user.id).id, 'accept')">Accept</button>
              <button class="btn btn-danger btn-sm" @click="respondRequest(pendingRequests.find(r => r.sender_id === user.id).id, 'reject')">Reject</button>
            </template>
          </div>

          <!-- Pending follow requests (own profile) -->
          <template v-if="isOwnProfile && pendingRequests.length > 0">
            <hr class="divider" />
            <h4 style="margin-bottom:12px;color:var(--text-secondary)">Pending Follow Requests</h4>
            <div v-for="req in pendingRequests" :key="req.id" class="user-item">
              <router-link :to="`/profile/${req.sender_id}`" class="avatar avatar-sm" style="text-decoration:none">
                <span>?</span>
              </router-link>
              <div class="user-item-info">
                <span class="user-item-name">{{ req.sender_id }}</span>
              </div>
              <button class="btn btn-success btn-sm" @click="respondRequest(req.id, 'accept')">Accept</button>
              <button class="btn btn-danger btn-sm" @click="respondRequest(req.id, 'reject')">Reject</button>
            </div>
          </template>
        </div>

        <div v-if="activeTab === 'following'" class="card">
          <h3 style="margin-bottom:16px">Following</h3>
          <div v-if="following.length === 0" class="empty-state" style="padding:24px 0">
            <p>Not following anyone yet.</p>
          </div>
          <div v-for="user in following" :key="user.id" class="user-item">
            <router-link :to="`/profile/${user.id}`" class="avatar avatar-sm" style="text-decoration:none">
              <img v-if="user.avatar" :src="user.avatar" style="width:100%;height:100%;object-fit:cover;border-radius:50%;" />
              <span v-else>{{ getInitials(user) }}</span>
            </router-link>
            <div class="user-item-info">
              <router-link :to="`/profile/${user.id}`" class="user-item-name">
                {{ user.first_name }} {{ user.last_name }}
              </router-link>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Edit Profile Modal -->
    <div v-if="showEditModal" class="modal-overlay" @click.self="showEditModal = false">
      <div class="modal card">
        <h3>Edit Profile</h3>
        <div v-if="editError" class="alert alert-error">{{ editError }}</div>
        <div v-if="editSuccess" class="alert alert-success">{{ editSuccess }}</div>
        <form @submit.prevent="saveProfile">
          <div class="form-group">
            <label class="form-label">Nickname</label>
            <input v-model="editForm.nickname" type="text" class="form-input" />
          </div>
          <div class="form-group">
            <label class="form-label">About Me</label>
            <textarea v-model="editForm.about_me" class="form-input" rows="3"></textarea>
          </div>
          <div class="form-group">
            <label class="form-label">Avatar URL</label>
            <input v-model="editForm.avatar" type="url" class="form-input" />
          </div>
          <div style="display:flex;gap:8px;justify-content:flex-end">
            <button type="button" class="btn btn-secondary" @click="showEditModal = false">Cancel</button>
            <button type="submit" class="btn btn-primary" :disabled="editLoading">
              <span v-if="editLoading" class="spinner"></span>
              <span v-else>Save</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import {
  getProfile, updateProfile,
  getFollowers, getFollowing,
  sendFollowRequest, unfollowUser, respondToFollowRequest,
  getMyPosts
} from '@/api'
import PostCard from '@/components/posts/PostCard.vue'

const route = useRoute()
const authStore = useAuthStore()

const profile = ref(null)
const loading = ref(true)
const error = ref('')
const followers = ref([])
const following = ref([])
const posts = ref([])
const pendingRequests = ref([])
const isFollowing = ref(false)
const hasPendingRequest = ref(false)
const activeTab = ref('posts')
const showEditModal = ref(false)
const editError = ref('')
const editSuccess = ref('')
const editLoading = ref(false)
const editForm = ref({ nickname: '', about_me: '', avatar: '' })

const tabs = [
  { id: 'posts', label: '📝 Posts' },
  { id: 'followers', label: '👥 Followers' },
  { id: 'following', label: '➡️ Following' }
]

const profileId = computed(() => route.params.id || null)
const isOwnProfile = computed(() => !profileId.value || profileId.value === authStore.user?.id)

const fullName = computed(() => {
  if (!profile.value) return ''
  return `${profile.value.first_name} ${profile.value.last_name}`
})

const initials = computed(() => {
  if (!profile.value) return '?'
  return `${profile.value.first_name?.[0] || ''}${profile.value.last_name?.[0] || ''}`.toUpperCase()
})

const canViewPosts = computed(() => {
  if (!profile.value) return false
  if (isOwnProfile.value) return true
  if (profile.value.is_public) return true
  return isFollowing.value
})

function getInitials(user) {
  return `${user.first_name?.[0] || ''}${user.last_name?.[0] || ''}`.toUpperCase()
}

function formatDate(dateStr) {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleDateString()
}

async function fetchProfile() {
  loading.value = true
  error.value = ''
  try {
    const res = await getProfile(profileId.value)
    profile.value = res.data
    editForm.value = {
      nickname: profile.value.nickname || '',
      about_me: profile.value.about_me || '',
      avatar: profile.value.avatar || ''
    }
  } catch (err) {
    error.value = err.response?.data || 'Failed to load profile'
  } finally {
    loading.value = false
  }
}

async function fetchFollowers() {
  try {
    const res = await getFollowers(profileId.value)
    followers.value = res.data || []
    if (!isOwnProfile.value) {
      isFollowing.value = followers.value.some(f => f.id === authStore.user?.id)
    }
  } catch { followers.value = [] }
}

async function fetchFollowing() {
  try {
    const res = await getFollowing(profileId.value)
    following.value = res.data || []
  } catch { following.value = [] }
}

async function fetchPosts() {
  try {
    const res = await getMyPosts()
    posts.value = res.data || []
  } catch { posts.value = [] }
}

async function handleFollow() {
  try {
    const res = await sendFollowRequest(profile.value.id)
    if (res.data?.message === 'Now following user') {
      isFollowing.value = true
      await fetchFollowers()
    } else {
      hasPendingRequest.value = true
    }
  } catch (err) {
    alert(err.response?.data || 'Failed to send follow request')
  }
}

async function handleUnfollow() {
  try {
    await unfollowUser(profile.value.id)
    isFollowing.value = false
    await fetchFollowers()
  } catch (err) {
    alert(err.response?.data || 'Failed to unfollow')
  }
}

async function respondRequest(requestId, action) {
  try {
    await respondToFollowRequest(requestId, action)
    await fetchFollowers()
    pendingRequests.value = pendingRequests.value.filter(r => r.id !== requestId)
  } catch (err) {
    alert(err.response?.data || 'Failed to respond to request')
  }
}

async function saveProfile() {
  editError.value = ''
  editSuccess.value = ''
  editLoading.value = true
  try {
    await updateProfile(editForm.value)
    editSuccess.value = 'Profile updated!'
    await fetchProfile()
    setTimeout(() => { showEditModal.value = false; editSuccess.value = '' }, 1500)
  } catch (err) {
    editError.value = err.response?.data || 'Failed to update profile'
  } finally {
    editLoading.value = false
  }
}

onMounted(async () => {
  await fetchProfile()
  await Promise.all([fetchFollowers(), fetchFollowing(), fetchPosts()])
})

watch(() => route.params.id, async () => {
  await fetchProfile()
  await Promise.all([fetchFollowers(), fetchFollowing(), fetchPosts()])
})
</script>

<style scoped>
.page-wrapper {
  padding-top: 72px;
  max-width: 800px;
  margin: 0 auto;
  padding-left: 16px;
  padding-right: 16px;
  padding-bottom: 32px;
}

.profile-header { padding: 0; overflow: hidden; }

.profile-cover {
  height: 200px;
  background: linear-gradient(135deg, var(--primary) 0%, #42b883 100%);
}

.profile-info {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 0 24px 20px;
  flex-wrap: wrap;
}

.profile-avatar {
  margin-top: -40px;
  border: 4px solid white;
  box-shadow: var(--shadow-md);
}

.profile-details { flex: 1; min-width: 200px; padding-top: 8px; }

.profile-name { font-size: 24px; font-weight: 800; margin-bottom: 4px; }
.profile-nickname { color: var(--text-secondary); margin-bottom: 8px; }
.profile-meta { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin-bottom: 8px; }
.meta-item { font-size: 13px; color: var(--text-secondary); }
.profile-bio { color: var(--text-secondary); font-size: 14px; }

.profile-actions { display: flex; gap: 8px; align-items: center; padding-top: 12px; flex-wrap: wrap; }

.profile-stats {
  display: flex;
  border-top: 1px solid var(--border);
  padding: 12px 24px;
  gap: 32px;
}

.stat-item { display: flex; flex-direction: column; align-items: center; }
.stat-count { font-size: 20px; font-weight: 700; color: var(--text); }
.stat-label { font-size: 13px; color: var(--text-secondary); }

.profile-tabs {
  display: flex;
  border-radius: var(--radius-lg);
  overflow: hidden;
  margin-bottom: 16px;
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

.modal h3 { font-size: 20px; font-weight: 700; margin-bottom: 16px; }
</style>
