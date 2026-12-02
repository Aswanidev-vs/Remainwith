<script setup lang="ts">
import AppShell from '../layouts/AppShell.vue'
</script>

<template>
  <AppShell>
    <div class="card stack">
      <h1 style="margin:0">Groups</h1>
      <p class="muted" style="margin:0">Phase 3 scaffold. Group list, join/create, and realtime chat will connect to backend/DO in Phases 4-6.</p>
      <div class="row">
        <button class="btn btn-primary" type="button" disabled>Create group (pending API)</button>
        <button class="btn" type="button" disabled>Join by code (pending API)</button>
      </div>
    </div>
  </AppShell>
</template>
