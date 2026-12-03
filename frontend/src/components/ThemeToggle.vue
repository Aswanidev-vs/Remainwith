<script setup lang="ts">
import { computed } from 'vue'
import { useTheme } from '../composables/useTheme'

const { theme, toggle } = useTheme()
const label = computed(() => theme.value === 'dark' ? 'Switch to light theme' : 'Switch to dark theme')
</script>

<template>
  <button class="icon-btn" type="button" :aria-label="label" :title="label" @click="toggle">
    <svg v-if="theme === 'dark'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2.5M12 19.5V22M4.22 4.22l1.77 1.77M17.95 17.95l1.83 1.83M2 12h2.5M19.5 12H22M4.22 19.78l1.77-1.77M17.95 6.05l1.83-1.83" />
    </svg>
    <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <path d="M21 12.79A9 9 0 1 1 11.21 3c.2 0 .4 0 .6.02A7 7 0 0 0 21 12.79Z" />
    </svg>
  </button>
</template>
