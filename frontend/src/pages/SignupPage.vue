<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import AppShell from '../layouts/AppShell.vue'
import { useAuthStore } from '../stores/auth'

const name = ref('')
const email = ref('')
const password = ref('')
const auth = useAuthStore()
const router = useRouter()

async function submit() {
  await auth.signup(name.value, email.value, password.value)
  router.push('/dashboard')
}
</script>

<template>
  <AppShell>
    <div class="card stack" style="max-width:480px; margin:0 auto;">
      <h1 style="margin:0">Create account</h1>
      <p v-if="auth.error" style="color:var(--danger); margin:0">{{ auth.error }}</p>
      <form class="stack" @submit.prevent="submit">
        <div><label>Name</label><input v-model="name" required autocomplete="name" /></div>
        <div><label>Email</label><input v-model="email" type="email" required autocomplete="email" /></div>
        <div><label>Password</label><input v-model="password" type="password" required autocomplete="new-password" minlength="8" /></div>
        <button class="btn btn-primary" type="submit" :disabled="auth.loading">{{ auth.loading ? 'Creating...' : 'Create account' }}</button>
      </form>
      <p class="muted" style="margin:0">Have an account? <RouterLink to="/login">Sign in</RouterLink></p>
    </div>
  </AppShell>
</template>
