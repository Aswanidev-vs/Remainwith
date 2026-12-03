<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import BrandMark from '../components/BrandMark.vue'
import ThemeToggle from '../components/ThemeToggle.vue'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const route = useRoute()
const menuOpen = ref(false)

function closeMenu() { menuOpen.value = false }
function toggleMenu() { menuOpen.value = !menuOpen.value }

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') closeMenu()
}

watch(() => route.fullPath, closeMenu)

onMounted(() => document.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown))

async function handleLogout() {
  await auth.logout()
  closeMenu()
}
</script>

<template>
  <div class="app-shell">
    <a class="skip-link" href="#main-content">Skip to content</a>
    <header class="app-header">
      <div class="container app-header__inner">
        <RouterLink class="brand" to="/" aria-label="Remainwith home">
          <BrandMark />
          <span>Remainwith</span>
        </RouterLink>

        <nav v-if="auth.user" class="app-nav app-nav--desktop" aria-label="Primary">
          <RouterLink to="/dashboard">Dashboard</RouterLink>
          <RouterLink to="/journal">Journal</RouterLink>
          <RouterLink to="/groups">Groups</RouterLink>
          <RouterLink to="/call">Calls</RouterLink>
          <RouterLink to="/settings">Settings</RouterLink>
        </nav>

        <div class="app-header__actions">
          <ThemeToggle />
          <template v-if="auth.user">
            <span class="btn btn-ghost btn-sm btn--desktop" aria-label="Signed in user">{{ auth.user.name }}</span>
            <button class="btn btn-secondary btn-sm btn--desktop" type="button" @click="handleLogout">Sign out</button>
          </template>
          <template v-else>
            <RouterLink class="btn btn-ghost btn-sm btn--desktop" to="/login">Sign in</RouterLink>
            <RouterLink class="btn btn-primary btn-sm btn--desktop" to="/signup">Get started</RouterLink>
          </template>
          <button
            class="icon-btn mobile-menu-btn"
            type="button"
            :aria-expanded="menuOpen ? 'true' : 'false'"
            aria-controls="mobile-nav"
            :aria-label="menuOpen ? 'Close menu' : 'Open menu'"
            @click="toggleMenu"
          >
            <svg v-if="menuOpen" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" aria-hidden="true">
              <path d="M6 6l12 12M18 6 6 18" />
            </svg>
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" aria-hidden="true">
              <path d="M4 7h16M4 12h16M4 17h16" />
            </svg>
          </button>
        </div>
      </div>

      <nav id="mobile-nav" class="mobile-nav" :class="{ 'is-open': menuOpen }" aria-label="Mobile primary">
        <template v-if="auth.user">
          <RouterLink to="/dashboard">Dashboard</RouterLink>
          <RouterLink to="/journal">Journal</RouterLink>
          <RouterLink to="/groups">Groups</RouterLink>
          <RouterLink to="/call">Calls</RouterLink>
          <RouterLink to="/settings">Settings</RouterLink>
        </template>
        <div class="mobile-nav__actions">
          <template v-if="auth.user">
            <div class="muted" style="font-size:var(--text-sm);padding:0.25rem 0;">Signed in as {{ auth.user.name }}</div>
            <button class="btn btn-secondary btn-block" type="button" @click="handleLogout">Sign out</button>
          </template>
          <template v-else>
            <RouterLink class="btn btn-secondary btn-block" to="/login">Sign in</RouterLink>
            <RouterLink class="btn btn-primary btn-block" to="/signup">Get started</RouterLink>
          </template>
        </div>
      </nav>
    </header>

    <main id="main-content" class="app-main">
      <div class="container">
        <slot />
      </div>
    </main>

    <footer class="app-footer">
      <div class="container app-footer__inner">
        <span>Remainwith — in active rebuild.</span>
        <span class="status-pill">Quiet Connection</span>
      </div>
    </footer>
  </div>
</template>
