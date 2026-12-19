import { useState } from 'react'
import type { Day } from '../lib/api'
import { bucket, dayLabel } from '../lib/format'

export default function UptimeBar({ days, name }: { days: Day[]; name: string }) {
  const [selected, select] = useState<number | null>(null)
  if (!days.length) return <div>No history</div>
  const last = days.length - 1
  const index = selected ?? last
  const label = dayLabel(days[index])

  return (
    <div className="strip" role="slider" tabIndex={0} aria-label={name + ' daily uptime in UTC'}
      aria-valuemin={1} aria-valuemax={days.length} aria-valuenow={index + 1} aria-valuetext={label}
      onPointerLeave={event => { if (event.pointerType === 'mouse') select(null) }}
      onBlur={() => select(null)}
      onFocus={() => select(current => current ?? last)}
      onKeyDown={event => {
        const keys: Record<string, number> = {
          ArrowLeft: index - 1, ArrowRight: index + 1, ArrowUp: index + 1, ArrowDown: index - 1,
          Home: 0, End: last,
        }
        if (event.key === 'Escape') select(null)
        if (Object.hasOwn(keys, event.key)) {
          event.preventDefault()
          select(Math.max(0, Math.min(last, keys[event.key])))
        }
      }}>
      {days.map((day, i) =>
        <span key={day.date} className={bucket(day)} data-active={i === selected}
          onPointerEnter={() => select(i)}
          onPointerDown={event => {
            event.currentTarget.parentElement?.focus({ preventScroll: true })
            select(i)
          }} />
      )}
      {selected !== null && (
        <div className="day-tip" style={{ left: `${Math.max(36, Math.min(64, (index + 0.5) * 100 / days.length))}%` }}>
          {label}
        </div>
      )}
    </div>
  )
}
