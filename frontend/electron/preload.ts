/**
 * Threadline Electron preload script.
 *
 * Exposes a minimal, explicit bridge (`window.threadline`) to the renderer:
 *  - `getBackendBaseUrl()` — backend address resolved by the main process.
 *  - `pickDirectory()` — native open-directory dialog (absolute path).
 *  - `saveFile(name, content)` — native save dialog + file write.
 *
 * Everything else the renderer needs is plain web platform: the Go backend is
 * reached over HTTP (CORS allows localhost/127.0.0.1 origins).
 */

import { contextBridge, ipcRenderer } from "electron";

const bridge = {
  getBackendBaseUrl: (): string =>
    process.env.THREADLINE_ADDR || "http://127.0.0.1:8787",
  pickDirectory: (): Promise<{ canceled: boolean; path?: string }> =>
    ipcRenderer.invoke("threadline:pick-directory"),
  saveFile: (defaultName: string, content: string) =>
    ipcRenderer.invoke("threadline:save-file", defaultName, content),
};

contextBridge.exposeInMainWorld("threadline", bridge);

export {};
