/**
 * Backend lifecycle management: spawns and stops the local Go backend process.
 *
 * This is the ONLY module that manages the backend process. It is deliberately
 * isolated so the frontend and backend stay independently replaceable: the rest
 * of the frontend talks to the backend exclusively over local HTTP (see
 * src/api/client.ts) and knows nothing about processes or ports.
 */
import { spawn, type ChildProcess } from 'node:child_process'
import { existsSync } from 'node:fs'
import { join } from 'node:path'
import { app } from 'electron'

const DEFAULT_PORT = 8470
const DEFAULT_HOST = '127.0.0.1'

export interface BackendHandle {
  /** Base URL of the backend HTTP API, e.g. http://127.0.0.1:8470. */
  readonly baseUrl: string
  /** The spawned backend process, or null when no binary was available. */
  child: ChildProcess | null
}

export interface BackendStartOptions {
  /** Explicit binary path; defaults to THREADLINE_BACKEND_BIN or ../backend/bin/threadline. */
  binPath?: string
  /** Explicit port; defaults to THREADLINE_PORT or 8470. */
  port?: number
  /** Max ms to wait for GET /api/health after spawning. Default 10_000. */
  healthTimeoutMs?: number
  /** Ms between health polls. Default 250. */
  healthPollMs?: number
}

/**
 * Spawns the backend binary and waits for it to become healthy. Never throws:
 * if no binary is found or the process fails to come up, a handle with a null
 * child is returned so the app can still run and the renderer can report the
 * backend as unreachable.
 */
export async function startBackend(options: BackendStartOptions = {}): Promise<BackendHandle> {
  const port = options.port ?? parsePort(process.env.THREADLINE_PORT) ?? DEFAULT_PORT
  const baseUrl = `http://${DEFAULT_HOST}:${port}`
  const binPath = options.binPath ?? resolveBinaryPath()

  const handle: BackendHandle = { baseUrl, child: null }

  if (!binPath) {
    console.warn(
      '[backend] no backend binary found. Build it (go build -o backend/bin/threadline ./cmd/threadline) ' +
        'or set THREADLINE_BACKEND_BIN. The renderer health check will report the backend as unreachable.'
    )
    return handle
  }

  const child = spawn(binPath, [], {
    env: { ...process.env, THREADLINE_PORT: String(port) },
    stdio: ['ignore', 'pipe', 'pipe']
  })
  handle.child = child

  child.stdout?.on('data', (chunk: Buffer) => logBackend(chunk.toString()))
  child.stderr?.on('data', (chunk: Buffer) => logBackend(chunk.toString()))
  child.on('error', (err) => {
    console.error(`[backend] failed to spawn ${binPath}: ${err.message}`)
  })
  child.on('exit', (code, signal) => {
    console.log(`[backend] exited (code=${code}, signal=${signal})`)
  })

  await waitForHealth(baseUrl, options.healthTimeoutMs ?? 10_000, options.healthPollMs ?? 250)
  return handle
}

/** Stops the backend process started by startBackend (SIGTERM, then SIGKILL). */
export function stopBackend(handle: BackendHandle | null): void {
  const child = handle?.child
  if (!child || child.exitCode !== null || child.signalCode !== null) return

  child.kill('SIGTERM')
  const killer = setTimeout(() => {
    if (child.exitCode === null && child.signalCode !== null) {
      child.kill('SIGKILL')
    }
  }, 2000)
  killer.unref()
}

async function waitForHealth(baseUrl: string, timeoutMs: number, pollMs: number): Promise<void> {
  const deadline = Date.now() + timeoutMs
  while (Date.now() < deadline) {
    if (await isHealthy(baseUrl)) {
      console.log(`[backend] healthy at ${baseUrl}`)
      return
    }
    await new Promise((resolve) => setTimeout(resolve, pollMs))
  }
  console.warn(`[backend] not healthy at ${baseUrl} within ${timeoutMs}ms`)
}

async function isHealthy(baseUrl: string): Promise<boolean> {
  try {
    const res = await fetch(`${baseUrl}/api/health`, { signal: AbortSignal.timeout(1000) })
    return res.ok
  } catch {
    return false
  }
}

function resolveBinaryPath(): string | null {
  const fromEnv = process.env.THREADLINE_BACKEND_BIN
  if (fromEnv && existsSync(fromEnv)) return fromEnv

  const appPath = app.getAppPath()
  const candidates = [
    // dev: frontend/ is the app path, binary lives in ../backend/bin
    join(appPath, '..', 'backend', 'bin', 'threadline'),
    // repo-root app path
    join(appPath, 'backend', 'bin', 'threadline'),
    join(appPath, 'bin', 'threadline')
  ]
  for (const candidate of candidates) {
    if (existsSync(candidate)) return candidate
  }
  return null
}

function parsePort(raw: string | undefined): number | null {
  if (!raw) return null
  const port = Number(raw)
  return Number.isInteger(port) && port > 0 && port < 65_536 ? port : null
}

function logBackend(line: string): void {
  const trimmed = line.trimEnd()
  if (trimmed) console.log(`[backend] ${trimmed}`)
}
