/// <reference types="vite/client" />

/** Bridge exposed by the preload script (see src/preload/index.ts). */
interface Window {
  threadline?: {
    platform: string
    getBackendBaseUrl: () => string | null
  }
}
