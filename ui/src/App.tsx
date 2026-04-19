import { useState, useEffect, useCallback } from 'react'
import { Header } from '@/components/Header'
import { AppTable } from '@/components/AppTable'
import { CreateModal } from '@/components/CreateModal'
import { EditModal } from '@/components/EditModal'
import { LogsPanel } from '@/components/LogsPanel'
import type { App, AppConfig } from '@/lib/api'
import { fetchApps, startApp, stopApp, deleteApp } from '@/lib/api'

export default function App() {
  const [apps, setApps] = useState<App[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [theme, setTheme] = useState<'light' | 'dark'>('light')
  const [createModalOpen, setCreateModalOpen] = useState(false)
  const [editModalOpen, setEditModalOpen] = useState(false)
  const [editingApp, setEditingApp] = useState<AppConfig | null>(null)
  const [logsPanelOpen, setLogsPanelOpen] = useState(false)
  const [selectedApp, setSelectedApp] = useState<string | null>(null)

  // 初始化主题
  useEffect(() => {
    const savedTheme = localStorage.getItem('theme') as 'light' | 'dark' | null
    if (savedTheme) {
      setTheme(savedTheme)
      document.documentElement.classList.toggle('dark', savedTheme === 'dark')
    } else if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
      setTheme('dark')
      document.documentElement.classList.add('dark')
    }
  }, [])

  const handleThemeChange = (newTheme: 'light' | 'dark') => {
    setTheme(newTheme)
    localStorage.setItem('theme', newTheme)
    document.documentElement.classList.toggle('dark', newTheme === 'dark')
  }

  const loadApps = useCallback(async () => {
    try {
      setLoading(true)
      setError('')
      const data = await fetchApps()
      setApps(data)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch apps')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    loadApps()
  }, [loadApps])

  const handleStart = async (name: string) => {
    await startApp(name)
    await loadApps()
  }

  const handleStop = async (name: string) => {
    try {
      await stopApp(name)
      await loadApps()
    } catch (error) {
      alert('停止失败: ' + (error as Error).message)
    }
  }

  const handleDelete = async (name: string) => {
    const res = await deleteApp(name)
    if (!res.success) {
      throw new Error(res.message)
    }
    await loadApps()
  }

  const handleLogs = (name: string) => {
    setSelectedApp(name)
    setLogsPanelOpen(true)
  }

  const handleEdit = (app: App) => {
    setEditingApp(app.config)
    setEditModalOpen(true)
  }

  const handleCreated = () => {
    loadApps()
  }

  const handleUpdated = () => {
    loadApps()
  }

  return (
    <div className="min-h-screen bg-background">
      <Header
        appCount={apps.length}
        loading={loading}
        theme={theme}
        onNewApp={() => setCreateModalOpen(true)}
        onRefresh={loadApps}
        onThemeChange={handleThemeChange}
      />

      {error && (
        <div className="container mx-auto px-4 py-4">
          <div className="rounded-lg border border-destructive bg-destructive/10 p-4 text-destructive">
            {error}
          </div>
        </div>
      )}

      <AppTable
        apps={apps}
        loading={loading}
        onStart={handleStart}
        onStop={handleStop}
        onDelete={handleDelete}
        onLogs={handleLogs}
        onEdit={handleEdit}
      />

      <CreateModal
        open={createModalOpen}
        onOpenChange={setCreateModalOpen}
        onCreated={handleCreated}
      />

      <EditModal
        open={editModalOpen}
        onOpenChange={setEditModalOpen}
        app={editingApp}
        onUpdated={handleUpdated}
      />

      <LogsPanel
        open={logsPanelOpen}
        onOpenChange={setLogsPanelOpen}
        appName={selectedApp}
      />
    </div>
  )
}
