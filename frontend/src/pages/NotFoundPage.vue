<script setup lang="ts">
import AppShell from '../layouts/AppShell.vue'
</script>

<template>
  <AppShell>
    <div class="card stack">
      <h1 style="margin:0">Page not found</h1>
      <p class="muted" style="margin:0">The page you requested does not exist.</p>
      <RouterLink class="btn btn-primary" to="/">Go home</RouterLink>
    </div>
  </AppShell>
</template>
