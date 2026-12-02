<script setup lang="ts">
import AppShell from '../layouts/AppShell.vue'
import { useAuthStore } from '../stores/auth'
const auth = useAuthStore()
</script>

<template>
  <AppShell>
    <div class="stack">
      <div class="card">
        <h1 style="margin-top:0">Dashboard</h1>
        <p class="muted">Welcome{{ auth.user ? `, ${auth.user.name}` : '' }}. This is the Phase 3 frontend scaffold.</p>
      </div>
      <div class="grid grid-2">
        <div class="card"><h3 style="margin-top:0">Journal</h3><p class="muted">Write and review private entries.</p><RouterLink class="btn" to="/journal">Open journal</RouterLink></div>
        <div class="card"><h3 style="margin-top:0">Groups</h3><p class="muted">Join rooms and chat with others.</p><RouterLink class="btn" to="/groups">Open groups</RouterLink></div>
      </div>
    </div>
  </AppShell>
</template>
