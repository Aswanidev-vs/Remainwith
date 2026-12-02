<script setup lang="ts">
import AppShell from '../layouts/AppShell.vue'
</script>

<template>
  <AppShell>
    <div class="stack">
      <section class="card stack">
        <p class="muted" style="margin:0">Cloudflare-first rewrite</p>
        <h1 style="margin:0; font-size:clamp(2rem,5vw,3.2rem); line-height:1.1">Remainwith</h1>
        <p class="muted" style="max-width:60ch; margin:0">
          A space for reflection, support, and real-time connection. This frontend is being rebuilt with Vue 3, TypeScript, and Bun.
        </p>
        <div class="row">
          <RouterLink class="btn btn-primary" to="/signup">Get started</RouterLink>
          <RouterLink class="btn" to="/login">Sign in</RouterLink>
        </div>
      </section>
      <section class="grid grid-2">
        <div class="card"><h3 style="margin-top:0">Journal</h3><p class="muted">Private reflection entries, preserved during migration.</p></div>
        <div class="card"><h3 style="margin-top:0">Groups & Chat</h3><p class="muted">Real-time rooms and messaging, moving to Durable Objects.</p></div>
        <div class="card"><h3 style="margin-top:0">Calls</h3><p class="muted">Cloudflare Realtime SFU with mandatory SFrame E2EE (Phase 7/8).</p></div>
        <div class="card"><h3 style="margin-top:0">Security</h3><p class="muted">Auth, access control, and migration tracked in MIGRATION.md.</p></div>
      </section>
    </div>
  </AppShell>
</template>
