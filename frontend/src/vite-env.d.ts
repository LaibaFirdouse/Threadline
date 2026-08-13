/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Optional override for the Go backend base URL (default http://127.0.0.1:8787). */
  readonly VITE_THREADLINE_ADDR?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
