<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppShell from '../layouts/AppShell.vue'
import { useAuthStore } from '../stores/auth'

const name = ref('')
const email = ref('')
const password = ref('')
const showPassword = ref(false)
const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

async function submit() {
  await auth.signup(name.value, email.value, password.value)
  const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/dashboard'
  router.push(redirect)
}
</script>

<template>
  <AppShell>
    <div class="auth-page">
      <div class="auth-card">
        <p class="eyebrow" style="margin-bottom:var(--space-3)">Get started</p>
        <h1 class="auth-card__title">Create your account</h1>
        <p class="auth-card__lead">A calmer place for conversations, rooms, and calls is taking shape.</p>

        <p v-if="auth.error" class="form-error" role="alert" style="margin-bottom:var(--space-4)">{{ auth.error }}</p>

        <form class="stack" @submit.prevent="submit" novalidate>
          <div class="field">
            <label for="signup-name">Name</label>
            <input id="signup-name" v-model="name" type="text" autocomplete="name" required placeholder="Your name" />
          </div>
          <div class="field">
            <label for="signup-email">Email</label>
            <input id="signup-email" v-model="email" type="email" autocomplete="email" required inputmode="email" placeholder="you@example.com" />
          </div>
          <div class="field">
            <label for="signup-password">Password</label>
            <div class="password-wrap">
              <input
                id="signup-password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                autocomplete="new-password"
                required
                minlength="8"
                placeholder="At least 8 characters"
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
            <p class="field-hint">Use at least 8 characters.</p>
          </div>
          <button class="btn btn-primary btn-block" type="submit" :disabled="auth.loading">
            {{ auth.loading ? 'Creating account…' : 'Create account' }}
          </button>
        </form>

        <p class="auth-card__footer">
          Already have an account? <RouterLink to="/login">Sign in</RouterLink>
        </p>
      </div>
    </div>
  </AppShell>
</template>
