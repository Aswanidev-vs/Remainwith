<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AppShell from '../layouts/AppShell.vue'
import { api } from '../services/api'

type Group = { id: number; name: string; description?: string; join_code?: string }
const groups = ref<Group[]>([])
const name = ref('')
const code = ref('')
const error = ref('')

async function load() {
  try { groups.value = (await api.get<{groups: Group[]}>('/api/groups')).groups } catch (e:any) { error.value = e.message }
}
async function create() {
  error.value = ''
  try { await api.post('/api/groups', { name: name.value, is_public: false }); name.value=''; await load() } catch (e:any) { error.value = e.message }
}
async function join() {
  error.value = ''
  try { await api.post('/api/groups/join', { code: code.value }); code.value=''; await load() } catch (e:any) { error.value = e.message }
}
onMounted(load)
</script>

<template>
  <AppShell>
    <div class="stack">
      <div class="card stack">
        <h1 style="margin:0">Groups</h1>
        <p v-if="error" style="color:var(--danger);margin:0">{{ error }}</p>
        <form class="row" @submit.prevent="create">
          <input v-model="name" placeholder="New group name" required />
          <button class="btn btn-primary" type="submit">Create</button>
        </form>
        <form class="row" @submit.prevent="join">
          <input v-model="code" placeholder="Join code" required />
          <button class="btn" type="submit">Join</button>
        </form>
      </div>
      <div class="card" v-for="g in groups" :key="g.id">
        <h3 style="margin-top:0">{{ g.name }}</h3>
        <p class="muted" style="margin:0">{{ g.description || 'No description' }}</p>
        <p class="muted" v-if="g.join_code" style="margin:0.5rem 0 0">Code: {{ g.join_code }}</p>
      </div>
    </div>
  </AppShell>
</template>
