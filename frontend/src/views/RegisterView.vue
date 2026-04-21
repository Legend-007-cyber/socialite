<template>
  <div class="auth-page">
    <div class="auth-container">
      <div class="auth-brand">
        <span class="brand-icon">&#128101;</span>
        <h1>SocialNet</h1>
        <p>Create a new account. It's free!</p>
      </div>

      <div class="auth-card card">
        <h2>Create Account</h2>
        <div v-if="error" class="alert alert-error">{{ error }}</div>
        <div v-if="success" class="alert alert-success">{{ success }}</div>

        <form @submit.prevent="handleRegister">
          <div class="form-row">
            <div class="form-group">
              <label class="form-label">First Name *</label>
              <input v-model="form.first_name" type="text" class="form-input" placeholder="First name" required />
            </div>
            <div class="form-group">
              <label class="form-label">Last Name *</label>
              <input v-model="form.last_name" type="text" class="form-input" placeholder="Last name" required />
            </div>
          </div>

          <div class="form-group">
            <label class="form-label">Email *</label>
            <input v-model="form.email" type="email" class="form-input" placeholder="Enter your email" required />
          </div>

          <div class="form-group">
            <label class="form-label">Password *</label>
            <input v-model="form.password" type="password" class="form-input" placeholder="At least 6 characters" required minlength="6" />
          </div>

          <div class="form-group">
            <label class="form-label">Date of Birth *</label>
            <input v-model="form.date_of_birth" type="date" class="form-input" required />
          </div>

          <div class="form-group">
            <label class="form-label">Nickname (optional)</label>
            <input v-model="form.nickname" type="text" class="form-input" placeholder="Your nickname" />
          </div>

          <div class="form-group">
            <label class="form-label">About Me (optional)</label>
            <textarea v-model="form.about_me" class="form-input" placeholder="Tell us about yourself..." rows="3"></textarea>
          </div>

          <div class="form-group">
            <label class="form-label">Avatar URL (optional)</label>
            <input v-model="form.avatar" type="url" class="form-input" placeholder="https://..." />
          </div>

          <div class="form-group">
            <label class="form-label">Profile Privacy</label>
            <select v-model="form.is_public" class="form-input">
              <option :value="true">Public</option>
              <option :value="false">Private</option>
            </select>
          </div>

          <button type="submit" class="btn btn-primary btn-block btn-lg" :disabled="loading">
            <span v-if="loading" class="spinner"></span>
            <span v-else>Create Account</span>
          </button>
        </form>

        <hr class="divider" />
        <p class="auth-switch">
          Already have an account?
          <router-link to="/login">Log In</router-link>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const router = useRouter()

const form = ref({
  first_name: '',
  last_name: '',
  email: '',
  password: '',
  date_of_birth: '',
  nickname: '',
  about_me: '',
  avatar: '',
  is_public: true
})

const error = ref('')
const success = ref('')
const loading = ref(false)

async function handleRegister() {
  error.value = ''
  success.value = ''
  loading.value = true
  try {
    await authStore.registerUser(form.value)
    success.value = 'Account created! Redirecting to login...'
    setTimeout(() => router.push('/login'), 1500)
  } catch (err) {
    error.value = err.response?.data || 'Registration failed. Please try again.'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  background: var(--bg);
  padding: 24px 16px;
}

.auth-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 24px;
  width: 100%;
  max-width: 480px;
}

.auth-brand {
  text-align: center;
}

.brand-icon {
  font-size: 48px;
  display: block;
  margin-bottom: 8px;
}

.auth-brand h1 {
  font-size: 32px;
  font-weight: 900;
  color: var(--primary);
  margin-bottom: 6px;
}

.auth-brand p {
  color: var(--text-secondary);
}

.auth-card {
  width: 100%;
}

.auth-card h2 {
  font-size: 22px;
  font-weight: 700;
  margin-bottom: 20px;
  color: var(--text);
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.auth-switch {
  text-align: center;
  color: var(--text-secondary);
  font-size: 14px;
}
</style>
