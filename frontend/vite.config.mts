import { defineConfig, type Plugin } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));

/**
 * Relax the production CSP for the Vite dev server: React Fast Refresh
 * injects an inline preamble script, so `script-src` needs 'unsafe-inline'
 * during development only. The production CSP stays strict.
 */
function devCsp(): Plugin {
  return {
    name: "threadline:dev-csp",
    apply: "serve",
    transformIndexHtml(html) {
      return html.replace(
        "script-src 'self'",
        "script-src 'self' 'unsafe-inline'"
      );
    },
  };
}

/**
 * Threadline frontend build configuration.
 *
 * - `base: "./"` so the built index.html works from `file://` inside the
 *   Electron shell (packaged mode).
 * - `@schemas/*` resolves to the frozen shared contracts at the repo root
 *   (`schemas/`). They are outside the Vite root, so the dev server must
 *   allow serving them (fs.allow).
 */
export default defineConfig({
  plugins: [react(), tailwindcss(), devCsp()],
  base: "./",
  resolve: {
    alias: {
      "@schemas": path.resolve(__dirname, "../schemas"),
    },
  },
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    fs: {
      allow: [path.resolve(__dirname, "..")],
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: true,
    sourcemap: true,
  },
});
