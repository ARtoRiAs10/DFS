'use client'

import { FileManager } from '@/components/files/file-manager'

export default function HomePage() {
  return (
    <div className="container mx-auto py-8">
      <h1 className="text-3xl font-bold mb-4">File Manager</h1>
      <FileManager />
    </div>
  )
}
