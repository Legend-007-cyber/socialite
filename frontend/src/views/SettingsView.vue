<template>
  <div class="page-wrapper">
    <div class="settings-page">
      <h1>Settings</h1>

      <!-- Change Password -->
      <div class="card settings-section">
        <h2>🔑 Change Password</h2>
        <div v-if="pwError" class="alert alert-error">{{ pwError }}</div>
        <div v-if="pwSuccess" class="alert alert-success">{{ pwSuccess }}</div>
        <form @submit.prevent="handleChangePassword">
          <div class="form-group">
            <label class="form-label">Current Password</label>
            <input v-model="pwForm.old_password" type="password" class="form-input" required />
          </div>
          <div class="form-group">
            <label class="form-label">New Password</label>
            <input v-model="pwForm.new_password" type="password" class="form-input" minlength="6" required />
          </div>
          <button type="submit" class="btn btn-primary" :disabled="pwLoading">
            <span v-if="pwLoading" class="spinner"></span>
            <span v-else>Update Password</span>
          </button>
        </form>
      </div>

      <!-- Privacy Settings -->
      <div class="card settings-section">
        <h2>🔒 Privacy</h2>
        <p class="section-desc">
          Your profile is currently
          <strong>{{ authStore.user?.is_public ? 'Public' : 'Private' }}</strong>.
          {{ authStore.user?.is_public
            ? 'Anyone can follow you and see your posts.'
            : 'Only approved followers can see your posts.' }}
        </p>
        <div v-if="privacyError" class="alert alert-error">{{ privacyError }}</div>
        <div v-if="privacySuccess" class="alert alert-success">{{ privacySuccess }}</div>
        <button class="btn" :class="authStore.user?.is_public ? 'btn-secondary' : 'btn-primary'" @click="handleTogglePrivacy" :disabled="privacyLoading">
          <span v-if="privacyLoading" class="spinner"></span>
          <span v-else>{{ authStore.user?.is_public ? '🔒 Make Private' : '🌍 Make Public' }}</span>
        </button>
      </div>

      <!-- Danger Zone -->
      <div class="card settings-section danger-zone">
        <h2>⚠️ Danger Zone</h2>
        <p class="section-desc">
          Deactivating your account will permanently remove all your data. This action cannot be undone.
        </p>
        <div v-if="deactivateError" class="alert alert-error">{{ deactivateError }}</div>
        <button class="btn btn-danger" @click="handleDeactivate" :disabled="deactivateLoading">
          <span v-if="deactivateLoading" class="spinner"></span>
          <span v-else>Deactivate Account</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useChatStore } from '@/stores/chat'
import { changePassword, togglePrivacy, deactivateAccount } from '@/api'

const authStore = useAuthStore()
const chatStore = useChatStore()
const router = useRouter()

// Password
const pwForm = ref({ old_password: '', new_password: '' })
const pwError = ref('')
const pwSuccess = ref('')
const pwLoading = ref(false)

// Privacy
const privacyError = ref('')
const privacySuccess = ref('')
const privacyLoading = ref(false)

// Deactivate
const deactivateError = ref('')
const deactivateLoading = ref(false)

async function handleChangePassword() {
  pwError.value = ''
  pwSuccess.value = ''
  pwLoading.value = true
  try {
    await changePassword(pwForm.value)
    pwSuccess.value = 'Password updated successfully!'
    pwForm.value = { old_password: '', new_password: '' }
  } catch (err) {
    pwError.value = err.response?.data || 'Failed to update password'
  } finally {
    pwLoading.value = false
  }
}

async function handleTogglePrivacy() {
  privacyError.value = ''
  privacySuccess.value = ''
  privacyLoading.value = true
  try {
    await togglePrivacy()
    // Update local user state
    if (authStore.user) {
      authStore.user.is_public = !authStore.user.is_public
    }
    privacySuccess.value = `Profile is now ${authStore.user?.is_public ? 'public' : 'private'}.`
  } catch (err) {
    privacyError.value = err.response?.data || 'Failed to update privacy'
  } finally {
    privacyLoading.value = false
  }
}

async function handleDeactivate() {
  if (!confirm('Are you sure you want to deactivate your account? This cannot be undone.')) return
  if (!confirm('This will permanently delete all your data. Continue?')) return

  deactivateError.value = ''
  deactivateLoading.value = true
  try {
    await deactivateAccount()
    chatStore.disconnect()
    authStore.user = null
    authStore.isAuthenticated = false
    router.push('/login')
  } catch (err) {
    deactivateError.value = err.response?.data || 'Failed to deactivate account'
  } finally {
    deactivateLoading.value = false
  }
}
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

.settings-page h1 {
  font-size: 24px;
  font-weight: 800;
  margin-bottom: 20px;
}

.settings-section h2 {
  font-size: 18px;
  font-weight: 700;
  margin-bottom: 12px;
}

.section-desc {
  color: var(--text-secondary);
  font-size: 14px;
  margin-bottom: 16px;
  line-height: 1.6;
}

.danger-zone {
  border: 2px solid #ffcdd2;
}

.danger-zone h2 { color: var(--danger); }
</style>
