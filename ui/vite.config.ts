import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  build: {
    // The Go binary embeds the build via backend/embed.go (go:embed can
    // only reach paths under backend/).
    outDir: '../backend/ui/dist',
    emptyOutDir: true,
  },
  server: {
    proxy: {
      // The Go backend serves the API on :8080.
      '/api': 'http://localhost:8080',
    },
  },
})
