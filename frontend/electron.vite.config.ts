import { resolve } from 'node:path'
import { defineConfig } from 'electron-vite'
import react from '@vitejs/plugin-react'

// Path alias: schemas/*.ts at the repo root are the single source of truth for
// the shared contracts; the frontend imports them via @schemas and never
// duplicates them.
const schemasAlias = {
  '@schemas': resolve('../schemas')
}

export default defineConfig({
  main: {
    resolve: {
      alias: schemasAlias
    }
  },
  preload: {
    resolve: {
      alias: schemasAlias
    }
  },
  renderer: {
    resolve: {
      alias: {
        ...schemasAlias,
        '@renderer': resolve('src/renderer/src')
      }
    },
    plugins: [react()]
  }
})
