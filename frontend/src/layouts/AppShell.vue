<script setup lang="ts">
import { RouterLink } from 'vue-router'
</script>

<template>
  <div>
    <nav class="app-nav">
      <div class="container inner">
        <RouterLink class="brand" to="/">Remainwith</RouterLink>
        <div class="row">
          <RouterLink to="/dashboard">Dashboard</RouterLink>
          <RouterLink to="/journal">Journal</RouterLink>
          <RouterLink to="/groups">Groups</RouterLink>
          <RouterLink to="/settings">Settings</RouterLink>
          <RouterLink to="/login">Login</RouterLink>
        </div>
      </div>
    </nav>
    <main class="page">
      <div class="container">
        <slot />
      </div>
    </main>
  </div>
</template>
