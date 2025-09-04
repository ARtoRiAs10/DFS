import { NextResponse } from 'next/server'

const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'

export async function GET() {
  const res = await fetch(`${API_BASE}/api/files`, { cache: 'no-store' })
  const data = await res.json()
  return NextResponse.json(data, { status: res.status })
}

export async function POST(request: Request) {
  const form = await request.formData()
  const file = form.get('file') as Blob | null
  if (!file) {
    return NextResponse.json({ error: 'No file provided' }, { status: 400 })
  }
  const proxy = new FormData()
  proxy.append('file', file)
  const res = await fetch(`${API_BASE}/api/files`, { method: 'POST', body: proxy })
  const data = await res.json()
  return NextResponse.json(data, { status: res.status })
}
