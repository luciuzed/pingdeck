import type { Day } from './api'

export function host(url: string) {
  if (url === '/healthz') return 'Local API'
  try {
    return new URL(url).host
  } catch {
    return 'Unknown host'
  }
}

export function percent(value: number | null) {
  if (value === null) return '—'
  // Rounding must not turn a short outage into 100% uptime.
  if (value < 100 && value > 99.99) return '>99.99%'
  if (value > 0 && value < 0.01) return '<0.01%'
  return value.toFixed(2) + '%'
}

export function latency(milliseconds: number | null) {
  if (milliseconds === null) return '—'
  if (milliseconds < 1000) return Math.round(milliseconds) + ' ms'
  return (milliseconds / 1000).toFixed(2) + ' s'
}

export function bucket(day: Day) {
  if (!day.checks || day.uptime === null) return 'empty'
  if (day.uptime === 100) return 'up'
  return day.uptime === 0 ? 'down' : 'partial'
}

const date = new Intl.DateTimeFormat('en-US', {
  month: 'short', day: 'numeric', year: 'numeric', timeZone: 'UTC',
})

export function dayLabel(day: Day) {
  const label = date.format(new Date(day.date))
  if (bucket(day) === 'empty') return label + ' · No checks'
  const count = day.checks === 1 ? '1 check' : day.checks.toLocaleString() + ' checks'
  return `${label} · ${percent(day.uptime)} uptime · ${count}`
}

export function elapsed(updated: number, now: number) {
  const seconds = Math.max(0, Math.floor((now - updated) / 1000))
  if (seconds < 5) return 'just now'
  if (seconds < 60) return `${seconds}s ago`
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m ago`
  return `${Math.floor(seconds / 3600)}h ago`
}
