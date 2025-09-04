import { NextResponse } from 'next/server'

const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'

export async function GET(_: Request, ctx: { params: { key: string } }) {
  const key = ctx.params.key
  const res = await fetch(`${API_BASE}/api/files/${encodeURIComponent(key)}`)
  const blob = await res.blob()
  return new NextResponse(blob, {
    status: res.status,
    headers: { 'Content-Type': 'application/octet-stream' }
  })
}

export async function DELETE(_: Request, ctx: { params: { key: string } }) {
  const key = ctx.params.key
  const res = await fetch(`${API_BASE}/api/files/${encodeURIComponent(key)}`, { method: 'DELETE' })
  const data = await res.json()
  return NextResponse.json(data, { status: res.status })
}
