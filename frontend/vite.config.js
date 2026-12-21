import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Backendul Go. 127.0.0.1 în loc de localhost evită diferența IPv4/IPv6 de pe Windows.
const backend = 'http://127.0.0.1:8080'

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    // Browserul vede interfața și API-ul la aceeași adresă, deci cookie-ul
    // de sesiune funcționează fără nicio configurare CORS în Go.
    proxy: { '/api': backend },
  },
  preview: {
    proxy: { '/api': backend },
  },
})
