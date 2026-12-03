import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import { useAuthStore } from './stores/auth'
import './assets/main.css'

const app = createApp(App)
const pinia = createPinia()
app.use(pinia)

const auth = useAuthStore(pinia)

router.beforeEach(async (to) => {
  if (!auth.initialized) await auth.fetchMe()

  if (to.meta.requiresAuth === true && !auth.user) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }

  if ((to.name === 'login' || to.name === 'signup') && auth.user) {
    return { name: 'dashboard' }
  }
})

app.use(router)
app.mount('#app')
