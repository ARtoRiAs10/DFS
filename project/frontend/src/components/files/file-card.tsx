'use client'

import { useState } from 'react'
import { FileInfo, deleteFile, downloadFile } from '@/lib/api'
import { Card, CardContent, CardFooter, CardHeader } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Download, Trash2 } from 'lucide-react'
import { formatFileSize } from '@/lib/utils'

export function FileCard({ file, onDeleted }: { file: FileInfo, onDeleted: () => void }) {
  const [busy, setBusy] = useState(false)

  const onDownload = async () => {
    setBusy(true)
    try {
      const blob = await downloadFile(file.name)
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = file.name
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
    } finally {
      setBusy(false)
    }
  }

  const onDelete = async () => {
    if (!confirm(`Delete ${file.name}?`)) return
    setBusy(true)
    try {
      await deleteFile(file.name)
      onDeleted()
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card>
      <CardHeader>
        <div className="font-medium truncate" title={file.name}>{file.name}</div>
      </CardHeader>
      <CardContent>
        <div className="text-sm text-gray-600">Size: {formatFileSize(file.size || 0)}</div>
        <div className="text-sm text-gray-600">Type: {file.type || 'unknown'}</div>
      </CardContent>
      <CardFooter className="gap-2">
        <Button variant="outline" onClick={onDownload} disabled={busy}><Download className="h-4 w-4 mr-1" />Download</Button>
        <Button variant="destructive" onClick={onDelete} disabled={busy}><Trash2 className="h-4 w-4" /></Button>
      </CardFooter>
    </Card>
  )
}
