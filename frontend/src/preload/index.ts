/**
 * Preload: the only bridge between the sandboxed renderer and the Electron
 * main process. Exposes a minimal, typed API; everything else the renderer
 * needs comes over local HTTP from the Go backend.
 */
import { contextBridge, ipcRenderer } from 'electron'

const api = {
  platform: process.platform,
  /** Base URL of the Go backend spawned by the main process (may be null). */
  getBackendBaseUrl: (): string | null => ipcRenderer.sendSync('threadline:backend-base-url')
} as const

export type ThreadlineApi = typeof api

contextBridge.exposeInMainWorld('threadline', api)
