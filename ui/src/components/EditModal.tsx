import { useState, useEffect } from 'react'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import type { AppConfig } from '@/lib/api'

interface EditModalProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  app: AppConfig | null
  onUpdated: () => void
}

export function EditModal({ open, onOpenChange, app, onUpdated }: EditModalProps) {
  const [name, setName] = useState('')
  const [command, setCommand] = useState('')
  const [args, setArgs] = useState('')
  const [dir, setDir] = useState('')
  const [env, setEnv] = useState('')
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    if (app) {
      setName(app.name)
      setCommand(app.command)
      setArgs(app.args?.join(' ') || '')
      setDir(app.dir || '')
      setEnv(
        app.env
          ? Object.entries(app.env)
              .map(([k, v]) => `${k}=${v}`)
              .join('\n')
          : ''
      )
    }
  }, [app])

  const handleOpenChange = (newOpen: boolean) => {
    if (!newOpen) {
      setError('')
    }
    onOpenChange(newOpen)
  }

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!name.trim() || !command.trim()) {
      setError('Name and Command are required')
      return
    }

    setSaving(true)
    setError('')

    try {
      const config: AppConfig = {
        name: name.trim(),
        command: command.trim(),
      }

      if (args.trim()) {
        config.args = args.split(/[\s,]+/).filter(Boolean)
      }
      if (dir.trim()) {
        config.dir = dir.trim()
      }
      if (env.trim()) {
        const envMap: Record<string, string> = {}
        env.split('\n').forEach((line: string) => {
          const [key, ...valueParts] = line.split('=')
          if (key && valueParts.length > 0) {
            envMap[key.trim()] = valueParts.join('=').trim()
          }
        })
        if (Object.keys(envMap).length > 0) {
          config.env = envMap
        }
      }

      const res = await fetch(`/api/apps/${encodeURIComponent(name)}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config),
      })
      const data = await res.json()

      if (!data.success) {
        setError(data.message || 'Failed to update app')
        return
      }

      setError('')
      onUpdated()
      handleOpenChange(false)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to update app')
    } finally {
      setSaving(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-md">
        <form onSubmit={handleSave}>
          <DialogHeader>
            <DialogTitle>Edit Application</DialogTitle>
            <DialogDescription>Update application configuration</DialogDescription>
          </DialogHeader>
          <div className="grid gap-4 py-4">
            <div className="grid gap-2">
              <Label htmlFor="edit-name">Name</Label>
              <Input id="edit-name" value={name} disabled />
              <p className="text-xs text-muted-foreground">Name cannot be changed</p>
            </div>
            <div className="grid gap-2">
              <Label htmlFor="edit-command">
                Command <span className="text-destructive">*</span>
              </Label>
              <Input
                id="edit-command"
                value={command}
                onChange={(e) => setCommand(e.target.value)}
                placeholder="node server.js"
                disabled={saving}
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="edit-args">Arguments (optional, space or comma separated)</Label>
              <Input
                id="edit-args"
                value={args}
                onChange={(e) => setArgs(e.target.value)}
                placeholder="--port 8080 --env production"
                disabled={saving}
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="edit-dir">Working Directory (optional)</Label>
              <Input
                id="edit-dir"
                value={dir}
                onChange={(e) => setDir(e.target.value)}
                placeholder="C:\path\to\app"
                disabled={saving}
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="edit-env">Environment Variables (optional, KEY=VALUE per line)</Label>
              <Textarea
                id="edit-env"
                value={env}
                onChange={(e) => setEnv(e.target.value)}
                placeholder="PORT=8080&#10;NODE_ENV=production"
                rows={3}
                disabled={saving}
              />
            </div>
            {error && <p className="text-sm text-destructive">{error}</p>}
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => handleOpenChange(false)} disabled={saving}>
              Cancel
            </Button>
            <Button type="submit" disabled={saving}>
              {saving ? 'Saving...' : 'Save'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
