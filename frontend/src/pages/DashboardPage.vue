<script setup lang="ts">
import AppShell from '../layouts/AppShell.vue'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
</script>

<template>
  <AppShell>
    <div class="stack-lg">
      <header class="page-header">
        <p class="eyebrow">Dashboard</p>
        <h1 class="page-header__title" style="margin-top:var(--space-2)">
          Welcome{{ auth.user ? `, ${auth.user.name}` : '' }}
        </h1>
        <p class="page-header__lead">
          This is your quiet home base while Remainwith is being rebuilt. Core communication features are arriving in phases.
        </p>
      </header>

      <div class="grid-cards">
        <article class="card stack-sm">
          <div class="card-icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2Z"/></svg>
          </div>
          <h2 class="card-title">Journal</h2>
          <p class="muted" style="font-size:var(--text-sm);line-height:var(--leading-relaxed)">
            Private reflection entries. Your space for thoughts, kept simple and calm.
          </p>
          <div style="margin-top:auto;padding-top:var(--space-2)">
            <RouterLink class="btn btn-secondary btn-sm" to="/journal">Open journal</RouterLink>
          </div>
        </article>

        <article class="card stack-sm">
          <div class="card-icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/></svg>
          </div>
          <h2 class="card-title">Groups</h2>
          <p class="muted" style="font-size:var(--text-sm);line-height:var(--leading-relaxed)">
            Shared rooms for the people you keep close. Create or join a group.
          </p>
          <div style="margin-top:auto;padding-top:var(--space-2)">
            <RouterLink class="btn btn-secondary btn-sm" to="/groups">Open groups</RouterLink>
          </div>
        </article>

        <article class="card stack-sm">
          <div class="card-icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="m22 8-6 4 6 4V8Z"/><rect x="2" y="6" width="14" height="12" rx="2"/></svg>
          </div>
          <h2 class="card-title">Calls</h2>
          <p class="muted" style="font-size:var(--text-sm);line-height:var(--leading-relaxed)">
            Start a private room for two, or join someone with a code. Video connects directly between you.
          </p>
          <div style="margin-top:auto;padding-top:var(--space-2)">
            <RouterLink class="btn btn-secondary btn-sm" to="/call">Open calls</RouterLink>
          </div>
        </article>

        <article class="card stack-sm">
          <div class="card-icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/></svg>
          </div>
          <h2 class="card-title">Settings</h2>
          <p class="muted" style="font-size:var(--text-sm);line-height:var(--leading-relaxed)">
            Profile, privacy, and notification preferences. More controls coming as the rebuild progresses.
          </p>
          <div style="margin-top:auto;padding-top:var(--space-2)">
            <RouterLink class="btn btn-secondary btn-sm" to="/settings">Open settings</RouterLink>
          </div>
        </article>
      </div>

      <div class="card" style="background:var(--bg-alt);border-color:var(--border-subtle)">
        <p style="font-size:var(--text-sm);color:var(--text-secondary);line-height:var(--leading-relaxed);margin:0">
          <strong style="color:var(--text);font-weight:500">Rebuild status:</strong>
          This frontend is part of the Remainwith Cloudflare-first rewrite. Messaging, realtime, calls, and E2EE are being delivered in phases. Privacy claims are only made when verified.
        </p>
      </div>
    </div>
  </AppShell>
</template>

<style scoped>
.grid-cards {
  display: grid;
  grid-template-columns: 1fr;
  gap: var(--space-4);
}
@media (min-width: 640px) {
  .grid-cards { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (min-width: 960px) {
  .grid-cards { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
.card-icon {
  width: 40px; height: 40px;
  display: inline-flex; align-items: center; justify-content: center;
  border-radius: var(--radius-sm);
  background: var(--accent-soft);
  color: var(--accent);
}
.card-icon svg { width: 20px; height: 20px; }
.card-title {
  font-size: 1.125rem;
  font-weight: 600;
  color: var(--text);
  line-height: 1.3;
}
</style>
