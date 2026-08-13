/**
 * Typed HTTP client for the Threadline Go backend. The frontend talks to the
 * backend ONLY over local HTTP through this module.
 *
 * Base URL: VITE_API_URL if set, otherwise http://127.0.0.1:8470 (the backend
 * default port). The main process spawns the backend on the same default, and
 * the renderer prefers the base URL reported by the main process when it is
 * available.
 *
 * Endpoints mirror docs/architecture.md (all four session endpoints currently
 * answer 501 from the backend).
 */
import type { HistorySource } from '@schemas/history'

const DEFAULT_API_URL = 'http://127.0.0.1:8470'

export interface HealthResponse {
  status: string
  service: string
  version: string
}

/** Payload for POST /api/sessions/import (import a source history file). */
export interface ImportSessionRequest {
  source: HistorySource
  /** Path to the session file on the local machine. */
  filePath: string
}

/** Body returned by the backend for 501/error responses. */
export interface ApiError {
  error: string
  status?: string
}

export class ApiRequestError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiRequestError'
    this.status = status
  }
}

export function apiBaseUrl(): string {
  const fromEnv = import.meta.env.VITE_API_URL
  if (fromEnv) return fromEnv.replace(/\/+$/, '')
  // The main process may know a non-default port (THREADLINE_PORT).
  const fromMain = window.threadline?.getBackendBaseUrl?.()
  return fromMain || DEFAULT_API_URL
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${apiBaseUrl()}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...init
  })

  if (!res.ok) {
    let message = `${res.status} ${res.statusText}`
    try {
      const body = (await res.json()) as ApiError
      if (body.error) message = `${res.status}: ${body.error}`
    } catch {
      // non-JSON error body; keep the status-line message
    }
    throw new ApiRequestError(res.status, message)
  }

  return (await res.json()) as T
}

/** One function per API endpoint. */
export const api = {
  /** GET /api/health */
  health: (): Promise<HealthResponse> => request<HealthResponse>('/api/health'),

  /** POST /api/sessions/import */
  importSession: (payload: ImportSessionRequest): Promise<unknown> =>
    request<unknown>('/api/sessions/import', {
      method: 'POST',
      body: JSON.stringify(payload)
    }),

  /** POST /api/sessions/:id/analyze */
  analyzeSession: (sessionId: string): Promise<unknown> =>
    request<unknown>(`/api/sessions/${encodeURIComponent(sessionId)}/analyze`, { method: 'POST' }),

  /** GET /api/sessions/:id */
  getSession: (sessionId: string): Promise<unknown> =>
    request<unknown>(`/api/sessions/${encodeURIComponent(sessionId)}`),

  /** POST /api/sessions/:id/export/ao */
  exportAO: (sessionId: string): Promise<unknown> =>
    request<unknown>(`/api/sessions/${encodeURIComponent(sessionId)}/export/ao`, { method: 'POST' })
}

export default api
