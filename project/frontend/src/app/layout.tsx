import type { Metadata } from 'next'
import './globals.css'

export const metadata: Metadata = {
  title: 'Distributed File System',
  description: 'Go backend + Next.js frontend',
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body>{children}</body>
    </html>
  )
}
