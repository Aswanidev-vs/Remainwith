<script setup lang="ts">
import { ref } from 'vue'
import AppShell from '../layouts/AppShell.vue'
const title = ref('')
const body = ref('')
const entries = ref<Array<{ id: number; title: string; body: string }>>([])
function add() {
  if (!title.value.trim() || !body.value.trim()) return
  entries.value.unshift({ id: Date.now(), title: title.value, body: body.value })
  title.value = ''
  body.value = ''
}
</script>

<template>
  <AppShell>
    <div class="stack">
      <div class="card stack">
        <h1 style="margin:0">Journal</h1>
        <p class="muted" style="margin:0">Phase 3 scaffold. Backend persistence will be wired in Phase 4/5.</p>
        <form class="stack" @submit.prevent="add">
          <div><label>Title</label><input v-model="title" required /></div>
          <div><label>Entry</label><textarea v-model="body" rows="4" required /></div>
          <button class="btn btn-primary" type="submit">Save entry</button>
        </form>
      </div>
      <div class="card" v-for="e in entries" :key="e.id">
        <h3 style="margin-top:0">{{ e.title }}</h3>
        <p style="margin-bottom:0; white-space:pre-wrap">{{ e.body }}</p>
      </div>
    </div>
  </AppShell>
</template>
