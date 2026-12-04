<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import AppShell from '../layouts/AppShell.vue'
import { api } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { ReconnectingWebSocket } from '../services/websocket'

const API_BASE = (import.meta.env.VITE_API_BASE as string | undefined) ?? ''

type Group = { id: number; name: string; description?: string; join_code?: string; owner_id: number }
type Message = { id: number; group_id: number; sender_id: number; body: string; kind: string; created_at: string }

const auth = useAuthStore()
const groups = ref<Group[]>([])
const name = ref('')
const description = ref('')
const code = ref('')
const error = ref('')
const loading = ref(false)
const selected = ref<Group | null>(null)
const messages = ref<Message[]>([])
const draft = ref('')
const messageError = ref('')
const wsStatus = ref('')
let lastMessageId = 0
let pollTimer: ReturnType<typeof setInterval> | undefined
let polling = false
let socket: ReconnectingWebSocket | null = null

function wsOrigin() {
  if (API_BASE) {
    const parsed = new URL(API_BASE, window.location.origin)
    parsed.protocol = parsed.protocol === 'https:' ? 'wss:' : 'ws:'
    return parsed.origin
  }
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${protocol}//${window.location.host}`
}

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
    await api.post('/api/groups', { name: name.value, description: description.value, is_public: false })
    name.value = ''
    description.value = ''
    await load()
  } catch (e: any) {
    error.value = e.message
  }
}

async function join() {
  error.value = ''
  try {
    await api.post('/api/groups/join', { code: code.value.trim().toUpperCase() })
    code.value = ''
    await load()
  } catch (e: any) {
    error.value = e.message
  }
}

async function loadMessages(reset = false) {
  const room = selected.value
  if (!room || polling) return
  polling = true
  try {
    const after = reset ? 0 : lastMessageId
    const res = await api.get<{ messages: Message[] }>(`/api/groups/${room.id}/messages?after=${after}`)
    if (reset) messages.value = []
    for (const m of res.messages) {
      if (m.id > lastMessageId) lastMessageId = m.id
      if (!messages.value.some((existing) => existing.id === m.id)) messages.value.push(m)
    }
  } catch (e: any) {
    messageError.value = e?.message ?? 'Could not load messages'
  } finally {
    polling = false
  }
}

async function openRoom(room: Group) {
  socket?.close()
  socket = null
  selected.value = room
  messages.value = []
  lastMessageId = 0
  messageError.value = ''
  await loadMessages(true)
  if (pollTimer) clearInterval(pollTimer)
  pollTimer = setInterval(() => { void loadMessages() }, 3000)

  wsStatus.value = 'Connecting…'
  socket = new ReconnectingWebSocket(
    async () => {
      const res = await api.get<{ token: string }>(`/api/ws/token?roomId=${room.id}`)
      return `${wsOrigin()}/api/ws?roomId=${room.id}&token=${encodeURIComponent(res.token)}`
    },
    (data: unknown) => {
      const msg = data as { type?: string }
      if (msg?.type === 'chat.message' || msg?.type === 'presence.join') {
        wsStatus.value = 'Live'
        void loadMessages()
      }
    },
    () => { wsStatus.value = 'Live' },
    () => { wsStatus.value = 'Reconnecting…' },
  )
  socket.connect()
}

async function send() {
  const room = selected.value
  const body = draft.value.trim()
  if (!room || !body) return
  messageError.value = ''
  try {
    if (socket?.isOpen) {
      socket.send({ type: 'chat.message', body })
    } else {
      await api.post(`/api/groups/${room.id}/messages`, { body })
      await loadMessages()
    }
    draft.value = ''
  } catch (e: any) {
    messageError.value = e?.message ?? 'Could not send message'
  }
}

function closeRoom() {
  socket?.close()
  socket = null
  selected.value = null
  wsStatus.value = ''
}

function formatTime(value: string) {
  const d = new Date(value)
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleTimeString(undefined, { hour: 'numeric', minute: '2-digit' })
}

onMounted(load)
onBeforeUnmount(() => {
  if (pollTimer) clearInterval(pollTimer)
  socket?.close()
  socket = null
})
</script>

<template>
  <AppShell>
    <div class="stack-lg">
      <header class="page-header">
        <p class="eyebrow">Groups</p>
        <h1 class="page-header__title" style="margin-top:var(--space-2)">Rooms for the people you keep close</h1>
        <p class="page-header__lead">
          Create a shared room or join one with a code. Open a room to read and send messages.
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
            <div class="field">
              <label for="group-description">Description</label>
              <input id="group-description" v-model="description" type="text" placeholder="What is this room for?" />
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
          <article v-for="g in groups" :key="g.id" class="card group-card" :class="{ 'group-card--active': selected?.id === g.id }">
            <div>
              <h3 class="group-card__name">{{ g.name }}</h3>
              <p class="group-card__desc">{{ g.description || 'A shared room for your group.' }}</p>
            </div>
            <p v-if="g.join_code" class="group-card__code">
              <span class="group-card__code-label">Join code</span>
              <code>{{ g.join_code }}</code>
            </p>
            <div>
              <button class="btn btn-secondary btn-sm" type="button" @click="openRoom(g)">Open room</button>
            </div>
          </article>
        </div>
      </section>

      <section v-if="selected" class="card thread" aria-labelledby="thread-title">
        <header class="thread-header">
          <div>
            <p class="eyebrow">Room {{ wsStatus ? `· ${wsStatus}` : '' }}</p>
            <h2 id="thread-title" class="section-card-title">{{ selected.name }}</h2>
          </div>
          <button class="btn btn-ghost btn-sm" type="button" @click="closeRoom">Close</button>
        </header>

        <p v-if="messageError" class="form-error" role="alert">{{ messageError }}</p>

        <div class="thread-messages" aria-live="polite">
          <div v-if="messages.length === 0" class="empty-state">
            <p class="empty-state__title">No messages yet</p>
            <p class="empty-state__body">Start the conversation below.</p>
          </div>
          <article v-for="m in messages" :key="m.id" class="message" :class="{ 'message--mine': m.sender_id === auth.user?.id }">
            <p class="message-body">{{ m.body }}</p>
            <p class="message-meta">{{ m.sender_id === auth.user?.id ? 'You' : `Member ${m.sender_id}` }} · {{ formatTime(m.created_at) }}</p>
          </article>
        </div>

        <form class="thread-composer" @submit.prevent="send">
          <label class="sr-only" for="group-message">Message</label>
          <input id="group-message" v-model="draft" type="text" placeholder="Write a message…" />
          <button class="btn btn-primary btn-sm" type="submit" :disabled="!draft.trim()">Send</button>
        </form>
      </section>
    </div>
  </AppShell>
</template>

<style scoped>
.groups-layout { display: grid; grid-template-columns: 1fr; gap: var(--space-4); }
@media (min-width: 768px) { .groups-layout { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
.section-card-title { font-family: var(--font-display); font-size: var(--text-lg); font-weight: 500; line-height: 1.2; color: var(--text); }
.section-row { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); flex-wrap: wrap; }
.groups-list { display: grid; grid-template-columns: 1fr; gap: var(--space-4); margin-top: var(--space-4); }
@media (min-width: 640px) { .groups-list { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
.group-card { display: flex; flex-direction: column; gap: var(--space-3); }
.group-card--active { border-color: var(--accent); }
.group-card__name { font-size: 1.0625rem; font-weight: 600; color: var(--text); margin: 0; }
.group-card__desc { font-size: var(--text-sm); color: var(--text-secondary); margin: var(--space-1) 0 0; line-height: 1.5; }
.group-card__code { margin: 0; padding-top: var(--space-3); border-top: 1px solid var(--border-subtle); font-size: var(--text-xs); color: var(--text-secondary); display: flex; align-items: center; gap: var(--space-2); }
.group-card__code-label { font-weight: 500; }
.group-card__code code { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 0.8125rem; color: var(--text); background: var(--bg-alt); padding: 0.15rem 0.4rem; border-radius: var(--radius-sm); }
.thread { margin-top: var(--space-5); padding: var(--space-5); }
.thread-header { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); }
.thread-messages { display: flex; flex-direction: column; gap: var(--space-3); margin-top: var(--space-4); max-height: 420px; overflow-y: auto; }
.message { max-width: 80%; align-self: flex-start; padding: var(--space-3) var(--space-4); border-radius: var(--radius); background: var(--bg-alt); }
.message--mine { align-self: flex-end; background: var(--accent-soft); }
.message-body { margin: 0; white-space: pre-wrap; line-height: 1.55; }
.message-meta { margin: var(--space-2) 0 0; font-size: var(--text-xs); color: var(--text-secondary); }
.thread-composer { display: flex; gap: var(--space-2); margin-top: var(--space-4); padding-top: var(--space-4); border-top: 1px solid var(--border-subtle); }
.thread-composer input { flex: 1; }
</style>
