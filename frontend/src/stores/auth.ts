import { defineStore } from 'pinia'
import { api } from '../services/api'

export interface User {
  id: number
  name: string
  email: string
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null as User | null,
    loading: false,
    error: '' as string,
    initialized: false,
  }),
  actions: {
    async fetchMe() {
      if (this.initialized) return
      try {
        const res = await api.get<{ user: User }>('/api/auth/me')
        this.user = res.user
      } catch {
        this.user = null
      } finally {
        this.initialized = true
      }
    },
    async login(email: string, password: string) {
      this.loading = true
      this.error = ''
      try {
        const res = await api.post<{ user: User }>('/api/auth/login', { email, password })
        this.user = res.user
        this.initialized = true
      } catch (e: any) {
        this.error = e?.message ?? 'Login failed'
        throw e
      } finally {
        this.loading = false
      }
    },
    async signup(name: string, email: string, password: string) {
      this.loading = true
      this.error = ''
      try {
        const res = await api.post<{ user: User }>('/api/auth/signup', { name, email, password })
        this.user = res.user
        this.initialized = true
      } catch (e: any) {
        this.error = e?.message ?? 'Signup failed'
        throw e
      } finally {
        this.loading = false
      }
    },
    async logout() {
      await api.post('/api/auth/logout')
      this.user = null
      this.initialized = true
    },
  },
})
