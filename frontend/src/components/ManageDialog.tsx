import { useEffect, useRef, useState, type FormEvent } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, LockKeyhole, LogOut, Pause, Play, Plus, Trash2, X } from 'lucide-react'
import { api, Unauthorized, type Monitor } from '../lib/api'
import { host } from '../lib/format'

type Props = { monitors: Monitor[]; onClose: () => void }

function savedToken() {
  try {
    return sessionStorage.getItem('pingdeck-token') || ''
  } catch {
    return ''
  }
}

function saveToken(token: string) {
  try {
    if (token) sessionStorage.setItem('pingdeck-token', token)
    else sessionStorage.removeItem('pingdeck-token')
  } catch {
    // With storage disabled, closing the dialog signs you out.
  }
}

export default function ManageDialog({ monitors, onClose }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  const client = useQueryClient()
  const [token, setToken] = useState(savedToken)
  const [adding, setAdding] = useState(false)
  const [deleting, setDeleting] = useState<Monitor>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    const element = dialog.current!
    element.showModal()
    element.querySelector('input')?.focus()
    return () => element.close()
  }, [])

  function back() {
    setError('')
    setAdding(false)
    setDeleting(undefined)
  }

  function signOut() {
    saveToken('')
    setToken('')
    back()
  }

  async function submit(action: () => Promise<unknown>) {
    setBusy(true)
    setError('')
    try {
      await action()
      await client.invalidateQueries({ queryKey: ['status'] })
      back()
    } catch (err) {
      if (err instanceof Unauthorized) signOut()
      setError(err instanceof Error ? err.message : 'Could not save changes.')
    } finally {
      setBusy(false)
    }
  }

  function login(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const value = String(new FormData(event.currentTarget).get('token')).trim()
    if (!value) return setError('Enter your admin token.')
    void submit(async () => {
      await api.verify(value)
      saveToken(value)
      setToken(value)
    })
  }

  function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const name = String(fields.get('name')).trim()
    const url = String(fields.get('url')).trim()
    const interval = Number(fields.get('interval'))
    const code = Number(fields.get('code'))
    if (!name || new TextEncoder().encode(name).length > 120) return setError('Use a name between 1 and 120 bytes.')
    if (!URL.canParse(url)) return setError('Enter a complete URL, including https:// or http://.')
    const parsed = new URL(url)
    if (!['http:', 'https:'].includes(parsed.protocol) || parsed.username || parsed.password) {
      return setError('Use an HTTP or HTTPS URL without credentials.')
    }
    if (!Number.isInteger(interval) || interval < 30 || interval > 2147483647) {
      return setError('Use a whole number of seconds, at least 30.')
    }
    if (!Number.isInteger(code) || code < 100 || code > 599) return setError('Expected status must be 100–599.')
    void submit(() => api.add(token, { name, url, interval_sec: interval, expected_code: code }))
  }

  const title = adding ? 'Add monitor' : deleting ? 'Delete monitor?' : 'Manage monitors'
  return (
    <dialog ref={dialog} aria-labelledby="dialog-title" onCancel={onClose}
      onClick={event => { if (event.target === event.currentTarget) onClose() }}>
      <div className="modal">
        <div className="flex items-center gap-2">
          {(adding || deleting) && <button className="icon-button" aria-label="Back" onClick={back} disabled={busy}>
            <ArrowLeft />
          </button>}
          <h2 id="dialog-title" className="grow">{title}</h2>
          <button className="icon-button" aria-label="Close" onClick={onClose}><X /></button>
        </div>
        {!token ? (
          <form onSubmit={login}>
            <p>Enter your admin token to make changes. It stays in this tab until you sign out or close the tab.</p>
            <label>Admin token
              <input autoFocus name="token" type="password" autoComplete="off" placeholder="Enter token" />
            </label>
            <button className="button primary" disabled={busy}><LockKeyhole />{busy ? 'Checking…' : 'Continue'}</button>
          </form>
        ) : adding ? (
          <form onSubmit={add} noValidate>
            <label>Name<input autoFocus name="name" placeholder="Public API" /></label>
            <label>URL<input name="url" type="url" placeholder="https://api.example.com/health" /></label>
            <div className="grid grid-cols-2 gap-4">
              <label>Interval (seconds)<input name="interval" type="number" min="30" defaultValue={60} /></label>
              <label>Expected status<input name="code" type="number" min="100" max="599" defaultValue={200} /></label>
            </div>
            <p>Only public HTTP and HTTPS addresses can be checked.</p>
            <button className="button primary" disabled={busy}><Plus />Add monitor</button>
          </form>
        ) : deleting ? (
          <div className="grid gap-5">
            <p>This will permanently delete <strong>{deleting.name}</strong> and its check history.</p>
            <div className="flex justify-end gap-3">
              <button className="button" disabled={busy} onClick={back}>Cancel</button>
              <button className="button danger" disabled={busy}
                onClick={() => void submit(() => api.remove(token, deleting.id))}>Delete monitor</button>
            </div>
          </div>
        ) : (
          <>
            <ul className="manage-list">
              {monitors.map(m => {
                const action = m.active ? 'Pause' : 'Resume'
                return (
                  <li key={m.id} className="flex items-center gap-2">
                    <div className="grow min-w-0">
                      <strong className="block truncate">{m.name}</strong>
                      <small className="block truncate">{m.active ? host(m.url) : 'Paused'} · {m.interval_sec}s</small>
                    </div>
                    <button className="icon-button" aria-label={action + ' ' + m.name} title={action} disabled={busy}
                      onClick={() => void submit(() => api.setActive(token, m.id, !m.active))}>
                      {m.active ? <Pause /> : <Play />}
                    </button>
                    <button className="icon-button remove" aria-label={'Delete ' + m.name} title="Delete" disabled={busy}
                      onClick={() => { setError(''); setDeleting(m) }}><Trash2 /></button>
                  </li>
                )
              })}
            </ul>
            {monitors.length >= 25 && <p>All 25 monitor slots are in use.</p>}
            <div className="flex items-center justify-between gap-2">
              <button className="button quiet" onClick={signOut} disabled={busy}><LogOut />Sign out</button>
              <button className="button primary" disabled={busy || monitors.length >= 25}
                onClick={() => { setError(''); setAdding(true) }}><Plus />Add monitor</button>
            </div>
          </>
        )}
        {error && <p className="error" role="alert">{error}</p>}
      </div>
    </dialog>
  )
}
