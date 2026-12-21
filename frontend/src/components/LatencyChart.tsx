import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { api, type Monitor, type Range } from '../lib/api'
import { latency, percent } from '../lib/format'

const dayMs = 24 * 60 * 60 * 1000
const ranges = ['24h', '7d'] as const
const clock = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit' })
const date = new Intl.DateTimeFormat('en-US', { month: 'short', day: 'numeric' })

export default function LatencyChart({ monitor }: { monitor: Monitor }) {
  const [range, setRange] = useState<Range>('24h')
  const { data, isError, refetch } = useQuery({
    queryKey: ['latency', monitor.id, range],
    queryFn: () => api.latency(monitor.id, range),
  })
  const gradientId = 'area-' + monitor.id
  const points = data?.map(point => ({ ...point, time: Date.parse(point.time) }))
  const uptime = range === '24h' ? monitor.uptime_24h : monitor.uptime_7d

  function renderChart() {
    if (isError) {
      return (
        <div className="chart-message">Couldn’t load response times.
          <button className="button" onClick={() => void refetch()}>Retry</button>
        </div>
      )
    }

    if (!points) return <p className="chart-message">Loading latency…</p>
    if (!points.length) return <p className="chart-message">No checks in this period.</p>

    return <ResponseTimePlot points={points} gradientId={gradientId} />
  }

  return (
    <div className="details">
      <div className="flex items-center justify-between">
        <h3>Response time</h3>
        <div className="ranges">
          {ranges.map(value => (
            <button key={value} aria-pressed={range === value} onClick={() => setRange(value)}>
              {value}
            </button>
          ))}
        </div>
      </div>
      {renderChart()}
      <div className="chart-meta flex flex-wrap justify-between gap-2">
        <span>{range} uptime <code>{percent(uptime)}</code></span>
        <span>Checks every {monitor.interval_sec}s</span>
      </div>
    </div>
  )
}

type PlotProps = {
  points: { time: number; latency_ms: number }[]
  gradientId: string
}

function ResponseTimePlot({ points, gradientId }: PlotProps) {
  const spanMs = points[points.length - 1].time - points[0].time
  const tickFormat = spanMs < dayMs ? clock : date

  return (
    <div className="chart">
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={points} margin={{ top: 10, right: 22, bottom: 0, left: 0 }}>
          <defs>
            <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="var(--accent)" stopOpacity={0.22} />
              <stop offset="100%" stopColor="var(--accent)" stopOpacity={0} />
            </linearGradient>
          </defs>
          <CartesianGrid stroke="var(--line)" vertical={false} strokeDasharray="3 5" />
          <XAxis dataKey="time" type="number" domain={['dataMin', 'dataMax']} scale="time"
            tickFormatter={value => tickFormat.format(value)} minTickGap={36} tickMargin={8}
            tickLine={false} axisLine={false} stroke="var(--muted)" />
          <YAxis tickFormatter={latency} allowDecimals={false} width={64}
            tickLine={false} axisLine={false} stroke="var(--muted)" />
          <Tooltip formatter={value => [latency(Number(value)), 'Latency']}
            labelFormatter={value => date.format(Number(value)) + ' · ' + clock.format(Number(value))}
            contentStyle={{ background: 'var(--panel)', border: '1px solid var(--line)', borderRadius: 8 }} />
          <Area dataKey="latency_ms" type="linear" stroke="var(--accent-ink)" strokeWidth={2}
            fill={`url(#${gradientId})`} dot={points.length === 1} isAnimationActive={false} />
        </AreaChart>
      </ResponsiveContainer>
    </div>
  )
}
