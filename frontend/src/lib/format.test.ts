import { describe, expect, it } from 'vitest'
import { bucket, dayLabel, elapsed, host, latency, percent } from './format'

describe('daily history', () => {
  const day = { date: '2026-03-01', checks: 10, uptime: 100 }

  it('keeps missing data separate from downtime', () => {
    expect(bucket({ ...day, checks: 0 })).toBe('empty')
    expect(bucket({ ...day, uptime: null })).toBe('empty')
    expect(bucket({ ...day, uptime: 0 })).toBe('down')
    expect(bucket({ ...day, uptime: 99.999 })).toBe('partial')
    expect(bucket(day)).toBe('up')
  })

  it('uses the UTC date and reports check counts', () => {
    expect(dayLabel(day)).toBe('Mar 1, 2026 · 100.00% uptime · 10 checks')
    expect(dayLabel({ ...day, checks: 1 })).toMatch(/1 check$/)
    expect(dayLabel({ ...day, checks: 0 })).toBe('Mar 1, 2026 · No checks')
  })
})

it('does not round short outages away', () => {
  expect(percent(null)).toBe('—')
  expect(percent(99.999)).toBe('>99.99%')
  expect(percent(0.001)).toBe('<0.01%')
  expect(percent(0)).toBe('0.00%')
})

it('keeps units and missing latency distinct', () => {
  expect(latency(null)).toBe('—')
  expect(latency(0)).toBe('0 ms')
  expect(latency(12.8)).toBe('13 ms')
  expect(latency(1750)).toBe('1.75 s')
})

it('shows only the host and handles the local health check', () => {
  expect(host('https://example.com:8443/a?test=1')).toBe('example.com:8443')
  expect(host('/healthz')).toBe('Local API')
})

it('formats the time since a successful refresh', () => {
  expect(elapsed(5000, 4500)).toBe('just now')
  expect(elapsed(1000, 12000)).toBe('11s ago')
  expect(elapsed(0, 61000)).toBe('1m ago')
  expect(elapsed(0, 3600000)).toBe('1h ago')
})
