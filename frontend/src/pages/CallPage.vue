<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import AppShell from '../layouts/AppShell.vue'
import { api } from '../services/api'

type CallInfo = {
  id: number
  code: string
  status: string
  role: 'host' | 'guest'
  peer_name?: string
  peer_joined: boolean
}

type Signal = {
  id: number
  sender_id: number
  kind: 'offer' | 'answer' | 'ice'
  payload: string
  created_at: string
}

const route = useRoute()
const joinCode = ref(typeof route.query.code === 'string' ? route.query.code.toUpperCase() : '')
const call = ref<CallInfo | null>(null)
const error = ref('')
const creating = ref(false)
const joining = ref(false)
const copied = ref(false)

const localVideo = ref<HTMLVideoElement | null>(null)
const remoteVideo = ref<HTMLVideoElement | null>(null)
const hasRemote = ref(false)
const micOn = ref(true)
const camOn = ref(true)
const pcState = ref('new')

let pc: RTCPeerConnection | null = null
let localStream: MediaStream | null = null
let remoteStream: MediaStream | null = null
let pollTimer: ReturnType<typeof setInterval> | undefined
let pollBusy = false
let offerStarted = false
let lastSignalId = 0
let pendingIce: RTCIceCandidateInit[] = []
let lastPeerJoined = false

const statusText = computed(() => {
  if (!call.value) return ''
  if (pcState.value === 'connected') return 'Connected'
  if (pcState.value === 'failed') return 'Connection failed'
  if (pcState.value === 'disconnected') return 'Reconnecting…'
  if (call.value.role === 'host') {
    return call.value.peer_joined ? 'Connecting…' : 'Waiting for someone to join'
  }
  return 'Connecting…'
})

const peerLabel = computed(() => {
  if (!call.value) return ''
  return call.value.peer_name || (call.value.role === 'host' ? 'Your guest' : 'Host')
})

function iceServers(): RTCIceServer[] {
  return [{ urls: ['stun:stun.cloudflare.com:3478', 'stun:stun.l.google.com:19302'] }]
}

async function attachLocal() {
  await nextTick()
  if (!localVideo.value || !localStream) return
  localVideo.value.srcObject = localStream
  try {
    await localVideo.value.play()
  } catch {
    // Autoplay can be blocked until a user gesture; the muted local preview usually plays.
  }
}

async function attachRemote() {
  await nextTick()
  if (!remoteVideo.value || !remoteStream) return
  remoteVideo.value.srcObject = remoteStream
  try {
    await remoteVideo.value.play()
  } catch {
    // User can press play; connection is still established.
  }
}

async function ensureMedia() {
  if (localStream) {
    await attachLocal()
    return
  }
  if (!navigator.mediaDevices?.getUserMedia) {
    throw new Error('Camera and microphone are not available in this browser.')
  }
  try {
    localStream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'user' }, audio: true })
  } catch {
    localStream = await navigator.mediaDevices.getUserMedia({ audio: true })
    camOn.value = false
  }
  await attachLocal()
}

function createPeer() {
  if (pc) return pc
  if (!localStream) throw new Error('Media is not ready yet.')
  pc = new RTCPeerConnection({ iceServers: iceServers() })
  for (const track of localStream.getTracks()) pc.addTrack(track, localStream)
  pc.onicecandidate = (event) => {
    if (event.candidate && call.value) {
      void sendSignal('ice', JSON.stringify(event.candidate.toJSON())).catch(() => {})
    }
  }
  pc.ontrack = (event) => {
    if (!remoteStream) remoteStream = new MediaStream()
    remoteStream.addTrack(event.track)
    hasRemote.value = true
    void attachRemote()
  }
  pc.onconnectionstatechange = () => {
    pcState.value = pc?.connectionState ?? 'new'
  }
  return pc
}

async function sendSignal(kind: 'offer' | 'answer' | 'ice', data: string) {
  if (!call.value) return
  await api.post(`/api/calls/${call.value.id}/signal`, { kind, data })
}

async function flushPendingIce() {
  if (!pc || !pc.remoteDescription) return
  const queued = pendingIce
  pendingIce = []
  for (const candidate of queued) {
    try {
      await pc.addIceCandidate(candidate)
    } catch {
      // A stale candidate should not break the connection.
    }
  }
}

async function applySignal(sig: Signal) {
  if (!call.value) return
  const peer = createPeer()
  if (sig.kind === 'offer') {
    if (peer.signalingState !== 'stable') return
    await peer.setRemoteDescription({ type: 'offer', sdp: sig.payload })
    await flushPendingIce()
    const answer = await peer.createAnswer()
    await peer.setLocalDescription(answer)
    if (answer.sdp) await sendSignal('answer', answer.sdp)
  } else if (sig.kind === 'answer') {
    if (peer.signalingState !== 'have-local-offer') return
    await peer.setRemoteDescription({ type: 'answer', sdp: sig.payload })
    await flushPendingIce()
  } else if (sig.kind === 'ice') {
    let candidate: RTCIceCandidateInit
    try {
      candidate = JSON.parse(sig.payload) as RTCIceCandidateInit
    } catch {
      return
    }
    if (peer.remoteDescription) {
      try {
        await peer.addIceCandidate(candidate)
      } catch {
        // Ignore candidates that arrive too late.
      }
    } else {
      pendingIce.push(candidate)
    }
  }
}

function resetPeer() {
  if (pc) {
    pc.onicecandidate = null
    pc.ontrack = null
    pc.onconnectionstatechange = null
    pc.close()
  }
  pc = null
  remoteStream = null
  pendingIce = []
  offerStarted = false
  lastSignalId = 0
  hasRemote.value = false
  pcState.value = 'new'
  if (remoteVideo.value) remoteVideo.value.srcObject = null
}

async function startOffer() {
  if (!call.value || call.value.role !== 'host' || offerStarted) return
  offerStarted = true
  const peer = createPeer()
  if (peer.signalingState !== 'stable') return
  const offer = await peer.createOffer()
  await peer.setLocalDescription(offer)
  if (offer.sdp) await sendSignal('offer', offer.sdp)
}

async function poll() {
  if (!call.value || pollBusy) return
  pollBusy = true
  try {
    const state = await api.get<{ call: CallInfo }>(`/api/calls/${call.value.id}`)
    call.value = { ...call.value, ...state.call }
    if (call.value.status === 'ended') {
      await cleanup(false)
      error.value = 'The call has ended.'
      return
    }
    const peerJoined = !!call.value.peer_joined
    if (call.value.role === 'host') {
      if (peerJoined !== lastPeerJoined) {
        lastPeerJoined = peerJoined
        if (peerJoined) {
          resetPeer()
          createPeer()
          await startOffer()
        }
      }
    }
    const res = await api.get<{ signals: Signal[] }>(
      `/api/calls/${call.value.id}/signals?after=${lastSignalId}`,
    )
    for (const sig of res.signals) {
      try {
        await applySignal(sig)
      } catch {
        // Skip a malformed signal rather than blocking every later poll.
      }
      if (sig.id > lastSignalId) lastSignalId = sig.id
    }
  } catch (e: any) {
    const msg = e?.message ?? ''
    if (msg.includes('not found') || msg.includes('forbidden') || msg.includes('ended')) {
      await cleanup(false)
      error.value = msg
    }
  } finally {
    pollBusy = false
  }
}

function startPolling() {
  if (pollTimer) return
  void poll()
  pollTimer = setInterval(() => { void poll() }, 1000)
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = undefined
  }
}

async function cleanup(sendEnd: boolean) {
  stopPolling()
  const roomID = call.value?.id
  if (sendEnd && roomID) {
    try {
      await api.post(`/api/calls/${roomID}/end`)
    } catch {
      // The room may already be gone; local cleanup still matters.
    }
  }
  if (pc) {
    pc.onicecandidate = null
    pc.ontrack = null
    pc.onconnectionstatechange = null
    pc.close()
    pc = null
  }
  localStream?.getTracks().forEach((track) => track.stop())
  localStream = null
  remoteStream = null
  pendingIce = []
  offerStarted = false
  lastSignalId = 0
  lastPeerJoined = false
  hasRemote.value = false
  pcState.value = 'new'
  if (localVideo.value) localVideo.value.srcObject = null
  if (remoteVideo.value) remoteVideo.value.srcObject = null
  call.value = null
}

async function createRoom() {
  error.value = ''
  creating.value = true
  try {
    const res = await api.post<{ call: CallInfo }>('/api/calls/create', {})
    call.value = { ...res.call, role: 'host', peer_joined: false }
    try {
      await ensureMedia()
      createPeer()
      startPolling()
    } catch (e) {
      await cleanup(true)
      throw e
    }
  } catch (e: any) {
    error.value = e?.message ?? 'Could not start the call.'
  } finally {
    creating.value = false
  }
}

function normalizeCode(value: string) {
  return value.toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 8)
}

async function joinRoom() {
  const code = normalizeCode(joinCode.value)
  if (!code) {
    error.value = 'Enter a room code.'
    return
  }
  error.value = ''
  joining.value = true
  try {
    const res = await api.post<{ call: CallInfo }>('/api/calls/join', { code })
    call.value = { ...res.call, role: 'guest', peer_joined: true }
    try {
      await ensureMedia()
      createPeer()
      startPolling()
    } catch (e) {
      await cleanup(false)
      throw e
    }
  } catch (e: any) {
    error.value = e?.message ?? 'Could not join the call.'
  } finally {
    joining.value = false
  }
}

async function leaveCall() {
  const roomID = call.value?.id
  if (roomID) {
    try {
      await api.post(`/api/calls/${roomID}/leave`, {})
    } catch {
      // Local cleanup still matters; the other side will see call state.
    }
  }
  await cleanup(false)
}

async function endCall() {
  const roomID = call.value?.id
  if (roomID) {
    try {
      await api.post(`/api/calls/${roomID}/end`, {})
    } catch {
      // Local cleanup still matters.
    }
  }
  await cleanup(false)
}

function toggleMic() {
  micOn.value = !micOn.value
  localStream?.getAudioTracks().forEach((track) => { track.enabled = micOn.value })
}

function toggleCam() {
  camOn.value = !camOn.value
  localStream?.getVideoTracks().forEach((track) => { track.enabled = camOn.value })
}

async function copyCode() {
  if (!call.value) return
  try {
    await navigator.clipboard.writeText(call.value.code)
    copied.value = true
    setTimeout(() => { copied.value = false }, 1500)
  } catch {
    error.value = 'Could not copy the code. Select it manually.'
  }
}

async function copyLink() {
  if (!call.value) return
  try {
    await navigator.clipboard.writeText(`${window.location.origin}/call?code=${call.value.code}`)
    copied.value = true
    setTimeout(() => { copied.value = false }, 1500)
  } catch {
    error.value = 'Could not copy the invite link.'
  }
}

onMounted(() => {
  if (joinCode.value && !call.value) void joinRoom()
})

onBeforeUnmount(() => { void cleanup(false) })
</script>

<template>
  <AppShell>
    <div class="stack-lg">
      <header class="page-header">
        <p class="eyebrow">Calls</p>
        <h1 class="page-header__title" style="margin-top:var(--space-2)">A quiet room for two</h1>
        <p class="page-header__lead">
          Start a room and share the code, or join someone with theirs. Video and audio connect directly between you.
        </p>
      </header>

      <p v-if="error" class="form-error" role="alert">{{ error }}</p>

      <div v-if="!call" class="call-lobby">
        <section class="card stack" aria-labelledby="start-call-title">
          <div>
            <h2 id="start-call-title" class="section-card-title">Start a room</h2>
            <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">
              Create a room, then share the code or invite link with one person.
            </p>
          </div>
          <div>
            <button class="btn btn-primary" type="button" :disabled="creating" @click="createRoom">
              {{ creating ? 'Starting…' : 'Start a call' }}
            </button>
          </div>
        </section>

        <section class="card stack" aria-labelledby="join-call-title">
          <div>
            <h2 id="join-call-title" class="section-card-title">Join a room</h2>
            <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">
              Enter the code you were given.
            </p>
          </div>
          <form class="stack-sm" @submit.prevent="joinRoom">
            <div class="field">
              <label for="call-code">Room code</label>
              <input
                id="call-code"
                v-model="joinCode"
                type="text"
                inputmode="text"
                maxlength="8"
                autocomplete="off"
                autocapitalize="characters"
                spellcheck="false"
                placeholder="e.g. A1B2C3D4"
              />
            </div>
            <div>
              <button class="btn btn-secondary" type="submit" :disabled="joining">
                {{ joining ? 'Joining…' : 'Join call' }}
              </button>
            </div>
          </form>
        </section>
      </div>

      <div v-else class="call-layout">
        <section class="card call-stage" aria-label="Video call">
          <div class="video-grid" :class="{ 'video-grid--single': !hasRemote }">
            <div class="video-tile">
              <video ref="remoteVideo" class="video-el" autoplay playsinline></video>
              <div v-if="!hasRemote" class="video-placeholder">
                <strong>{{ peerLabel }}</strong>
                <span>{{ statusText }}</span>
              </div>
              <span class="video-label">{{ peerLabel }}</span>
            </div>
            <div class="video-tile video-tile--local">
              <video ref="localVideo" class="video-el video-el--mirror" autoplay playsinline muted></video>
              <span class="video-label">You</span>
            </div>
          </div>

          <div class="call-controls">
            <button class="btn btn-secondary btn-sm" type="button" @click="toggleMic">
              {{ micOn ? 'Mute' : 'Unmute' }}
            </button>
            <button class="btn btn-secondary btn-sm" type="button" @click="toggleCam">
              {{ camOn ? 'Stop video' : 'Start video' }}
            </button>
            <button class="btn btn-secondary btn-sm" type="button" @click="leaveCall">Leave call</button>
            <button class="btn btn-primary btn-sm" type="button" @click="endCall">End call</button>
          </div>
        </section>

        <aside class="card stack call-side">
          <div>
            <p class="eyebrow">Room code</p>
            <p class="call-code">{{ call.code }}</p>
            <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">{{ statusText }}</p>
          </div>

          <div class="stack-sm">
            <button class="btn btn-secondary btn-sm" type="button" @click="copyCode">
              {{ copied ? 'Copied' : 'Copy code' }}
            </button>
            <button class="btn btn-ghost btn-sm" type="button" @click="copyLink">Copy invite link</button>
          </div>

          <p v-if="call.role === 'host' && !call.peer_joined" class="muted call-hint">
            Share the code or invite link. The call starts when someone joins.
          </p>
          <p v-else class="muted call-hint">
            Media is peer-to-peer. Use headphones for the best experience.
          </p>
        </aside>
      </div>
    </div>
  </AppShell>
</template>

<style scoped>
.call-lobby {
  display: grid;
  grid-template-columns: 1fr;
  gap: var(--space-4);
}
@media (min-width: 768px) {
  .call-lobby { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}

.section-card-title {
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 500;
  line-height: 1.2;
  color: var(--text);
}

.call-layout {
  display: grid;
  grid-template-columns: 1fr;
  gap: var(--space-4);
}
@media (min-width: 960px) {
  .call-layout { grid-template-columns: minmax(0, 1fr) 300px; align-items: start; }
}

.call-stage {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.video-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: var(--space-2);
}
@media (min-width: 640px) {
  .video-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .video-grid--single { grid-template-columns: 1fr; }
}

.video-tile {
  position: relative;
  overflow: hidden;
  border-radius: var(--radius-sm);
  background: #111;
  aspect-ratio: 16 / 10;
  display: flex;
  align-items: center;
  justify-content: center;
}
.video-tile--local { background: #1b1b1b; }

.video-el {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.video-el--mirror { transform: scaleX(-1); }

.video-placeholder {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--space-1);
  text-align: center;
  padding: var(--space-4);
  color: rgba(255, 255, 255, 0.9);
  background: radial-gradient(circle at 50% 40%, rgba(255, 255, 255, 0.08), transparent 65%);
}
.video-placeholder strong { font-weight: 500; }
.video-placeholder span { font-size: var(--text-sm); color: rgba(255, 255, 255, 0.65); }

.video-label {
  position: absolute;
  left: var(--space-2);
  bottom: var(--space-2);
  padding: 0.15rem 0.45rem;
  border-radius: var(--radius-sm);
  background: rgba(0, 0, 0, 0.55);
  color: #fff;
  font-size: var(--text-xs);
  line-height: 1.4;
}

.call-controls {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
  padding-top: var(--space-1);
}

.call-side { position: sticky; top: calc(var(--space-6) + 1rem); }
.call-code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 1.5rem;
  letter-spacing: 0.14em;
  color: var(--text);
  margin: var(--space-1) 0 0;
}
.call-hint { font-size: var(--text-sm); line-height: var(--leading-relaxed); margin: 0; }
</style>
