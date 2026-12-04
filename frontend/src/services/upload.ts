import { api } from './api'

const BASE = import.meta.env.VITE_API_BASE ?? ''

export async function uploadFile(file: File): Promise<{ key: string; url?: string }> {
  // D1-backed file storage (free tier). R2 can be added later if dashboard-enabled.
  const form = new FormData()
  form.append('file', file)
  const res = await fetch(`${BASE}/api/uploads`, { method: 'POST', body: form, credentials: 'include' })
  if (!res.ok) throw new Error(`Upload failed (${res.status})`)
  return res.json()
}

export async function getUploadMetadata(key: string) {
  return api.get<{ key: string; size?: number; contentType?: string }>(`/api/uploads/${encodeURIComponent(key)}`)
}
