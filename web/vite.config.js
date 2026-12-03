import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath } from 'node:url'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  test: {
    environment: 'node',
    include: ['src/**/*.test.ts'],
  },
  server: {
    port: 5174,
    allowedHosts: ['*'],
    proxy: {
      '/api': 'http://127.0.0.1:2211',
      '/media': 'http://127.0.0.1:2211',
    },
    watch: {
      usePolling: true,
      interval: 1000,
    },
  },
})
