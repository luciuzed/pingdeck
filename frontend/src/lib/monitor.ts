import type { NewMonitor } from './api'

export const monitorLimit = 25
export const minimumInterval = 30
const maxInterval = 2_147_483_647 // PostgreSQL integer, in seconds

export function readMonitor(fields: FormData): NewMonitor {
  return {
    name: String(fields.get('name')).trim(),
    url: String(fields.get('url')).trim(),
    interval_sec: Number(fields.get('interval')),
    expected_code: Number(fields.get('code')),
  }
}

export function monitorError(monitor: NewMonitor) {
  const { name, url, interval_sec: seconds, expected_code: status } = monitor
  // The API limits UTF-8 bytes, which can exceed the character count.
  if (!name || new TextEncoder().encode(name).length > 120) {
    return 'Use a name between 1 and 120 bytes.'
  }
  if (!URL.canParse(url)) return 'Enter a complete URL, including https:// or http://.'

  const { protocol, username, password } = new URL(url)
  if (!['http:', 'https:'].includes(protocol) || username || password) {
    return 'Use an HTTP or HTTPS URL without credentials.'
  }
  if (!Number.isInteger(seconds) || seconds < minimumInterval || seconds > maxInterval) {
    return `Use a whole number of seconds, at least ${minimumInterval}.`
  }
  if (!Number.isInteger(status) || status < 100 || status > 599) {
    return 'Expected status must be 100–599.'
  }
  return ''
}
