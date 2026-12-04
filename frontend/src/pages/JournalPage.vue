<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AppShell from '../layouts/AppShell.vue'
import { api } from '../services/api'

type Journal = {
  id: number
  user_id: number
  title: string
  body: string
  created_at: string
  updated_at: string
}

const title = ref('')
const body = ref('')
const entries = ref<Journal[]>([])
const editingId = ref<number | null>(null)
const error = ref('')
const loading = ref(false)
const saving = ref(false)

function formatDate(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' })
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    entries.value = (await api.get<{ journals: Journal[] }>('/api/journals')).journals
  } catch (e: any) {
    error.value = e?.message ?? 'Could not load entries'
  } finally {
    loading.value = false
  }
}

function startEdit(entry: Journal) {
  editingId.value = entry.id
  title.value = entry.title
  body.value = entry.body
}

function resetForm() {
  editingId.value = null
  title.value = ''
  body.value = ''
}

async function save() {
  if (!title.value.trim() || !body.value.trim()) return
  saving.value = true
  error.value = ''
  try {
    const payload = { title: title.value.trim(), body: body.value.trim() }
    if (editingId.value !== null) {
      await api.put(`/api/journals/${editingId.value}`, payload)
    } else {
      await api.post('/api/journals', payload)
    }
    resetForm()
    await load()
  } catch (e: any) {
    error.value = e?.message ?? 'Could not save entry'
  } finally {
    saving.value = false
  }
}

async function remove(id: number) {
  error.value = ''
  try {
    await api.del(`/api/journals/${id}`)
    if (editingId.value === id) resetForm()
    await load()
  } catch (e: any) {
    error.value = e?.message ?? 'Could not delete entry'
  }
}

onMounted(load)
</script>

<template>
  <AppShell>
    <div class="stack-lg">
      <header class="page-header">
        <p class="eyebrow">Journal</p>
        <h1 class="page-header__title" style="margin-top:var(--space-2)">A quiet place for your thoughts</h1>
        <p class="page-header__lead">
          Private reflection entries, saved to your account. Only you can read them.
        </p>
      </header>

      <p v-if="error" class="form-error" role="alert">{{ error }}</p>

      <div class="journal-layout">
        <section class="card" aria-labelledby="new-entry-title">
          <h2 id="new-entry-title" class="section-card-title">{{ editingId === null ? 'New entry' : 'Edit entry' }}</h2>
          <form class="stack" style="margin-top:var(--space-4)" @submit.prevent="save">
            <div class="field">
              <label for="journal-title">Title</label>
              <input id="journal-title" v-model="title" type="text" required placeholder="Give this entry a title" />
            </div>
            <div class="field">
              <label for="journal-body">Entry</label>
              <textarea id="journal-body" v-model="body" rows="5" required placeholder="Write what's on your mind..."></textarea>
            </div>
            <div class="journal-form-actions">
              <button class="btn btn-primary" type="submit" :disabled="saving">
                {{ saving ? 'Saving…' : editingId === null ? 'Save entry' : 'Update entry' }}
              </button>
              <button v-if="editingId !== null" class="btn btn-ghost btn-sm" type="button" @click="resetForm">Cancel</button>
            </div>
          </form>
        </section>

        <section aria-labelledby="entries-title">
          <div class="section-row">
            <h2 id="entries-title" class="section-card-title">Your entries</h2>
            <button class="btn btn-ghost btn-sm" type="button" :disabled="loading" @click="load">
              {{ loading ? 'Refreshing…' : 'Refresh' }}
            </button>
          </div>

          <div v-if="loading && entries.length === 0" class="empty-state" style="margin-top:var(--space-4)">
            <p class="empty-state__title">Loading entries…</p>
            <p class="empty-state__body">Reading your private journal.</p>
          </div>
          <div v-else-if="entries.length === 0" class="empty-state" style="margin-top:var(--space-4)">
            <p class="empty-state__title">No entries yet</p>
            <p class="empty-state__body">When you're ready, write your first reflection. Entries are saved to your account.</p>
          </div>
          <div v-else class="stack" style="margin-top:var(--space-4)">
            <article v-for="e in entries" :key="e.id" class="card">
              <p class="entry-date">{{ formatDate(e.created_at) }}</p>
              <h3 class="entry-title">{{ e.title }}</h3>
              <p class="entry-body">{{ e.body }}</p>
              <div class="entry-actions">
                <button class="btn btn-ghost btn-sm" type="button" @click="startEdit(e)">Edit</button>
                <button class="btn btn-ghost btn-sm entry-delete" type="button" @click="remove(e.id)">Delete</button>
              </div>
            </article>
          </div>
        </section>
      </div>
    </div>
  </AppShell>
</template>

<style scoped>
.journal-layout {
  display: grid;
  grid-template-columns: 1fr;
  gap: var(--space-5);
  align-items: start;
}
@media (min-width: 960px) {
  .journal-layout { grid-template-columns: minmax(0, 5fr) minmax(0, 6fr); }
}
.section-card-title {
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 500;
  line-height: 1.2;
  color: var(--text);
}
.section-row { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); flex-wrap: wrap; }
.journal-form-actions { display: flex; gap: var(--space-2); flex-wrap: wrap; }
.entry-date { font-size: var(--text-xs); color: var(--text-secondary); margin-bottom: var(--space-2); }
.entry-title { font-size: 1.125rem; font-weight: 600; color: var(--text); line-height: 1.3; margin-bottom: var(--space-3); }
.entry-body { font-size: var(--text-sm); color: var(--text-secondary); line-height: var(--leading-relaxed); white-space: pre-wrap; margin: 0; }
.entry-actions { display: flex; gap: var(--space-2); margin-top: var(--space-4); padding-top: var(--space-3); border-top: 1px solid var(--border-subtle); }
.entry-delete { color: var(--text-secondary); }
</style>
