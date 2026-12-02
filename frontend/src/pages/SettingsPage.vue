<script setup lang="ts">
import AppShell from '../layouts/AppShell.vue'
</script>

<template>
  <AppShell>
    <div class="card stack" style="max-width:720px">
      <h1 style="margin:0">Settings</h1>
      <p class="muted" style="margin:0">Phase 3 scaffold. Profile, privacy, notifications, and account controls will be wired in Phase 4.</p>
      <div><label>Display name</label><input placeholder="Pending API" disabled /></div>
      <div><label>Privacy visibility</label><select disabled><option>public</option><option>private</option><option>contacts</option></select></div>
      <div class="row"><input type="checkbox" checked disabled style="width:auto" /><span>Email notifications</span></div>
    </div>
  </AppShell>
</template>
