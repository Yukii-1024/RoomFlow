import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig(({ mode }) => {
  const manager = mode === 'manager'
  const proxy = {
    '/api': {
      target: process.env.API_PROXY_TARGET ?? 'http://localhost:8080',
      changeOrigin: true,
    },
  }

  return {
    plugins: [vue()],
    resolve: {
      alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
    },
    cacheDir: `node_modules/.vite-${manager ? 'manager' : 'customer'}`,
    build: {
      outDir: manager ? 'dist/manager' : 'dist/customer',
    },
    server: {
      port: manager ? 5174 : 5173,
      strictPort: true,
      proxy,
    },
    preview: {
      port: manager ? 4174 : 4173,
      strictPort: true,
      proxy,
    },
  }
})
