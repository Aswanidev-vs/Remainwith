<script setup lang="ts">
import AppShell from '../layouts/AppShell.vue'
</script>

<template>
  <AppShell>
    <div class="not-found">
      <p class="eyebrow">404</p>
      <h1 class="not-found__title">This page isn't here</h1>
      <p class="not-found__body">
        The page you were looking for doesn't exist or may have moved during the rebuild.
      </p>
      <div class="row" style="justify-content:center;margin-top:var(--space-5)">
        <RouterLink class="btn btn-primary" to="/">Go home</RouterLink>
        <RouterLink class="btn btn-secondary" to="/dashboard">Dashboard</RouterLink>
      </div>
    </div>
  </AppShell>
</template>

<style scoped>
.not-found {
  max-width: 32rem;
  margin: clamp(3rem, 8vw, 6rem) auto;
  text-align: center;
  padding: var(--space-6) 0;
}
.not-found__title {
  font-family: var(--font-display);
  font-size: var(--text-2xl);
  font-weight: 500;
  line-height: var(--leading-tight);
  letter-spacing: var(--tracking-display);
  color: var(--text);
  margin-top: var(--space-3);
  text-wrap: balance;
}
.not-found__body {
  margin-top: var(--space-4);
  font-size: var(--text-base);
  color: var(--text-secondary);
  line-height: var(--leading-relaxed);
}
</style>
