import { Button } from '@/components/ui/button'
import { RefreshCw, Plus, Sun, Moon } from 'lucide-react'

interface HeaderProps {
  appCount: number
  loading: boolean
  theme: 'light' | 'dark'
  onNewApp: () => void
  onRefresh: () => void
  onThemeChange: (theme: 'light' | 'dark') => void
}

export function Header({ appCount, loading, theme, onNewApp, onRefresh, onThemeChange }: HeaderProps) {
  const toggleTheme = () => {
    onThemeChange(theme === 'light' ? 'dark' : 'light')
  }

  return (
    <header className="border-b bg-card">
      <div className="container mx-auto flex items-center justify-between px-4 py-4">
        <div className="flex items-center gap-4">
          <h1 className="text-xl font-bold">ProcM</h1>
          <span className="rounded-full bg-muted px-3 py-1 text-sm text-muted-foreground">
            {appCount} app{appCount !== 1 ? 's' : ''}
          </span>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="icon" onClick={toggleTheme} title="Toggle theme">
            {theme === 'light' ? <Moon className="h-4 w-4" /> : <Sun className="h-4 w-4" />}
          </Button>
          <Button variant="outline" size="sm" onClick={onRefresh} disabled={loading}>
            <RefreshCw className={`h-4 w-4 ${loading ? 'animate-spin' : ''}`} />
            Refresh
          </Button>
          <Button size="sm" onClick={onNewApp}>
            <Plus className="h-4 w-4" />
            New App
          </Button>
        </div>
      </div>
    </header>
  )
}
