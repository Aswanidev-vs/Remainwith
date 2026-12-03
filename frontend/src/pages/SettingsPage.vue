<script setup lang="ts">
import AppShell from '../layouts/AppShell.vue'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
</script>

<template>
  <AppShell>
    <div class="stack-lg" style="max-width: 48rem;">
      <header class="page-header">
        <p class="eyebrow">Settings</p>
        <h1 class="page-header__title" style="margin-top:var(--space-2)">Your preferences</h1>
        <p class="page-header__lead">
          Profile, privacy, and notifications. These controls are scaffolding and will be wired to the backend in a later phase.
        </p>
      </header>

      <section class="card stack" aria-labelledby="profile-heading">
        <div>
          <h2 id="profile-heading" class="section-card-title">Profile</h2>
          <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">How you appear to others.</p>
        </div>
        <div class="field">
          <label for="display-name">Display name</label>
          <input id="display-name" type="text" :value="auth.user?.name ?? ''" placeholder="Pending API" disabled />
          <p class="field-hint">Profile editing will be available when the account API is connected.</p>
        </div>
        <div class="field">
          <label for="email">Email</label>
          <input id="email" type="email" :value="auth.user?.email ?? ''" placeholder="Pending API" disabled />
        </div>
      </section>

      <section class="card stack" aria-labelledby="privacy-heading">
        <div>
          <h2 id="privacy-heading" class="section-card-title">Privacy</h2>
          <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">Control who can see your activity.</p>
        </div>
        <div class="field">
          <label for="visibility">Profile visibility</label>
          <select id="visibility" disabled>
            <option>Public</option>
            <option>Private</option>
            <option>Contacts only</option>
          </select>
          <p class="field-hint">Privacy controls will be enforced server-side when the backend lands.</p>
        </div>
      </section>

      <section class="card stack" aria-labelledby="notifications-heading">
        <div>
          <h2 id="notifications-heading" class="section-card-title">Notifications</h2>
          <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">Choose what reaches you. Transactional email is powered by Resend when configured.</p>
        </div>
        <label class="checkbox-row" for="email-notifs">
          <input id="email-notifs" type="checkbox" checked disabled />
          <span>
            <span style="display:block;color:var(--text);font-weight:500">Email notifications</span>
            <span style="display:block;font-size:var(--text-xs);color:var(--text-secondary);margin-top:2px">Receive occasional updates about activity that matters to you.</span>
          </span>
        </label>
        <div class="notice-muted" style="font-size:var(--text-sm);color:var(--text-secondary);padding:var(--space-3) var(--space-4);background:var(--surface-muted);border:1px solid var(--border-subtle);border-radius:var(--radius-sm);">
          <strong style="color:var(--text);font-weight:500;">Waitlist emails</strong> — confirmation emails are sent through Resend when <code>RESEND_API_KEY</code> and <code>RESEND_FROM</code> are configured on the backend.
        </div>
      </section>

      <section class="card stack" aria-labelledby="account-heading">
        <div>
          <h2 id="account-heading" class="section-card-title">Account</h2>
          <p class="muted" style="font-size:var(--text-sm);margin-top:var(--space-1)">Account management actions.</p>
        </div>
        <div class="row">
          <button class="btn btn-danger btn-sm" type="button" disabled>Delete account</button>
          <span class="field-hint">Available when account APIs are connected.</span>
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
