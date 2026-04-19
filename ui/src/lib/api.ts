const BASE_URL = ''

export interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
}

export interface AppConfig {
  name: string
  command: string
  args?: string[]
  dir?: string
  env?: Record<string, string>
}

export interface App {
  config: AppConfig
  pid: number
  status: 'running' | 'stopped' | 'exited' | 'starting'
  exit_code: number
  start_time: string
  restarts: number
}

async function request<T>(url: string, options?: RequestInit): Promise<ApiResponse<T>> {
  const response = await fetch(`${BASE_URL}${url}`, {
    headers: {
      'Content-Type': 'application/json',
    },
    ...options,
  })
  if (!response.ok) {
    throw new Error(`HTTP error! status: ${response.status}`)
  }
  return response.json()
}

export async function fetchApps(): Promise<App[]> {
  const res = await request<App[]>('/api/apps')
  if (!res.success) {
    throw new Error(res.message)
  }
  return res.data || []
}

export async function startApp(name: string): Promise<void> {
  const res = await request<null>(`/api/apps/${encodeURIComponent(name)}/start`, {
    method: 'POST',
  })
  if (!res.success) {
    throw new Error(res.message)
  }
}

export async function stopApp(name: string): Promise<void> {
  const res = await request<null>(`/api/apps/${encodeURIComponent(name)}/stop`, {
    method: 'POST',
  })
  if (!res.success) {
    throw new Error(res.message)
  }
}

export async function fetchLogs(name: string, lines: number = 50): Promise<string> {
  const res = await fetch(
    `${BASE_URL}/api/apps/${encodeURIComponent(name)}/logs?lines=${lines}&follow=false`
  )
  if (!res.ok) {
    throw new Error(`HTTP error! status: ${res.status}`)
  }
  const data = await res.json() as ApiResponse<string>
  if (!data.success) {
    throw new Error(data.message)
  }
  return data.data || ''
}

export async function createApp(config: AppConfig): Promise<ApiResponse<AppConfig>> {
  const res = await fetch(`${BASE_URL}/api/apps`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(config),
  })
  return res.json()
}

export async function deleteApp(name: string): Promise<ApiResponse<null>> {
  const res = await fetch(`${BASE_URL}/api/apps/${encodeURIComponent(name)}`, { method: 'DELETE' })
  return res.json()
}

export function streamLogs(
  name: string,
  onMessage: (line: string) => void,
  onError?: (error: Event) => void
): EventSource {
  const url = `${BASE_URL}/api/apps/${encodeURIComponent(name)}/logs?lines=50&follow=true`
  const es = new EventSource(url)

  es.onmessage = (event) => {
    onMessage(event.data)
  }

  es.onerror = (error) => {
    if (onError) {
      onError(error)
    }
  }

  return es
}
