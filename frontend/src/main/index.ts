/**
 * Electron main process: owns the app window, starts/stops the Go backend via
 * src/main/backend.ts (the only module allowed to manage the backend process),
 * and hands the renderer the backend base URL over IPC. All API traffic from
 * the renderer goes over local HTTP (src/api/client.ts).
 */
import { app, BrowserWindow, ipcMain, shell } from 'electron'
import { join } from 'node:path'
import { startBackend, stopBackend, type BackendHandle } from './backend'

let backend: BackendHandle | null = null
let mainWindow: BrowserWindow | null = null

function createWindow(): void {
  mainWindow = new BrowserWindow({
    width: 960,
    height: 720,
    show: false,
    title: 'Threadline',
    webPreferences: {
      preload: join(__dirname, '../preload/index.js'),
      contextIsolation: true
    }
  })

  mainWindow.on('ready-to-show', () => mainWindow?.show())

  // Open external links in the system browser, never in the app window.
  mainWindow.webContents.setWindowOpenHandler(({ url }) => {
    shell.openExternal(url)
    return { action: 'deny' }
  })

  // Dev: load the Vite dev server. Prod: load the built renderer.
  const devUrl = process.env.ELECTRON_RENDERER_URL
  if (devUrl) {
    mainWindow.loadURL(devUrl)
  } else {
    mainWindow.loadFile(join(__dirname, '../renderer/index.html'))
  }
}

app.whenReady().then(async () => {
  backend = await startBackend()

  // Renderer asks for the backend base URL (it may differ from the default if
  // THREADLINE_PORT or VITE_API_URL are set).
  ipcMain.on('threadline:backend-base-url', (event) => {
    event.returnValue = backend?.baseUrl ?? null
  })

  createWindow()

  app.on('activate', () => {
    // macOS: re-create a window when the dock icon is clicked and none are open.
    if (BrowserWindow.getAllWindows().length === 0) createWindow()
  })
})

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') app.quit()
})

// Always stop the backend before the app exits.
app.on('will-quit', () => {
  stopBackend(backend)
})
