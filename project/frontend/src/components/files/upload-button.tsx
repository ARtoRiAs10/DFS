'use client'

import { useRef, useState } from 'react'
import { Button } from '@/components/ui/button'
import { uploadFile } from '@/lib/api'
import { Upload, Loader2 } from 'lucide-react'

export function UploadButton({ onUploadSuccess }: { onUploadSuccess?: () => void }) {
  const [busy, setBusy] = useState(false)
  const [status, setStatus] = useState<string | null>(null)
  const inputRef = useRef<HTMLInputElement>(null)

  const handleChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const f = e.target.files?.[0]
    if (!f) return
    try {
      setBusy(true)
      setStatus(`Uploading ${f.name}...`)
      await uploadFile(f)
      setStatus(`Uploaded ${f.name}`)
      onUploadSuccess?.()
    } catch {
      setStatus(`Failed to upload ${f?.name}`)
    } finally {
      setBusy(false)
      if (inputRef.current) inputRef.current.value = ''
      setTimeout(() => setStatus(null), 2000)
    }
  }

  return (
    <div className="space-y-3">
      <input ref={inputRef} type="file" onChange={handleChange} className="block" disabled={busy} />
      <Button onClick={() => inputRef.current?.click()} disabled={busy}>
        {busy ? <><Loader2 className="h-4 w-4 animate-spin mr-2" />Uploading...</> : <><Upload className="h-4 w-4 mr-2" />Choose File</>}
      </Button>
      {status && <div className="text-sm text-gray-600">{status}</div>}
    </div>
  )
}
