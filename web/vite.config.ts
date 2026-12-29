import vue from '@vitejs/plugin-vue'
import type { Plugin } from 'vite'
import { defineConfig } from 'vitest/config'

// VITE_DEMO=1 builds the version for GitHub Pages, see pages.sh. There are no
// headers there, so the policy is written in the page.
const demo = !!process.env.VITE_DEMO
const policy = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'; worker-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'"
const guard: Plugin = {
  name: 'policy',
  transformIndexHtml: (html) => html.replace('<meta charset="utf-8" />', `$&\n    <meta http-equiv="Content-Security-Policy" content="${policy}" />`),
}

export default defineConfig({
  base: demo ? '/polka/' : '/',
  plugins: [vue(), ...(demo ? [guard] : [])],
  build: { outDir: demo ? 'dist-pages' : 'dist' },
  worker: { format: 'es' },
  server: { proxy: { '/api': { target: 'http://localhost:8115', ws: true, changeOrigin: false } } },
  test: { environment: 'happy-dom' },
})
