const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'

export interface FileInfo {
  id: string
  name: string
  size: number
  type: string
}

export async function getFiles(): Promise<{ files: FileInfo[] }> {
  const res = await fetch('/api/files', { cache: 'no-store' })
  if (!res.ok) throw new Error('Failed to fetch files')
  return res.json()
}

export async function uploadFile(file: File) {
  const form = new FormData()
  form.append('file', file)
  const res = await fetch('/api/files', { method: 'POST', body: form })
  if (!res.ok) throw new Error('Upload failed')
  return res.json()
}

export async function downloadFile(key: string) {
  const res = await fetch(`/api/files/${encodeURIComponent(key)}`)
  if (!res.ok) throw new Error('Download failed')
  return res.blob()
}

export async function deleteFile(key: string) {
  const res = await fetch(`/api/files/${encodeURIComponent(key)}`, { method: 'DELETE' })
  if (!res.ok) throw new Error('Delete failed')
  return res.json()
}
