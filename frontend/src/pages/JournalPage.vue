<script setup lang="ts">
import { ref } from 'vue'
import AppShell from '../layouts/AppShell.vue'

const title = ref('')
const body = ref('')
const entries = ref<Array<{ id: number; title: string; body: string; date: string }>>([])

function add() {
  if (!title.value.trim() || !body.value.trim()) return
  entries.value.unshift({
    id: Date.now(),
    title: title.value.trim(),
    body: body.value.trim(),
    date: new Date().toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' }),
  })
  title.value = ''
  body.value = ''
}
</script>

<template>
  <AppShell>
    <div class="stack-lg">
      <header class="page-header">
        <p class="eyebrow">Journal</p>
        <h1 class="page-header__title" style="margin-top:var(--space-2)">A quiet place for your thoughts</h1>
        <p class="page-header__lead">
          Private reflection entries. This is a frontend scaffold — backend persistence will be wired in a later phase.
        </p>
      </header>

      <div class="journal-layout">
        <section class="card" aria-labelledby="new-entry-title">
          <h2 id="new-entry-title" class="section-card-title">New entry</h2>
          <form class="stack" style="margin-top:var(--space-4)" @submit.prevent="add">
            <div class="field">
              <label for="journal-title">Title</label>
              <input id="journal-title" v-model="title" type="text" required placeholder="Give this entry a title" />
            </div>
            <div class="field">
              <label for="journal-body">Entry</label>
              <textarea id="journal-body" v-model="body" rows="5" required placeholder="Write what's on your mind..."></textarea>
            </div>
            <div>
              <button class="btn btn-primary" type="submit">Save entry</button>
            </div>
          </form>
        </section>

        <section aria-labelledby="entries-title">
          <h2 id="entries-title" class="sr-only">Your entries</h2>
          <div v-if="entries.length === 0" class="empty-state">
            <p class="empty-state__title">No entries yet</p>
            <p class="empty-state__body">When you're ready, write your first reflection. Entries you save here stay in this browser session for now.</p>
          </div>
          <div v-else class="stack">
            <article v-for="e in entries" :key="e.id" class="card">
              <p class="entry-date">{{ e.date }}</p>
              <h3 class="entry-title">{{ e.title }}</h3>
              <p class="entry-body">{{ e.body }}</p>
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
.entry-date {
  font-size: var(--text-xs);
  color: var(--text-secondary);
  margin-bottom: var(--space-2);
}
.entry-title {
  font-size: 1.125rem;
  font-weight: 600;
  color: var(--text);
  line-height: 1.3;
  margin-bottom: var(--space-3);
}
.entry-body {
  font-size: var(--text-sm);
  color: var(--text-secondary);
  line-height: var(--leading-relaxed);
  white-space: pre-wrap;
  margin: 0;
}
</style>
