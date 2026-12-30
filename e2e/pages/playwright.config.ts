import { defineConfig } from '@playwright/test'

// The version without a server: build it first with web/pages.sh.
const port = Number(process.env.PORT ?? 8201)
export default defineConfig({
  testDir: '.',
  timeout: 60_000,
  expect: { timeout: 15_000 },
  workers: 2,
  forbidOnly: !!process.env.CI,
  outputDir: '../test-results',
  use: { launchOptions: { args: ['--mute-audio'] }, baseURL: `http://127.0.0.1:${port}/polka/`, channel: process.env.CI ? undefined : 'chrome', viewport: { width: 1280, height: 800 }, trace: 'retain-on-failure' },
  webServer: { command: `node serve.mjs ../../web/dist-pages polka ${port}`, url: `http://127.0.0.1:${port}/polka/`, reuseExistingServer: !process.env.CI },
})
