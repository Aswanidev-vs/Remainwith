import { defineStore } from 'pinia'
import { api } from '../services/api'

export interface User {
  id: number
  name: string
  email: string
  email_notifications?: boolean
  privacy_visibility?: string
  created_at?: string
  updated_at?: string
}

export type ProfilePatch = {
  name?: string
  email_notifications?: boolean
  privacy_visibility?: 'public' | 'private' | 'contacts'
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
    async refresh() {
      try {
        const res = await api.get<{ user: User }>('/api/auth/me')
        this.user = res.user
        this.initialized = true
      } catch {
        this.user = null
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
    async updateProfile(patch: ProfilePatch) {
      this.loading = true
      this.error = ''
      try {
        const res = await api.put<{ user: User }>('/api/users/me', patch)
        this.user = res.user
        return res.user
      } catch (e: any) {
        this.error = e?.message ?? 'Could not save preferences'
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
    async deleteAccount() {
      await api.del('/api/users/me')
      this.user = null
      this.initialized = true
    },
  },
})
