export interface Day {
  date: string
  uptime: number | null
  checks: number
}

export interface Monitor {
  id: number
  name: string
  url: string
  active: boolean
  interval_sec: number
  expected_code: number
  state: 'up' | 'down' | 'pending' | 'paused'
  last_check: string | null
  uptime_24h: number | null
  uptime_7d: number | null
  uptime_30d: number | null
  avg_latency_ms_24h: number | null
  days: Day[]
}

export interface Status {
  state: 'operational' | 'partial_outage' | 'major_outage' | 'pending'
  monitors: Monitor[]
}

export type Range = '24h' | '7d'
export type Point = { time: string; latency_ms: number }
export type NewMonitor = Pick<Monitor, 'name' | 'url' | 'interval_sec' | 'expected_code'>

export class Unauthorized extends Error {}

type RequestOptions = {
  token?: string
  method?: 'GET' | 'POST' | 'PATCH' | 'DELETE'
  body?: object
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const { token, method = 'GET', body } = options
  const headers = new Headers()
  if (token) headers.set('Authorization', 'Bearer ' + token)
  if (body) headers.set('Content-Type', 'application/json')

  let response: Response
  try {
    response = await fetch('/api' + path, {
      method,
      headers,
      body: JSON.stringify(body),
      signal: AbortSignal.timeout(12_000),
    })
  } catch {
    throw new Error('Could not reach the API. Check your connection and try again.')
  }

  if (response.status === 401) {
    throw new Unauthorized('Invalid admin token. Check it and try again.')
  }
  if (response.status === 204) return undefined as T
  const data = await response.json().catch(() => null)
  if (!response.ok || data === null) {
    throw new Error(data?.error || 'The API is unavailable. Please try again.')
  }
  return data
}

export const api = {
  status: () => request<Status>('/status'),
  latency: (id: number, range: Range) => request<Point[]>(`/monitors/${id}/latency?range=${range}`),
  verify: (token: string) => request<void>('/admin/session', { token }),
  add: (token: string, monitor: NewMonitor) => request<Monitor>('/monitors', { method: 'POST', token, body: monitor }),
  setActive: (token: string, id: number, active: boolean) =>
    request<Monitor>(`/monitors/${id}`, { method: 'PATCH', token, body: { active } }),
  remove: (token: string, id: number) => request<void>(`/monitors/${id}`, { method: 'DELETE', token }),
}
