'use client'

import { FileInfo } from '@/lib/api'
import { FileCard } from './file-card'

export function FileList({ files, loading, onFileDeleted }: {
  files: FileInfo[]
  loading: boolean
  onFileDeleted: () => void
}) {
  if (loading) return <div className="py-4">Loading...</div>
  if (files.length === 0) return <div className="py-4 text-gray-500">No files yet.</div>
  return (
    <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      {files.map(f => (
        <FileCard key={f.name} file={f} onDeleted={onFileDeleted} />
      ))}
    </div>
  )
}
