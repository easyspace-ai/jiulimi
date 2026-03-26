import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 4444,
    host: true,
    proxy: {
      // lginx gateway (threads, agents, skills) — path /api/v1 → /v1 on gateway
      '/api': {
        target: 'http://127.0.0.1:7070',
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/api/, ''),
      },
      '/ws': {
        target: 'ws://localhost:8787',
        ws: true,
      },
    },
  }
})