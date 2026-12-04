<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import AppShell from '../layouts/AppShell.vue'
import { useAuthStore, type ProfilePatch } from '../stores/auth'
import { uploadFile } from '../services/upload'

const auth = useAuthStore()
const router = useRouter()

const name = ref('')
const emailNotifications = ref(true)
const privacy = ref<'public' | 'private' | 'contacts'>('public')
const saving = ref(false)
const status = ref('')
const error = ref('')
const file = ref<File | null>(null)
const uploadStatus = ref('')
const uploadedUrl = ref('')

function syncFromUser() {
  name.value = auth.user?.name ?? ''
  emailNotifications.value = auth.user?.email_notifications ?? true
  const visibility = auth.user?.privacy_visibility
  privacy.value = visibility === 'private' || visibility === 'contacts' ? visibility : 'public'
}

async function save() {
  const patch: ProfilePatch = {
    name: name.value.trim(),
    email_notifications: emailNotifications.value,
    privacy_visibility: privacy.value,
  }
  saving.value = true
  status.value = ''
  error.value = ''
  try {
    await auth.updateProfile(patch)
    status.value = 'Preferences saved'
  } catch (e: any) {
    error.value = e?.message ?? 'Could not save preferences'
  } finally {
    saving.value = false
  }
}

async function upload() {
  if (!file.value) return
  uploadStatus.value = 'Uploading…'
  error.value = ''
  uploadedUrl.value = ''
  try {
    const res = await uploadFile(file.value)
    uploadStatus.value = 'File saved'
    uploadedUrl.value = res.url ?? `/api/files/${res.key}`
    file.value = null
  } catch (e: any) {
    uploadStatus.value = ''
    error.value = e?.message ?? 'Upload failed'
  }
}

async function removeAccount() {
  if (!window.confirm('Delete your account and all of its data? This cannot be undone.')) return
  error.value = ''
  try {
    await auth.deleteAccount()
    await router.push('/')
  } catch (e: any) {
    error.value = e?.message ?? 'Could not delete account'
  }
}

onMounted(async () => {
  if (!auth.initialized) await auth.fetchMe()
  syncFromUser()
})
</script>

<template>
  <AppShell>
    <div class="stack-lg" style="max-width: 48rem;">
      <header class="page-header">
        <p class="eyebrow">Settings</p>
        <h1 class="page-header__title" style="margin-top:var(--space-2)">Your preferences</h1>
        <p class="page-header__lead">Profile, privacy, notifications, and account data.</p>
      </header>

      <p v-if="error" class="form-error" role="alert">{{ error }}</p>
      <p v-if="status" class="form-success" role="status">{{ status }}</p>

      <form class="card stack" aria-labelledby="profile-heading" @submit.prevent="save">
        <div>
          <h2 id="profile-heading" class="section-card-title">Profile</h2>
          <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">How you appear to others.</p>
        </div>
        <div class="field">
          <label for="display-name">Display name</label>
          <input id="display-name" v-model="name" type="text" required maxlength="80" />
        </div>
        <div class="field">
          <label for="email">Email</label>
          <input id="email" type="email" :value="auth.user?.email ?? ''" disabled />
          <p class="field-hint">Email address changes are not available yet.</p>
        </div>

        <div>
          <h2 id="privacy-heading" class="section-card-title">Privacy</h2>
          <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">Control who can see your activity.</p>
        </div>
        <div class="field">
          <label for="visibility">Profile visibility</label>
          <select id="visibility" v-model="privacy">
            <option value="public">Public</option>
            <option value="private">Private</option>
            <option value="contacts">Contacts only</option>
          </select>
        </div>

        <div>
          <h2 id="notifications-heading" class="section-card-title">Notifications</h2>
          <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">Choose what reaches you.</p>
        </div>
        <label class="checkbox-row" for="email-notifs">
          <input id="email-notifs" v-model="emailNotifications" type="checkbox" />
          <span>
            <span style="display:block;color:var(--text);font-weight:500">Email notifications</span>
            <span style="display:block;font-size:var(--text-xs);color:var(--text-secondary);margin-top:2px">Receive occasional updates about activity that matters to you.</span>
          </span>
        </label>

        <div>
          <button class="btn btn-primary" type="submit" :disabled="saving">
            {{ saving ? 'Saving…' : 'Save preferences' }}
          </button>
        </div>
      </form>

      <section class="card stack" aria-labelledby="files-heading">
        <div>
          <h2 id="files-heading" class="section-card-title">Files</h2>
          <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">Private uploads, up to 2 MiB each.</p>
        </div>
        <div class="field">
          <label for="file-upload">Choose a file</label>
          <input id="file-upload" type="file" @change="file = ($event.target as HTMLInputElement).files?.[0] ?? null" />
        </div>
        <div class="row">
          <button class="btn btn-secondary btn-sm" type="button" :disabled="!file" @click="upload">Upload</button>
          <span v-if="uploadStatus" class="field-hint">{{ uploadStatus }}</span>
        </div>
        <p v-if="uploadedUrl" class="field-hint">
          Saved: <a :href="uploadedUrl" target="_blank" rel="noopener noreferrer">Open file</a>
        </p>
      </section>

      <section class="card stack" aria-labelledby="account-heading">
        <div>
          <h2 id="account-heading" class="section-card-title">Account</h2>
          <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">Permanently remove your account and its data.</p>
        </div>
        <div class="row">
          <button class="btn btn-danger btn-sm" type="button" @click="removeAccount">Delete account</button>
        </div>
      </section>
    </div>
  </AppShell>
</template>

<style scoped>
.section-card-title {
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 500;
  line-height: 1.2;
  color: var(--text);
}
</style>
