import { defineConfig, devices } from '@playwright/test'

const port = process.env.ADMIN_E2E_PORT || '3010'
const baseURL = process.env.ADMIN_E2E_URL || `http://127.0.0.1:${port}`

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: [['list'], ['html', { open: 'never', outputFolder: 'e2e/report' }]],
  outputDir: 'e2e/test-results',
  webServer: process.env.ADMIN_E2E_URL
    ? undefined
    : {
        command: `NUXT_E2E=1 pnpm dev --port ${port} --host 127.0.0.1`,
        url: baseURL,
        reuseExistingServer: !process.env.CI,
        timeout: 120_000
      },
  use: {
    baseURL,
    viewport: { width: 1280, height: 720 },
    trace: 'on-first-retry'
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] } }
  ]
})
