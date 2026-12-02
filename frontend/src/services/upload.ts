import { api } from './api'

export async function uploadFile(file: File): Promise<{ key: string; url?: string }> {
  // Phase 5 will replace with presigned/R2-backed flow.
  const form = new FormData()
  form.append('file', file)
  const res = await fetch('/api/uploads', { method: 'POST', body: form, credentials: 'include' })
  if (!res.ok) throw new Error(`Upload failed (${res.status})`)
  return res.json()
}

export async function getUploadMetadata(key: string) {
  return api.get<{ key: string; size?: number; contentType?: string }>(`/api/uploads/${encodeURIComponent(key)}`)
}
