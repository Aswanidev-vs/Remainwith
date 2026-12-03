import { onMounted, ref, watch } from 'vue'

export type Theme = 'light' | 'dark'

const theme = ref<Theme>('light')
let initialized = false
let media: MediaQueryList | null = null

function applyTheme(next: Theme) {
  theme.value = next
  document.documentElement.dataset.theme = next
  const meta = document.querySelector('meta[name="theme-color"]')
  if (meta) meta.setAttribute('content', next === 'dark' ? '#141613' : '#F7F6F3')
}

function getPreferred(): Theme {
  const stored = localStorage.getItem('rw-theme')
  if (stored === 'light' || stored === 'dark') return stored
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

function handleSystemChange(e: MediaQueryListEvent) {
  if (localStorage.getItem('rw-theme')) return
  applyTheme(e.matches ? 'dark' : 'light')
}

export function useTheme() {
  onMounted(() => {
    if (!initialized) {
      applyTheme(getPreferred())
      media = window.matchMedia('(prefers-color-scheme: dark)')
      media.addEventListener('change', handleSystemChange)
      initialized = true
    } else {
      // keep local ref in sync
      const current = document.documentElement.dataset.theme
      if (current === 'light' || current === 'dark') theme.value = current
    }
  })

  function toggle() {
    const next: Theme = theme.value === 'dark' ? 'light' : 'dark'
    localStorage.setItem('rw-theme', next)
    applyTheme(next)
  }

  return { theme, toggle }
}
