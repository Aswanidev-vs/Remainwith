<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppShell from '../layouts/AppShell.vue'
import { useAuthStore } from '../stores/auth'

const email = ref('')
const password = ref('')
const showPassword = ref(false)
const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

async function submit() {
  await auth.login(email.value, password.value)
  const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/dashboard'
  router.push(redirect)
}
</script>

<template>
  <AppShell>
    <div class="auth-page">
      <div class="auth-card">
        <p class="eyebrow" style="margin-bottom:var(--space-3)">Welcome back</p>
        <h1 class="auth-card__title">Sign in</h1>
        <p class="auth-card__lead">Return to your conversations and rooms.</p>

        <p v-if="auth.error" class="form-error" role="alert" style="margin-bottom:var(--space-4)">{{ auth.error }}</p>

        <form class="stack" @submit.prevent="submit" novalidate>
          <div class="field">
            <label for="login-email">Email</label>
            <input id="login-email" v-model="email" type="email" autocomplete="email" required inputmode="email" placeholder="you@example.com" />
          </div>
          <div class="field">
            <label for="login-password">Password</label>
            <div class="password-wrap">
              <input
                id="login-password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                autocomplete="current-password"
                required
                placeholder="Your password"
              />
              <button
                type="button"
                class="password-toggle"
                :aria-label="showPassword ? 'Hide password' : 'Show password'"
                :aria-pressed="showPassword"
                @click="showPassword = !showPassword"
              >
                {{ showPassword ? 'Hide' : 'Show' }}
              </button>
            </div>
          </div>
          <button class="btn btn-primary btn-block" type="submit" :disabled="auth.loading">
            {{ auth.loading ? 'Signing in…' : 'Sign in' }}
          </button>
        </form>

        <p class="auth-card__footer">
          No account? <RouterLink to="/signup">Create one</RouterLink>
        </p>
      </div>
    </div>
  </AppShell>
</template>
