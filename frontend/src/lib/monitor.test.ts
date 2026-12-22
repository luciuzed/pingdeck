import { expect, it } from 'vitest'
import { monitorError, readMonitor } from './monitor'

const monitor = { name: 'API', url: 'https://example.org', interval_sec: 60, expected_code: 200 }

it('trims the form and maps the fields to the API payload', () => {
  const fields = new FormData()
  fields.set('name', ' API ')
  fields.set('url', '  https://example.org ')
  fields.set('interval', '60')
  fields.set('code', '200')
  expect(readMonitor(fields)).toEqual(monitor)
})

it('accepts up to 120 UTF-8 bytes in the name', () => {
  const name = 'é'.repeat(60)
  expect(monitorError({ ...monitor, name })).toBe('')
  expect(monitorError({ ...monitor, name: name + 'a' })).toContain('120 bytes')
  expect(monitorError({ ...monitor, name: '' })).toContain('120 bytes')
})

it('requires a complete HTTP or HTTPS address without credentials', () => {
  expect(monitorError({ ...monitor, url: 'example.org' })).toContain('complete URL')
  expect(monitorError({ ...monitor, url: 'ftp://example.org' })).toContain('HTTP or HTTPS')
  expect(monitorError({ ...monitor, url: 'https://user@example.org' })).toContain('credentials')
  expect(monitorError({ ...monitor, url: 'http://example.org' })).toBe('')
})

it('accepts whole seconds within the database bounds', () => {
  for (const seconds of [30, 31, 2_147_483_647]) {
    expect(monitorError({ ...monitor, interval_sec: seconds })).toBe('')
  }
  for (const seconds of [29, 30.5, 2_147_483_648]) {
    expect(monitorError({ ...monitor, interval_sec: seconds })).toContain('seconds')
  }
})

it('accepts integer status codes from 100 through 599', () => {
  for (const code of [100, 200, 599]) {
    expect(monitorError({ ...monitor, expected_code: code })).toBe('')
  }
  for (const code of [99, 200.5, 600]) {
    expect(monitorError({ ...monitor, expected_code: code })).toContain('status')
  }
})
