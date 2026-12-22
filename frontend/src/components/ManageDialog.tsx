import { useEffect, useRef, useState, type FormEvent } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, LockKeyhole, LogOut, Pause, Play, Plus, Trash2, X } from 'lucide-react'
import { api, Unauthorized, type Monitor } from '../lib/api'
import { host } from '../lib/format'
import { minimumInterval, monitorError, monitorLimit, readMonitor } from '../lib/monitor'

type View =
  | { page: 'list' }
  | { page: 'add' }
  | { page: 'delete'; monitor: Monitor }

const titles = {
  list: 'Manage monitors',
  add: 'Add monitor',
  delete: 'Delete monitor?',
}

type Props = { monitors: Monitor[]; onClose: () => void }

const tokenKey = 'pingdeck-token'

function loadToken() {
  try {
    return sessionStorage.getItem(tokenKey) || ''
  } catch {
    return ''
  }
}

function saveToken(token: string) {
  try {
    if (token) {
      sessionStorage.setItem(tokenKey, token)
    } else {
      sessionStorage.removeItem(tokenKey)
    }
  } catch {
    // With storage disabled, closing the dialog signs you out.
  }
}

export default function ManageDialog({ monitors, onClose }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  const queryClient = useQueryClient()
  const atLimit = monitors.length >= monitorLimit
  const [token, setToken] = useState(loadToken)
  const [view, setView] = useState<View>({ page: 'list' })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    const element = dialog.current!
    element.showModal()
    element.querySelector('input')?.focus()
    return () => element.close()
  }, [])

  function show(next: View) {
    setError('')
    setView(next)
  }

  function showList() {
    show({ page: 'list' })
  }

  function signOut() {
    saveToken('')
    setToken('')
    showList()
  }

  async function submit(action: () => Promise<unknown>) {
    setBusy(true)
    setError('')
    try {
      await action()
      await queryClient.invalidateQueries({ queryKey: ['status'] })
      showList()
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

  function addMonitor(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const monitor = readMonitor(new FormData(event.currentTarget))
    const problem = monitorError(monitor)
    if (problem) return setError(problem)
    void submit(() => api.add(token, monitor))
  }

  function deleteMonitor(monitor: Monitor) {
    void submit(() => api.remove(token, monitor.id))
  }

  function toggleMonitor(monitor: Monitor) {
    void submit(() => api.setActive(token, monitor.id, !monitor.active))
  }

  function renderContent() {
    if (!token) {
      return (
        <form onSubmit={login}>
          <p>Enter your admin token to make changes. It stays in this tab until you sign out or close the tab.</p>
          <label>Admin token
            <input autoFocus name="token" type="password" autoComplete="off" placeholder="Enter token" />
          </label>
          <button className="button primary" disabled={busy}><LockKeyhole />{busy ? 'Checking…' : 'Continue'}</button>
        </form>
      )
    }

    if (view.page === 'add') {
      return (
        <form onSubmit={addMonitor} noValidate>
          <label>Name<input autoFocus name="name" placeholder="Public API" /></label>
          <label>URL<input name="url" type="url" placeholder="https://api.example.com/health" /></label>
          <div className="grid grid-cols-2 gap-4">
            <label>Interval (seconds)<input name="interval" type="number" min={minimumInterval} defaultValue={60} /></label>
            <label>Expected status<input name="code" type="number" min="100" max="599" defaultValue={200} /></label>
          </div>
          <p>Only public HTTP and HTTPS addresses can be checked.</p>
          <button className="button primary" disabled={busy}><Plus />Add monitor</button>
        </form>
      )
    }

    if (view.page === 'delete') {
      const { monitor } = view
      return (
        <div className="grid gap-5">
          <p>This will permanently delete <strong>{monitor.name}</strong> and its check history.</p>
          <div className="flex justify-end gap-3">
            <button className="button" disabled={busy} onClick={showList}>Cancel</button>
            <button className="button danger" disabled={busy}
              onClick={() => deleteMonitor(monitor)}>Delete monitor</button>
          </div>
        </div>
      )
    }

    return (
      <>
        <ul className="manage-list">
          {monitors.map(monitor => {
            const description = monitor.active ? host(monitor.url) : 'Paused'
            const action = monitor.active ? 'Pause' : 'Resume'
            return (
              <li key={monitor.id} className="flex items-center gap-2">
                <div className="grow min-w-0">
                  <strong className="block truncate">{monitor.name}</strong>
                  <small className="block truncate">{description} · {monitor.interval_sec}s</small>
                </div>
                <button className="icon-button" title={action} disabled={busy}
                  aria-label={action + ' ' + monitor.name} onClick={() => toggleMonitor(monitor)}>
                  {monitor.active ? <Pause /> : <Play />}
                </button>
                <button className="icon-button remove" title="Delete" disabled={busy}
                  aria-label={'Delete ' + monitor.name} onClick={() => show({ page: 'delete', monitor })}>
                  <Trash2 />
                </button>
              </li>
            )
          })}
        </ul>
        {atLimit && <p>All {monitorLimit} monitor slots are in use.</p>}
        <div className="flex items-center justify-between gap-2">
          <button className="button quiet" onClick={signOut} disabled={busy}><LogOut />Sign out</button>
          <button className="button primary" disabled={busy || atLimit}
            onClick={() => show({ page: 'add' })}><Plus />Add monitor</button>
        </div>
      </>
    )
  }

  return (
    <dialog ref={dialog} aria-labelledby="dialog-title" onCancel={onClose}
      onClick={event => { if (event.target === event.currentTarget) onClose() }}>
      <div className="modal">
        <div className="flex items-center gap-2">
          {view.page !== 'list' && <button className="icon-button" aria-label="Back" onClick={showList} disabled={busy}>
            <ArrowLeft />
          </button>}
          <h2 id="dialog-title" className="grow">{titles[view.page]}</h2>
          <button className="icon-button" aria-label="Close" onClick={onClose}><X /></button>
        </div>
        {renderContent()}
        {error && <p className="error" role="alert">{error}</p>}
      </div>
    </dialog>
  )
}
