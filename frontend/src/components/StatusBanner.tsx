import { useEffect, useState } from 'react'
import { Check, CircleDashed, Pause, TriangleAlert, X } from 'lucide-react'
import type { Status } from '../lib/api'
import { elapsed } from '../lib/format'

const states = {
  operational: { title: 'All systems operational', icon: Check },
  partial_outage: { title: 'Partial outage', icon: TriangleAlert },
  major_outage: { title: 'Major outage', icon: X },
  pending: { title: 'Waiting for checks', icon: CircleDashed },
  paused: { title: 'Monitoring paused', icon: Pause },
}

function Updated({ time }: { time: number }) {
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [])
  return <time dateTime={new Date(time).toISOString()}>Updated {elapsed(time, now)}</time>
}

function Pulse() {
  return (
    <svg className="pulse" viewBox="0 0 500 180" preserveAspectRatio="none" fill="none" aria-hidden="true">
      {Array.from({ length: 32 }, (_, i) => {
        const t = i / 31
        const y = 92 + 56 * t
        return (
          <path key={i}
            d={`M0 ${y} C98 ${y} 118 ${25 + t * 140} 204 ${74 + t * 46}
              S318 ${182 - t * 154} 392 ${88 - t * 22}
              S463 ${12 + t * 120} 530 ${37 + t * 102}`}
            stroke="currentColor" strokeWidth="1.15" opacity={0.85 - 0.56 * t} />
        )
      })}
    </svg>
  )
}

export default function StatusBanner({ status, updated }: { status: Status; updated: number }) {
  const active = status.monitors.filter(monitor => monitor.active)
  const online = active.filter(monitor => monitor.state === 'up').length
  const allPaused = active.length === 0 && status.monitors.length > 0
  const state = allPaused ? 'paused' : status.state
  const { title, icon: Icon } = states[state]
  return (
    <div className={'banner ' + state}>
      <Pulse />
      <div className="relative">
        <div className="headline">
          <span className="status-seal"><Icon strokeWidth={3} /></span>
          <h1 aria-live="polite">{title}</h1>
        </div>
        <div className="summary">
          {active.length > 0 && <span>{online} of {active.length} online</span>}
          <Updated time={updated} />
        </div>
      </div>
    </div>
  )
}
