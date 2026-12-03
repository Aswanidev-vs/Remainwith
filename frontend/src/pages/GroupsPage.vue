<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AppShell from '../layouts/AppShell.vue'
import { api } from '../services/api'

type Group = { id: number; name: string; description?: string; join_code?: string }

const groups = ref<Group[]>([])
const name = ref('')
const code = ref('')
const error = ref('')
const loading = ref(false)

async function load() {
  loading.value = true
  error.value = ''
  try {
    groups.value = (await api.get<{ groups: Group[] }>('/api/groups')).groups
  } catch (e: any) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

async function create() {
  error.value = ''
  try {
    await api.post('/api/groups', { name: name.value, is_public: false })
    name.value = ''
    await load()
  } catch (e: any) {
    error.value = e.message
  }
}

async function join() {
  error.value = ''
  try {
    await api.post('/api/groups/join', { code: code.value })
    code.value = ''
    await load()
  } catch (e: any) {
    error.value = e.message
  }
}

onMounted(load)
</script>

<template>
  <AppShell>
    <div class="stack-lg">
      <header class="page-header">
        <p class="eyebrow">Groups</p>
        <h1 class="page-header__title" style="margin-top:var(--space-2)">Rooms for the people you keep close</h1>
        <p class="page-header__lead">
          Create a shared room or join one with a code. Realtime chat will connect in a later phase.
        </p>
      </header>

      <p v-if="error" class="form-error" role="alert">{{ error }}</p>

      <div class="groups-layout">
        <section class="card stack" aria-labelledby="create-group-title">
          <div>
            <h2 id="create-group-title" class="section-card-title">Create a room</h2>
            <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">Start a private space for your group.</p>
          </div>
          <form class="stack-sm" @submit.prevent="create">
            <div class="field">
              <label for="group-name">Room name</label>
              <input id="group-name" v-model="name" type="text" required placeholder="e.g. Close friends" />
            </div>
            <div>
              <button class="btn btn-primary" type="submit">Create room</button>
            </div>
          </form>
        </section>

        <section class="card stack" aria-labelledby="join-group-title">
          <div>
            <h2 id="join-group-title" class="section-card-title">Join with a code</h2>
            <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">Enter a code shared with you.</p>
          </div>
          <form class="stack-sm" @submit.prevent="join">
            <div class="field">
              <label for="join-code">Join code</label>
              <input id="join-code" v-model="code" type="text" required placeholder="Enter join code" />
            </div>
            <div>
              <button class="btn btn-secondary" type="submit">Join room</button>
            </div>
          </form>
        </section>
      </div>

      <section aria-labelledby="your-groups-title">
        <div class="section-row">
          <h2 id="your-groups-title" class="section-card-title">Your rooms</h2>
          <button class="btn btn-ghost btn-sm" type="button" @click="load" :disabled="loading">
            {{ loading ? 'Refreshing…' : 'Refresh' }}
          </button>
        </div>

        <div v-if="loading && groups.length === 0" class="empty-state" style="margin-top:var(--space-4)">
          <p class="empty-state__title">Loading rooms…</p>
          <p class="empty-state__body">Checking for rooms you belong to.</p>
        </div>

        <div v-else-if="groups.length === 0" class="empty-state" style="margin-top:var(--space-4)">
          <p class="empty-state__title">No rooms yet</p>
          <p class="empty-state__body">Create a room to start a shared space, or join one with a code from someone you trust.</p>
        </div>

        <div v-else class="groups-list">
          <article v-for="g in groups" :key="g.id" class="card group-card">
            <div>
              <h3 class="group-card__name">{{ g.name }}</h3>
              <p class="group-card__desc">{{ g.description || 'A shared room for your group.' }}</p>
            </div>
            <p v-if="g.join_code" class="group-card__code">
              <span class="group-card__code-label">Join code</span>
              <code>{{ g.join_code }}</code>
            </p>
          </article>
        </div>
      </section>
    </div>
  </AppShell>
</template>

<style scoped>
.groups-layout {
  display: grid;
  grid-template-columns: 1fr;
  gap: var(--space-4);
}
@media (min-width: 768px) {
  .groups-layout { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
.section-card-title {
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 500;
  line-height: 1.2;
  color: var(--text);
}
.section-row {
  display: flex; align-items: center; justify-content: space-between;
  gap: var(--space-3); flex-wrap: wrap;
}
.groups-list {
  display: grid;
  grid-template-columns: 1fr;
  gap: var(--space-4);
  margin-top: var(--space-4);
}
@media (min-width: 640px) {
  .groups-list { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
.group-card { display: flex; flex-direction: column; gap: var(--space-3); }
.group-card__name { font-size: 1.0625rem; font-weight: 600; color: var(--text); margin: 0; }
.group-card__desc { font-size: var(--text-sm); color: var(--text-secondary); margin: var(--space-1) 0 0; line-height: 1.5; }
.group-card__code {
  margin: 0; padding-top: var(--space-3);
  border-top: 1px solid var(--border-subtle);
  font-size: var(--text-xs); color: var(--text-secondary);
  display: flex; align-items: center; gap: var(--space-2);
}
.group-card__code-label { font-weight: 500; }
.group-card__code code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 0.8125rem; color: var(--text);
  background: var(--bg-alt); padding: 0.15rem 0.4rem; border-radius: var(--radius-sm);
}
</style>
