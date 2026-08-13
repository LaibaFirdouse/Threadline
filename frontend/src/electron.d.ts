/**
 * Types for the minimal API exposed by the Electron preload script
 * (contextBridge -> `window.threadline`).
 *
 * The renderer is otherwise a plain web app: it talks to the Go backend over
 * HTTP. The preload only adds Node/Electron capabilities the browser cannot
 * provide: native dialogs and the resolved backend base URL.
 */

export interface PickDirectoryResult {
  canceled: boolean;
  /** Absolute filesystem path when the user selected a directory. */
  path?: string;
}

export interface SaveFileResult {
  /** true when the user picked a location and the file was written. */
  saved: boolean;
  /** Path written to, when saved. */
  path?: string;
  /** True when the user cancelled the dialog. */
  canceled?: boolean;
  /** Error message when the write failed. */
  error?: string;
}

export interface ThreadlineBridge {
  /** Backend base URL resolved by the main process (THREADLINE_ADDR). */
  getBackendBaseUrl: () => string;
  /** Native open-directory dialog; returns an absolute path. */
  pickDirectory: () => Promise<PickDirectoryResult>;
  /** Native save dialog + file write for exported artifacts. */
  saveFile: (defaultName: string, content: string) => Promise<SaveFileResult>;
}

declare global {
  interface Window {
    threadline?: ThreadlineBridge;
  }
}

export {};
