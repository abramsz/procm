import { useEffect, useRef, useState } from 'react'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Terminal, RefreshCw } from 'lucide-react'

interface LogsPanelProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  appName: string | null
}

export function LogsPanel({ open, onOpenChange, appName }: LogsPanelProps) {
  const [logs, setLogs] = useState<string[]>([])
  const [loading, setLoading] = useState(false)
  const [following, setFollowing] = useState(true)
  const [error, setError] = useState('')
  const logsEndRef = useRef<HTMLDivElement>(null)
  const eventSourceRef = useRef<EventSource | null>(null)
  const initializedRef = useRef(false)
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  const setupSSE = () => {
    // 防止 StrictMode 重复初始化
    if (initializedRef.current) return
    initializedRef.current = true

    if (!open || !appName) return

    setLoading(true)
    setError('')

    // Close existing connection
    if (eventSourceRef.current) {
      eventSourceRef.current.close()
    }

    // SSE for live logs (includes initial history)
    const es = new EventSource(
      `/api/apps/${encodeURIComponent(appName)}/logs?lines=50&follow=true`
    )
    eventSourceRef.current = es

    es.onmessage = (event) => {
      setLogs((prev) => [...prev.slice(-500), event.data])
    }

    es.onerror = () => {
      // SSE errors are expected when connection closes
    }
  }

  useEffect(() => {
    setupSSE()
    return () => {
      initializedRef.current = false
      if (eventSourceRef.current) {
        eventSourceRef.current.close()
        eventSourceRef.current = null
      }
    }
  }, [open, appName])

  useEffect(() => {
    if (following && logsEndRef.current) {
      logsEndRef.current.scrollIntoView({ behavior: 'smooth' })
    }
  }, [logs, following])

  const refreshLogs = () => {
    // 重新连接 SSE
    initializedRef.current = false
    setLogs([])
    if (eventSourceRef.current) {
      eventSourceRef.current.close()
      eventSourceRef.current = null
    }
    setupSSE()
  }

  const handleOpenChange = (newOpen: boolean) => {
    if (!newOpen) {
      if (eventSourceRef.current) {
        eventSourceRef.current.close()
        eventSourceRef.current = null
      }
      setLogs([])
      setError('')
      setFollowing(true)
      initializedRef.current = false
    }
    onOpenChange(newOpen)
  }

  const handleScroll = (e: React.UIEvent<HTMLTextAreaElement>) => {
    const target = e.target as HTMLTextAreaElement
    const isAtBottom = target.scrollHeight - target.scrollTop - target.clientHeight < 50
    setFollowing(isAtBottom)
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="max-w-4xl max-h-[80vh] flex flex-col">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Terminal className="h-5 w-5" />
            Logs: {appName}
          </DialogTitle>
          <DialogDescription>Application log output</DialogDescription>
        </DialogHeader>

        <div className="flex-1 overflow-hidden flex flex-col min-h-0">
          <div className="flex items-center justify-between mb-2">
            <Button
              variant="outline"
              size="sm"
              onClick={refreshLogs}
              disabled={loading}
            >
              <RefreshCw className={`h-4 w-4 ${loading ? 'animate-spin' : ''}`} />
              Refresh
            </Button>
            <label className="flex items-center gap-2 text-sm text-muted-foreground">
              <input
                type="checkbox"
                checked={following}
                onChange={(e) => setFollowing(e.target.checked)}
              />
              Auto-scroll
            </label>
          </div>

          {error && (
            <p className="text-sm text-destructive mb-2">{error}</p>
          )}

          <textarea
            ref={textareaRef}
            value={logs.join('\n')}
            readOnly
            onScroll={handleScroll}
            className="flex-1 min-h-[300px] bg-muted rounded-lg p-4 font-mono text-sm resize-none focus:outline-none focus:ring-1 focus:ring-ring"
            placeholder={loading ? 'Loading logs...' : 'No logs available'}
          />

          <div ref={logsEndRef} />
        </div>
      </DialogContent>
    </Dialog>
  )
}
