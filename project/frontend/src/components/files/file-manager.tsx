'use client'

import { useEffect, useState } from 'react'
import { getFiles, type FileInfo } from '@/lib/api'
import { UploadButton } from './upload-button'
import { FileList } from './file-list'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'

export function FileManager() {
  const [files, setFiles] = useState<FileInfo[]>([])
  const [loading, setLoading] = useState(true)

  const refresh = async () => {
    setLoading(true)
    try {
      const data = await getFiles()
      setFiles(data.files)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => { void refresh() }, [])

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader><CardTitle>Upload Files</CardTitle></CardHeader>
        <CardContent><UploadButton onUploadSuccess={refresh} /></CardContent>
      </Card>
      <Card>
        <CardHeader><CardTitle>Files</CardTitle></CardHeader>
        <CardContent>
          <FileList files={files} loading={loading} onFileDeleted={refresh} />
        </CardContent>
      </Card>
    </div>
  )
}
