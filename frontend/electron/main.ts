/**
 * Threadline Electron main process.
 *
 * Responsibilities:
 *  - Resolve the Go backend address (`THREADLINE_ADDR`, default 127.0.0.1:8787)
 *    and hand it to the renderer through the preload bridge.
 *  - Spawn the Go backend alongside the app when it is not already running
 *    (dev: `go run ./cmd/threadline` from backend/; packaged: bundled binary;
 *    explicit override: `THREADLINE_BACKEND_BIN`).
 *  - Create the app window, load the Vite dev server in development or the
 *    built renderer in production, and expose a minimal IPC bridge
 *    (native save-file dialog) via preload.
 *
 * The renderer never needs Node access: it talks to the backend over HTTP.
 */

import { app, BrowserWindow, dialog, ipcMain, session } from "electron";
import { spawn, type ChildProcess } from "node:child_process";
import fs from "node:fs";
import net from "node:net";
import path from "node:path";

const DEFAULT_BACKEND_ADDR = "127.0.0.1:8787";

let backendProcess: ChildProcess | null = null;

/** True when something is already listening at host:port. */
function isPortOpen(host: string, port: number, timeoutMs = 500): Promise<boolean> {
  return new Promise((resolve) => {
    const socket = net.connect({ host, port });
    const done = (ok: boolean) => {
      socket.destroy();
      resolve(ok);
    };
    socket.setTimeout(timeoutMs);
    socket.once("connect", () => done(true));
    socket.once("timeout", () => done(false));
    socket.once("error", () => done(false));
  });
}

function resolveAddr(addr: string): { host: string; port: number } {
  const withoutScheme = addr.replace(/^https?:\/\//, "");
  const idx = withoutScheme.lastIndexOf(":");
  if (idx === -1) return { host: withoutScheme, port: 8787 };
  return { host: withoutScheme.slice(0, idx), port: Number(withoutScheme.slice(idx + 1)) };
}

/**
 * Spawn the Go backend if it isn't already running. Best-effort: failures are
 * logged and surfaced by the renderer as "backend unreachable" rather than
 * crashing the app.
 */
async function ensureBackend(): Promise<void> {
  const { host, port } = resolveAddr(process.env.THREADLINE_ADDR || DEFAULT_BACKEND_ADDR);
  if (await isPortOpen(host, port)) {
    console.log(`[threadline] backend already running at ${host}:${port}`);
    return;
  }

  const explicitBin = process.env.THREADLINE_BACKEND_BIN;
  let command: string;
  let args: string[];
  let cwd: string | undefined;

  if (explicitBin) {
    if (!fs.existsSync(explicitBin)) {
      console.warn(`[threadline] THREADLINE_BACKEND_BIN set but not found: ${explicitBin}`);
      return;
    }
    command = explicitBin;
    args = [];
  } else if (!app.isPackaged) {
    // Development: repo layout is <repo>/frontend and <repo>/backend.
    const repoRoot = path.resolve(__dirname, "../..");
    const backendDir = path.join(repoRoot, "backend");
    if (!fs.existsSync(path.join(backendDir, "go.mod"))) {
      console.warn(`[threadline] backend module not found at ${backendDir}; skipping spawn`);
      return;
    }
    command = "go";
    args = ["run", "./cmd/threadline"];
    cwd = backendDir;
  } else {
    // Packaged: expect the backend binary next to the app resources.
    const bundled = path.join(process.resourcesPath, "backend", "threadline");
    if (!fs.existsSync(bundled)) {
      console.warn(`[threadline] bundled backend not found at ${bundled}`);
      return;
    }
    command = bundled;
    args = [];
  }

  console.log(`[threadline] spawning backend: ${command} ${args.join(" ")} (cwd=${cwd ?? "-"})`);
  try {
    backendProcess = spawn(command, args, {
      cwd,
      env: {
        ...process.env,
        THREADLINE_ADDR: process.env.THREADLINE_ADDR || DEFAULT_BACKEND_ADDR,
      },
      stdio: ["ignore", "pipe", "pipe"],
    });
    backendProcess.stdout?.on("data", (d) => process.stdout.write(`[backend] ${d}`));
    backendProcess.stderr?.on("data", (d) => process.stderr.write(`[backend] ${d}`));
    backendProcess.on("error", (err) => {
      console.warn(`[threadline] failed to start backend: ${err.message}`);
      backendProcess = null;
    });
    backendProcess.on("exit", (code) => {
      console.log(`[threadline] backend exited (code=${code})`);
      backendProcess = null;
    });
  } catch (err) {
    console.warn(`[threadline] could not spawn backend: ${err}`);
  }
}

function createWindow(): void {
  const win = new BrowserWindow({
    width: 1280,
    height: 860,
    minWidth: 940,
    minHeight: 640,
    backgroundColor: "#0a0d12",
    title: "Threadline",
    webPreferences: {
      preload: path.join(__dirname, "preload.js"),
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
    },
  });

  // Strict CSP for the packaged renderer (file://). In dev the index.html CSP
  // is relaxed by the vite devCsp plugin for Fast Refresh.
  if (app.isPackaged) {
    session.defaultSession.webRequest.onHeadersReceived((details, callback) => {
      callback({
        responseHeaders: {
          ...details.responseHeaders,
          "Content-Security-Policy": [
            "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
              "img-src 'self' data:; connect-src 'self' http://127.0.0.1:* http://localhost:*; " +
              "font-src 'self' data:",
          ],
        },
      });
    });
  }

  const devUrl = process.env.VITE_DEV_SERVER_URL;
  if (devUrl) {
    void win.loadURL(devUrl);
  } else {
    void win.loadFile(path.join(__dirname, "../dist/index.html"));
  }
}

// Native directory picker — sandboxed renderers no longer get File.path from
// <input webkitdirectory>, so Browse must go through dialog.showOpenDialog.
ipcMain.handle("threadline:pick-directory", async () => {
  const win = BrowserWindow.getFocusedWindow() ?? BrowserWindow.getAllWindows()[0];
  const result = await dialog.showOpenDialog(win, {
    properties: ["openDirectory"],
    title: "Select a git repository",
  });
  if (result.canceled || result.filePaths.length === 0) {
    return { canceled: true };
  }
  return { canceled: false, path: result.filePaths[0] };
});

// Native save-file dialog for exported artifacts (renderer cannot show one).
ipcMain.handle(
  "threadline:save-file",
  async (_event, defaultName: string, content: string) => {
    const win = BrowserWindow.getFocusedWindow() ?? BrowserWindow.getAllWindows()[0];
    const result = await dialog.showSaveDialog(win, {
      defaultPath: defaultName,
      filters: [
        { name: "Markdown", extensions: ["md"] },
        { name: "JSON", extensions: ["json"] },
        { name: "All Files", extensions: ["*"] },
      ],
    });
    if (result.canceled || !result.filePath) {
      return { saved: false, canceled: true };
    }
    try {
      await fs.promises.writeFile(result.filePath, content, "utf8");
      return { saved: true, path: result.filePath };
    } catch (err) {
      return { saved: false, error: err instanceof Error ? err.message : String(err) };
    }
  }
);

app.whenReady().then(async () => {
  await ensureBackend();
  createWindow();

  app.on("activate", () => {
    if (BrowserWindow.getAllWindows().length === 0) createWindow();
  });
});

app.on("window-all-closed", () => {
  if (process.platform !== "darwin") app.quit();
});

app.on("before-quit", () => {
  backendProcess?.kill("SIGTERM");
  backendProcess = null;
});

export {};
