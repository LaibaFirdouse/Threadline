# Threadline

Local-first desktop developer tool that extracts portable development context
from AI coding-agent history so developers can move between coding agents
without starting over.

See [docs/architecture.md](docs/architecture.md) for the full architecture
contract.

## Layout

- `schemas/` — shared TypeScript contracts (`HistoryEvent`,
  `DevelopmentContext`, enums, `EvidenceRef`, `ContextItem`). Single source of
  truth; the frontend imports them via the `@schemas` path alias and the
  backend mirrors them in `backend/contracts`.
- `frontend/` — Electron + React + TypeScript + Vite desktop shell
  (electron-vite). Talks to the backend only over local HTTP.
- `backend/` — Go backend: JSON over local HTTP on `127.0.0.1:8470`.

## Backend

Requires Go 1.22+ (tested with Go 1.26).

```sh
cd backend
go build ./...            # build
go vet ./...              # static checks
go test ./...             # tests: health, 501 stubs, CORS, contracts round-trip, pipeline wiring
go run ./cmd/threadline   # run server on 127.0.0.1:8470
```

Custom port:

```sh
THREADLINE_PORT=9000 go run ./cmd/threadline
```

Health check:

```sh
curl http://127.0.0.1:8470/api/health
# {"status":"ok","service":"threadline-backend","version":"0.1.0"}
```

The four session endpoints from docs/architecture.md are registered but return
`501` until implemented.

Build the binary the desktop shell spawns:

```sh
cd backend
go build -o bin/threadline ./cmd/threadline
```

## Frontend

Requires Node 20+.

```sh
cd frontend
npm install
npm run typecheck   # tsc over main/preload (node) and renderer (web)
npm run build       # electron-vite build: out/main, out/preload, out/renderer
npm run dev         # launch the Electron dev shell (spawns the Go backend)
```

Notes:

- The renderer reaches the backend at `VITE_API_URL` (default
  `http://127.0.0.1:8470`). The main process spawns the backend binary
  (`backend/bin/threadline`, overridable via `THREADLINE_BACKEND_BIN`) and
  reports the base URL to the renderer over IPC.
- If the Electron binary download fails during `npm install`, the build and
  typecheck don't need it — retry with:

  ```sh
  ELECTRON_SKIP_BINARY_DOWNLOAD=1 npm install
  ```
