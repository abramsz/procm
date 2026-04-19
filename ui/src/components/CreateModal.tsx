import { useState } from 'react'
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

interface CreateModalProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreated: () => void
}

export function CreateModal({ open, onOpenChange, onCreated }: CreateModalProps) {
  const [name, setName] = useState('')
  const [command, setCommand] = useState('')
  const [args, setArgs] = useState('')
  const [dir, setDir] = useState('')
  const [env, setEnv] = useState('')
  const [creating, setCreating] = useState(false)
  const [error, setError] = useState('')

  const resetForm = () => {
    setName('')
    setCommand('')
    setArgs('')
    setDir('')
    setEnv('')
    setError('')
  }

  const handleOpenChange = (newOpen: boolean) => {
    if (!newOpen) {
      resetForm()
    }
    onOpenChange(newOpen)
  }

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!name.trim() || !command.trim()) {
      setError('Name and Command are required')
      return
    }

    setCreating(true)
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
        env.split('\n').forEach((line) => {
          const [key, ...valueParts] = line.split('=')
          if (key && valueParts.length > 0) {
            envMap[key.trim()] = valueParts.join('=').trim()
          }
        })
        if (Object.keys(envMap).length > 0) {
          config.env = envMap
        }
      }

      const res = await fetch('/api/apps', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config),
      })
      const data = await res.json()

      if (!data.success) {
        setError(data.message || 'Failed to create app')
        return
      }

      resetForm()
      onCreated()
      handleOpenChange(false)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create app')
    } finally {
      setCreating(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-md">
        <form onSubmit={handleCreate}>
          <DialogHeader>
            <DialogTitle>Create New Application</DialogTitle>
            <DialogDescription>Add a new application to manage</DialogDescription>
          </DialogHeader>
          <div className="grid gap-4 py-4">
            <div className="grid gap-2">
              <Label htmlFor="name">
                Name <span className="text-destructive">*</span>
              </Label>
              <Input
                id="name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="my-app"
                disabled={creating}
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="command">
                Command <span className="text-destructive">*</span>
              </Label>
              <Input
                id="command"
                value={command}
                onChange={(e) => setCommand(e.target.value)}
                placeholder="node server.js"
                disabled={creating}
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="args">Arguments (optional, space or comma separated)</Label>
              <Input
                id="args"
                value={args}
                onChange={(e) => setArgs(e.target.value)}
                placeholder="--port 8080 --env production"
                disabled={creating}
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="dir">Working Directory (optional)</Label>
              <Input
                id="dir"
                value={dir}
                onChange={(e) => setDir(e.target.value)}
                placeholder="C:\path\to\app"
                disabled={creating}
              />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="env">Environment Variables (optional, KEY=VALUE per line)</Label>
              <Textarea
                id="env"
                value={env}
                onChange={(e) => setEnv(e.target.value)}
                placeholder="PORT=8080&#10;NODE_ENV=production"
                rows={3}
                disabled={creating}
              />
            </div>
            {error && <p className="text-sm text-destructive">{error}</p>}
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => handleOpenChange(false)} disabled={creating}>
              Cancel
            </Button>
            <Button type="submit" disabled={creating}>
              {creating ? 'Creating...' : 'Create'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
