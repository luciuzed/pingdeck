import { lazy, Suspense, useId, useState } from 'react'
import { ChevronDown, Globe } from 'lucide-react'
import cloudflare from 'simple-icons/icons/cloudflare.svg'
import github from 'simple-icons/icons/github.svg'
import type { Monitor } from '../lib/api'
import { host, latency, percent } from '../lib/format'
import UptimeBar from './UptimeBar'

const LatencyChart = lazy(() => import('./LatencyChart'))
const labels = { up: 'Operational', down: 'Down', paused: 'Paused', pending: 'Pending' }

function serviceIcon(url: string, hostname: string) {
  if (url === '/healthz') return <span className="brand-mark" />
  const domain = hostname.replace(/^www\./, '')
  if (domain === 'github.com') return <img className="github" src={github} alt="" />
  if (domain === 'cloudflare.com') return <img className="cloud" src={cloudflare} alt="" />
  return <Globe />
}

export default function MonitorCard({ monitor }: { monitor: Monitor }) {
  const [open, setOpen] = useState(false)
  const panel = useId()
  const { name, url, state, days } = monitor
  const hostname = host(url)

  return (
    <article className={'card ' + state}>
      <div className="monitor-row">
        <button className="identity" aria-expanded={open} aria-controls={panel}
          onClick={() => setOpen(!open)} aria-label={`${name}, ${state}, response times`}>
          <span className="service-icon">{serviceIcon(url, hostname)}</span>
          <span className="min-w-0">
            <strong className="block truncate" title={name}>{name}</strong>
            <span className="hostname truncate">{hostname}</span>
          </span>
        </button>
        <span className="state-label">
          <span className="dot" />
          {labels[state]}
        </span>
        <UptimeBar days={days} name={name} />
        <div className="stat">
          <span>30d uptime</span>
          <strong>{percent(monitor.uptime_30d)}</strong>
        </div>
        <div className="stat latency" title="Average latency over the last 24 hours">
          <span>Avg. latency</span>
          <strong>{latency(monitor.avg_latency_ms_24h)}</strong>
        </div>
        <ChevronDown aria-hidden="true" className="chevron" size={18} />
      </div>
      <div id={panel} hidden={!open}>
        {open && <Suspense fallback={<p className="chart-message">Loading latency…</p>}>
          <LatencyChart monitor={monitor} />
        </Suspense>}
      </div>
    </article>
  )
}
