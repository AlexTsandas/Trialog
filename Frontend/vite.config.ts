import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: { tsconfigPaths: true },
  server: {
  proxy: {
    '/auth': 'http://localhost:5000',
    '/test': 'http://localhost:5000',
  },
},
})
