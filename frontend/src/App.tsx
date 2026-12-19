import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Activity, CircleAlert, RefreshCw, SlidersHorizontal } from 'lucide-react'
import github from 'simple-icons/icons/github.svg'
import { api } from './lib/api'
import StatusBanner from './components/StatusBanner'
import MonitorCard from './components/MonitorCard'
import ManageDialog from './components/ManageDialog'

const repo = import.meta.env.VITE_REPO_URL || 'https://github.com/luciuzed/pingdeck'

function Footer() {
  const { data } = useQuery({ queryKey: ['version'], queryFn: api.version, refetchInterval: false })
  return (
    <footer className="flex items-center justify-between">
      <span className="build"><span className="brand-mark" />Pingdeck {data && <code>{data.commit.slice(0, 7)}</code>}</span>
      <a href={repo} className="inline-flex items-center gap-2">
        <img alt="" src={github} className="github" width="16" /> GitHub
      </a>
    </footer>
  )
}

export default function App() {
  const [managing, setManaging] = useState(false)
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
          <button className="button primary" onClick={() => setManaging(true)} disabled={!data}>
            <SlidersHorizontal /> Manage
          </button>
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
              <div className="monitor-list">
                {data.monitors.length > 0 && (
                  <div className="columns" aria-hidden="true">
                    <span>Service</span>
                    <span>Status</span>
                    <span className="timeline-label">30-day history <i /> Today</span>
                    <span>Uptime</span>
                    <span>Avg. latency</span>
                  </div>
                )}
                {data.monitors.map(monitor => <MonitorCard key={monitor.id} monitor={monitor} />)}
              </div>
              {!data.monitors.length && (
                <div className="card empty">
                  <Activity />
                  <h3>No monitors yet</h3>
                  <p>Add a public URL to start tracking uptime and response times.</p>
                  <button className="button" onClick={() => setManaging(true)}>Add a monitor</button>
                </div>
              )}
            </section>
          </>}
        </main>
        <Footer />
      </div>
      {managing && data && <ManageDialog monitors={data.monitors} onClose={() => setManaging(false)} />}
    </>
  )
}
