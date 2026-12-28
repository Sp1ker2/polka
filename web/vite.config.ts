import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [vue()],
  server: { proxy: { '/api': { target: 'http://localhost:8115', ws: true, changeOrigin: false } } },
  test: { environment: 'happy-dom' },
})
