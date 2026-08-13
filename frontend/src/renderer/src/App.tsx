import { useCallback, useEffect, useState } from 'react'
import { api, ApiRequestError, apiBaseUrl } from '../../api/client'

type HealthState =
  | { kind: 'loading' }
  | { kind: 'ok'; service: string; version: string }
  | { kind: 'error'; message: string }

/**
 * Threadline health shell: proves the Electron renderer can reach the Go
 * backend over local HTTP. No real UI beyond this yet.
 */
export default function App(): JSX.Element {
  const [health, setHealth] = useState<HealthState>({ kind: 'loading' })

  const check = useCallback(async () => {
    setHealth({ kind: 'loading' })
    try {
      const res = await api.health()
      setHealth({ kind: 'ok', service: res.service, version: res.version })
    } catch (err) {
      const message =
        err instanceof ApiRequestError
          ? err.message
          : err instanceof Error
            ? err.message
            : String(err)
      setHealth({ kind: 'error', message })
    }
  }, [])

  useEffect(() => {
    void check()
  }, [check])

  return (
    <main className="shell">
      <header>
        <h1>Threadline</h1>
        <p className="tagline">Bring your coding-agent history with you.</p>
      </header>

      <section className="card" aria-live="polite">
        <h2>Backend health check</h2>
        <dl>
          <dt>Base URL</dt>
          <dd>
            <code>{apiBaseUrl()}</code>
          </dd>
          <dt>Platform</dt>
          <dd>
            <code>{window.threadline?.platform ?? 'unknown'}</code>
          </dd>
          <dt>Status</dt>
          <dd>
            {health.kind === 'loading' && <span className="status loading">checking…</span>}
            {health.kind === 'ok' && <span className="status ok">ok</span>}
            {health.kind === 'error' && <span className="status error">unreachable</span>}
          </dd>
          {health.kind === 'ok' && (
            <>
              <dt>Service</dt>
              <dd>
                <code>{health.service}</code>
              </dd>
              <dt>Version</dt>
              <dd>
                <code>{health.version}</code>
              </dd>
            </>
          )}
        </dl>

        {health.kind === 'error' && (
          <p className="hint">
            {health.message}. Start the backend (see README) and retry.
          </p>
        )}

        <button type="button" onClick={() => void check()} disabled={health.kind === 'loading'}>
          Re-check
        </button>
      </section>

      <footer>
        <p>
          Session endpoints (<code>/api/sessions/…</code>) return 501 until they are
          implemented.
        </p>
      </footer>
    </main>
  )
}
