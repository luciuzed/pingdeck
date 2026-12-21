import { useQuery } from '@tanstack/react-query'
import { Activity, CircleAlert, RefreshCw } from 'lucide-react'
import github from 'simple-icons/icons/github.svg'
import { api, type Monitor } from './lib/api'
import StatusBanner from './components/StatusBanner'
import MonitorCard from './components/MonitorCard'

const repositoryUrl = import.meta.env.VITE_REPO_URL || 'https://github.com/luciuzed/pingdeck'

export default function App() {
  const status = useQuery({ queryKey: ['status'], queryFn: api.status })
  const { data, isFetching, isError } = status
  const refresh = () => void status.refetch()

  return (
    <>
      <header className="topbar">
        <div className="wrap flex items-center justify-between">
          <a href="/" className="brand inline-flex items-center">
            <span className="brand-mark" />pingdeck
          </a>
        </div>
      </header>
      <div className="wrap">
        <main>
          {status.isPending && (
            <div role="status" className="loading">
              <span className="sr-only">Loading monitors</span>
              <div className="banner" />
              {[1, 2, 3, 4].map(i => <div key={i} className="card" />)}
            </div>
          )}
          {isError && (
            <div className="notice" role="alert">
              <CircleAlert />
              <div>
                <h1>{data ? 'Showing last known status' : 'Status unavailable'}</h1>
                <p>{status.error.message}</p>
              </div>
              <button className="button" disabled={isFetching} onClick={refresh}>Retry</button>
            </div>
          )}
          {data && <>
            {!isError && <StatusBanner status={data} updated={status.dataUpdatedAt} />}
            <section aria-labelledby="monitors">
              <div className="section-heading flex items-center justify-between">
                <h2 id="monitors" className="flex items-center gap-2.5">
                  Monitors <span className="count">{data.monitors.length}</span>
                </h2>
                <div className="flex items-center gap-3">
                  <span>Auto-refresh 30s</span>
                  <button className="icon-button refresh" onClick={refresh} disabled={isFetching}
                    aria-label="Refresh status" title="Refresh status">
                    <RefreshCw className={isFetching ? 'spinning' : ''} />
                  </button>
                </div>
              </div>
              <MonitorList monitors={data.monitors} />
            </section>
          </>}
        </main>
        <footer className="flex justify-end">
          <a href={repositoryUrl} className="inline-flex items-center gap-2">
            <img alt="" src={github} className="github" width="16" /> GitHub
          </a>
        </footer>
      </div>
    </>
  )
}

function MonitorList({ monitors }: { monitors: Monitor[] }) {
  if (monitors.length === 0) {
    return (
      <div className="card empty">
        <Activity />
        <h3>No monitors yet</h3>
        <p>Add a public URL to start tracking uptime and response times.</p>
      </div>
    )
  }

  return (
    <div className="monitor-list">
      <div className="columns" aria-hidden="true">
        <span>Service</span>
        <span>Status</span>
        <span className="timeline-label">30-day history <i /> Today</span>
        <span>Uptime</span>
        <span>Avg. latency</span>
      </div>
      {monitors.map(monitor => <MonitorCard key={monitor.id} monitor={monitor} />)}
    </div>
  )
}
