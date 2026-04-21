<template>
  <div class="page-wrapper">
    <div class="groups-layout">
      <div class="groups-header">
        <h1>Groups</h1>
        <button class="btn btn-primary" @click="showCreateGroup = true">+ Create Group</button>
      </div>

      <div v-if="loading" class="card" style="text-align:center;padding:32px">
        <span class="spinner"></span>
      </div>

      <div v-else-if="groups.length === 0" class="empty-state card">
        <div class="icon">👥</div>
        <h3>No groups yet</h3>
        <p>Create a group or wait for others to create one.</p>
      </div>

      <div v-else class="groups-grid">
        <div v-for="group in groups" :key="group.id" class="group-card card">
          <div class="group-icon">👥</div>
          <h3 class="group-name">{{ group.title }}</h3>
          <p class="group-desc">{{ group.description || 'No description' }}</p>
          <div class="group-meta">
            <span class="meta-item">👤 {{ group.member_count || 0 }} members</span>
          </div>
          <div class="group-actions">
            <router-link :to="`/groups/${group.id}`" class="btn btn-secondary btn-sm">View</router-link>
            <button
              v-if="!group.is_member"
              class="btn btn-primary btn-sm"
              @click="handleJoin(group.id)"
            >Join</button>
            <button
              v-else-if="group.admin_id !== authStore.user?.id"
              class="btn btn-danger btn-sm"
              @click="handleLeave(group.id)"
            >Leave</button>
            <span v-else class="privacy-badge privacy-public">Admin</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Create Group Modal -->
    <div v-if="showCreateGroup" class="modal-overlay" @click.self="showCreateGroup = false">
      <div class="modal card">
        <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:16px">
          <h3>Create Group</h3>
          <button class="btn btn-ghost btn-sm" @click="showCreateGroup = false">✕</button>
        </div>
        <div v-if="createError" class="alert alert-error">{{ createError }}</div>
        <form @submit.prevent="handleCreateGroup">
          <div class="form-group">
            <label class="form-label">Group Name *</label>
            <input v-model="createForm.title" type="text" class="form-input" placeholder="Enter group name" required />
          </div>
          <div class="form-group">
            <label class="form-label">Description</label>
            <textarea v-model="createForm.description" class="form-input" rows="3" placeholder="What is this group about?"></textarea>
          </div>
          <div style="display:flex;gap:8px;justify-content:flex-end">
            <button type="button" class="btn btn-secondary" @click="showCreateGroup = false">Cancel</button>
            <button type="submit" class="btn btn-primary" :disabled="createLoading">
              <span v-if="createLoading" class="spinner"></span>
              <span v-else>Create</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { getAllGroups, createGroup, joinGroup, leaveGroup } from '@/api'

const authStore = useAuthStore()
const groups = ref([])
const loading = ref(true)
const showCreateGroup = ref(false)
const createError = ref('')
const createLoading = ref(false)
const createForm = ref({ title: '', description: '' })

async function fetchGroups() {
  loading.value = true
  try {
    const res = await getAllGroups()
    groups.value = res.data || []
  } catch {
    groups.value = []
  } finally {
    loading.value = false
  }
}

async function handleJoin(groupId) {
  try {
    await joinGroup(groupId)
    await fetchGroups()
  } catch (err) {
    alert(err.response?.data || 'Failed to join group')
  }
}

async function handleLeave(groupId) {
  if (!confirm('Leave this group?')) return
  try {
    await leaveGroup(groupId)
    await fetchGroups()
  } catch (err) {
    alert(err.response?.data || 'Failed to leave group')
  }
}

async function handleCreateGroup() {
  createError.value = ''
  createLoading.value = true
  try {
    await createGroup(createForm.value)
    createForm.value = { title: '', description: '' }
    showCreateGroup.value = false
    await fetchGroups()
  } catch (err) {
    createError.value = err.response?.data || 'Failed to create group'
  } finally {
    createLoading.value = false
  }
}

onMounted(fetchGroups)
</script>

<style scoped>
.page-wrapper {
  padding-top: 72px;
  max-width: 1000px;
  margin: 0 auto;
  padding-left: 16px;
  padding-right: 16px;
  padding-bottom: 32px;
}

.groups-layout { }

.groups-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.groups-header h1 { font-size: 24px; font-weight: 800; }

.groups-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 16px;
}

.group-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.group-icon { font-size: 40px; }
.group-name { font-size: 17px; font-weight: 700; }
.group-desc { font-size: 14px; color: var(--text-secondary); flex: 1; }
.group-meta { display: flex; gap: 8px; flex-wrap: wrap; }
.meta-item { font-size: 13px; color: var(--text-secondary); }
.group-actions { display: flex; gap: 8px; align-items: center; margin-top: 4px; }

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
