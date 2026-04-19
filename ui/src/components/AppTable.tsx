import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Play, Square, Trash2, FileText, Pencil } from 'lucide-react'
import type { App } from '@/lib/api'

interface AppTableProps {
  apps: App[]
  loading: boolean
  onStart: (name: string) => Promise<void>
  onStop: (name: string) => Promise<void>
  onDelete: (name: string) => Promise<void>
  onLogs: (name: string) => void
  onEdit: (app: App) => void
}

export function AppTable({ apps, loading, onStart, onStop, onDelete, onLogs, onEdit }: AppTableProps) {
  const [actionLoading, setActionLoading] = useState<string | null>(null)
  const [deleteConfirm, setDeleteConfirm] = useState<string | null>(null)

  // 按 Name 排序
  const sortedApps = [...apps].sort((a, b) => a.config.name.localeCompare(b.config.name))

  const handleStart = async (name: string) => {
    setActionLoading(name)
    try {
      await onStart(name)
    } finally {
      setActionLoading(null)
    }
  }

  const handleStop = async (name: string) => {
    setActionLoading(name)
    try {
      await onStop(name)
    } finally {
      setActionLoading(null)
    }
  }

  const handleDelete = async (name: string) => {
    if (deleteConfirm !== name) {
      setDeleteConfirm(name)
      return
    }
    setActionLoading(name)
    try {
      await onDelete(name)
      setDeleteConfirm(null)
    } finally {
      setActionLoading(null)
    }
  }

  const getStatusColor = (status: App['status']) => {
    switch (status) {
      case 'running':
        return 'text-green-600'
      case 'stopped':
      case 'exited':
        return 'text-muted-foreground'
      case 'starting':
        return 'text-yellow-600'
      default:
        return 'text-muted-foreground'
    }
  }

  if (loading && apps.length === 0) {
    return (
      <div className="flex h-64 items-center justify-center">
        <p className="text-muted-foreground">Loading...</p>
      </div>
    )
  }

  if (apps.length === 0) {
    return (
      <div className="flex h-64 flex-col items-center justify-center gap-4">
        <p className="text-lg text-muted-foreground">No applications</p>
        <p className="text-sm text-muted-foreground">Click "New App" to create your first application</p>
      </div>
    )
  }

  return (
    <div className="container mx-auto px-4 py-6">
      <div className="rounded-lg border bg-card">
        <table className="w-full">
          <thead>
            <tr className="border-b bg-muted/50">
              <th className="px-4 py-3 text-left text-sm font-medium">Name</th>
              <th className="px-4 py-3 text-left text-sm font-medium">Command</th>
              <th className="px-4 py-3 text-left text-sm font-medium">Status</th>
              <th className="px-4 py-3 text-left text-sm font-medium">PID</th>
              <th className="px-4 py-3 text-left text-sm font-medium">Started</th>
              <th className="px-4 py-3 text-right text-sm font-medium">Actions</th>
            </tr>
          </thead>
          <tbody>
            {sortedApps.map((app) => (
              <tr key={app.config.name} className="border-b last:border-0 hover:bg-muted/30">
                <td className="px-4 py-3 font-medium">{app.config.name}</td>
                <td className="px-4 py-3 font-mono text-sm">
                  {app.config.command} {app.config.args?.join(' ')}
                </td>
                <td className={`px-4 py-3 ${getStatusColor(app.status)}`}>
                  {app.status}
                </td>
                <td className="px-4 py-3">{app.pid || '-'}</td>
                <td className="px-4 py-3 text-sm text-muted-foreground">
                  {app.start_time ? new Date(app.start_time).toLocaleString() : '-'}
                </td>
                <td className="px-4 py-3">
                  <div className="flex justify-end gap-1">
                    {app.status === 'running' ? (
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => handleStop(app.config.name)}
                        disabled={actionLoading === app.config.name}
                        title="Stop"
                      >
                        <Square className="h-4 w-4" />
                      </Button>
                    ) : (
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => handleStart(app.config.name)}
                        disabled={actionLoading === app.config.name}
                        title="Start"
                      >
                        <Play className="h-4 w-4" />
                      </Button>
                    )}
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => onLogs(app.config.name)}
                      title="Logs"
                    >
                      <FileText className="h-4 w-4" />
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => onEdit(app)}
                      title="Edit"
                    >
                      <Pencil className="h-4 w-4" />
                    </Button>
                    <Button
                      variant={deleteConfirm === app.config.name ? 'destructive' : 'ghost'}
                      size="icon"
                      onClick={() => handleDelete(app.config.name)}
                      disabled={actionLoading === app.config.name}
                      title={deleteConfirm === app.config.name ? 'Click again to confirm' : 'Delete'}
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}
