import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// In development, `strata --no-open <repo>` serves the data on 7317 and Vite
// proxies to it. The production build is embedded into the Go binary.
const api = { target: 'http://127.0.0.1:7317', changeOrigin: true }

export default defineConfig({
  plugins: [react()],
  base: './',
  server: { proxy: { '/report.json': api, '/api': api } },
  // public/.gitkeep is copied into dist so go:embed always finds the folder.
  build: { outDir: 'dist', emptyOutDir: true, assetsInlineLimit: 0, sourcemap: false },
  test: { environment: 'jsdom' },
})
